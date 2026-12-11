import React, { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useIsFocused } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../api/client";
import { mediaUrl } from "../api/config";
import { chatApi, discoveryApi, safetyApi } from "../api/dating";
import type { Message } from "../api/types";
import { appendMessage, chronological } from "../features/chat/cache";
import { useAuth } from "../hooks/useAuth";
import { useMessages } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import type { AppScreenProps } from "../navigation/types";
import { EmptyView, showToast } from "../shared/feedback";
import { dayLabel, messageTime } from "../shared/format/time";
import { Avatar, IconButton, Loader, Sheet, Text, colors, radii, spacing, type SheetAction } from "../shared/ui";

type Confirm = { title: string; message: string; label: string; run: () => Promise<void> } | null;

export default function ChatScreen({ navigation, route }: AppScreenProps<"Chat">) {
  const { matchId, name, photoUrl, userId } = route.params;
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const focused = useIsFocused();
  const query = useMessages(matchId);
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [confirm, setConfirm] = useState<Confirm>(null);
  const lastMarked = useRef<string | null>(null);

  const messages = useMemo(() => chronological(query.data), [query.data]);
  const newestFirst = useMemo(() => [...messages].reverse(), [messages]);
  const gone = query.error instanceof ApiError && query.error.status === 404;

  useLayoutEffect(() => {
    navigation.setOptions({
      headerTitle: () => (
        <Pressable accessibilityLabel={`Voir le profil de ${name}`} onPress={() => navigation.navigate("ProfileView", { userId, matchId })} style={styles.headerTitle}>
          <Avatar name={name} size={34} uri={mediaUrl(photoUrl)} />
          <Text weight="bold">{name}</Text>
        </Pressable>
      ),
      headerRight: () => <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={() => setMenuOpen(true)} size={38} testID="chat-menu" />
    });
  }, [matchId, name, navigation, photoUrl, userId]);

  // Mark incoming messages as read while the conversation is on screen.
  const newestIncomingUnread = useMemo(
    () => [...messages].reverse().find((m) => m.senderId !== user?.id && !m.readAt)?.id ?? null,
    [messages, user?.id]
  );
  useEffect(() => {
    if (!focused || gone || !query.data) {
      return;
    }
    const marker = newestIncomingUnread ?? "initial";
    if (lastMarked.current === marker) {
      return;
    }
    lastMarked.current = marker;
    void chatApi
      .markRead(matchId)
      .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.conversations }))
      .catch(() => undefined);
  }, [focused, gone, matchId, newestIncomingUnread, query.data, queryClient]);

  const send = async () => {
    const body = draft.trim();
    if (!body || sending) {
      return;
    }
    setSending(true);
    setDraft("");
    try {
      const message = await chatApi.send(matchId, body);
      appendMessage(message);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
    } catch (err) {
      setDraft((current) => current || body);
      showToast({ title: "Message non envoyé", body: errorMessage(err), tone: "danger" });
    } finally {
      setSending(false);
    }
  };

  const leave = async (task: () => Promise<void>, toast: string) => {
    try {
      await task();
      queryClient.removeQueries({ queryKey: queryKeys.messages(matchId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      showToast({ title: toast });
      navigation.goBack();
    } catch (err) {
      showToast({ title: "Action impossible", body: errorMessage(err), tone: "danger" });
    }
  };

  const menu: SheetAction[] = [
    { label: "Voir le profil", onPress: () => navigation.navigate("ProfileView", { userId, matchId }) },
    {
      label: "Supprimer le match",
      onPress: () =>
        setConfirm({
          title: `Supprimer le match avec ${name} ?`,
          message: "La conversation sera supprimée pour vous deux et vous ne vous verrez plus dans la découverte.",
          label: "Supprimer le match",
          run: () => leave(() => discoveryApi.unmatch(matchId), "Match supprimé")
        }),
      testID: "chat-unmatch"
    },
    {
      label: `Bloquer ${name}`,
      destructive: true,
      onPress: () =>
        setConfirm({
          title: `Bloquer ${name} ?`,
          message: "Vous ne pourrez plus vous voir ni vous écrire. Cette personne ne sera pas prévenue.",
          label: "Bloquer",
          run: () => leave(() => safetyApi.block(userId), `${name} a été bloqué·e`)
        }),
      testID: "chat-block"
    },
    { label: "Signaler", destructive: true, onPress: () => navigation.navigate("Report", { userId, name }), testID: "chat-report" }
  ];

  if (gone) {
    return (
      <SafeAreaView edges={["left", "right", "bottom"]} style={[styles.safe, styles.center]}>
        <EmptyView actionLabel="Retour" message="Ce match a pris fin." onAction={() => navigation.goBack()} title="Conversation indisponible" />
      </SafeAreaView>
    );
  }

  const lastOwnRead = [...messages].reverse().find((m) => m.senderId === user?.id);

  const renderItem = ({ item, index }: { item: Message; index: number }) => {
    const mine = item.senderId === user?.id;
    const older = newestFirst[index + 1];
    const showDay = !older || new Date(older.createdAt).toDateString() !== new Date(item.createdAt).toDateString();
    return (
      <View>
        {showDay ? (
          <Text style={styles.day} tone="subtle" variant="caption">
            {dayLabel(item.createdAt)}
          </Text>
        ) : null}
        <View style={[styles.bubbleRow, mine ? styles.mineRow : null]}>
          <View style={[styles.bubble, mine ? styles.mine : styles.theirs]}>
            <Text style={mine ? styles.mineText : undefined}>{item.body}</Text>
            <Text style={[styles.time, mine ? styles.mineTime : null]} variant="caption">
              {messageTime(item.createdAt)}
            </Text>
          </View>
        </View>
        {mine && lastOwnRead?.id === item.id && item.readAt ? (
          <Text style={styles.read} tone="subtle" variant="caption">
            Lu
          </Text>
        ) : null}
      </View>
    );
  };

  return (
    <SafeAreaView edges={["left", "right", "bottom"]} style={styles.safe} testID="chat-screen">
      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} keyboardVerticalOffset={90} style={styles.flex}>
        {query.isLoading ? (
          <Loader fullScreen />
        ) : (
          <FlatList
            contentContainerStyle={styles.list}
            data={newestFirst}
            inverted={messages.length > 0}
            keyExtractor={(m) => m.id}
            ListEmptyComponent={
              <View style={styles.emptyChat}>
                <Avatar name={name} size={96} uri={mediaUrl(photoUrl)} />
                <Text variant="heading" weight="bold">
                  Vous avez matché avec {name}
                </Text>
                <Text style={styles.centerText} tone="muted">
                  Un mot sur un centre d’intérêt commun est souvent le meilleur début.
                </Text>
              </View>
            }
            ListFooterComponent={query.isFetchingNextPage ? <Loader size="small" /> : null}
            onEndReached={() => {
              if (query.hasNextPage && !query.isFetchingNextPage) {
                void query.fetchNextPage();
              }
            }}
            onEndReachedThreshold={0.3}
            renderItem={renderItem}
          />
        )}
        <View style={styles.composer}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={2000}
            multiline
            onChangeText={setDraft}
            placeholder="Écrire un message…"
            placeholderTextColor={colors.textSubtle}
            style={styles.input}
            testID="chat-input"
            value={draft}
          />
          <IconButton
            background={draft.trim() ? colors.primary : colors.surface}
            color={draft.trim() ? colors.primaryForeground : colors.textSubtle}
            disabled={!draft.trim() || sending}
            icon="arrow-up"
            label="Envoyer"
            onPress={() => void send()}
            size={44}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>

      <Sheet actions={menu} onClose={() => setMenuOpen(false)} title={name} visible={menuOpen} />
      <Sheet
        actions={confirm ? [{ label: confirm.label, destructive: true, onPress: () => void confirm.run(), testID: "confirm-action" }] : []}
        message={confirm?.message}
        onClose={() => setConfirm(null)}
        title={confirm?.title}
        visible={confirm !== null}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background
  },
  center: {
    justifyContent: "center",
    padding: spacing.lg
  },
  flex: {
    flex: 1
  },
  headerTitle: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm
  },
  list: {
    flexGrow: 1,
    padding: spacing.lg,
    gap: spacing.xs,
    width: "100%",
    maxWidth: 760,
    alignSelf: "center"
  },
  day: {
    textAlign: "center",
    marginVertical: spacing.md,
    textTransform: "capitalize"
  },
  bubbleRow: {
    flexDirection: "row"
  },
  mineRow: {
    justifyContent: "flex-end"
  },
  bubble: {
    maxWidth: "80%",
    borderRadius: radii.lg,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    gap: 2
  },
  mine: {
    backgroundColor: colors.primary,
    borderBottomRightRadius: radii.xs
  },
  theirs: {
    backgroundColor: colors.surface,
    borderBottomLeftRadius: radii.xs
  },
  mineText: {
    color: colors.primaryForeground
  },
  time: {
    alignSelf: "flex-end",
    color: colors.textSubtle
  },
  mineTime: {
    color: "rgba(26, 15, 18, 0.65)"
  },
  read: {
    alignSelf: "flex-end",
    marginTop: 2
  },
  emptyChat: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    gap: spacing.md,
    paddingVertical: spacing.xxxl
  },
  centerText: {
    textAlign: "center"
  },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    borderTopWidth: 1,
    borderTopColor: colors.border,
    backgroundColor: colors.backgroundElevated
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    borderRadius: radii.lg,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    backgroundColor: colors.surface,
    color: colors.text,
    fontSize: 15
  }
});
