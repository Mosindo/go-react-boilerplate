import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { FlatList, KeyboardAvoidingView, Modal, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useFocusEffect } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import type { Message } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { insertMessage, keys, patchConversation, useConversation, useMessages } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { fontSizes, radii, spacing, useTheme } from "../../theme";
import { Avatar, confirm, ErrorState, IconButton, ListRow, LoadingState, Text, showToast } from "../../ui";
import { formatClock, formatDay, sameDay } from "../../utils/format";
import { ReportSheet } from "../safety/ReportSheet";
import { useSafetyActions } from "../safety/useSafetyActions";

type Props = NativeStackScreenProps<AppStackParamList, "Chat">;

const MAX_LENGTH = 2000;

export function ChatScreen({ route, navigation }: Props) {
  const { conversationId } = route.params;
  const { colors } = useTheme();
  const { user } = useAuth();
  const client = useQueryClient();
  const realtime = useRealtime();
  const conversation = useConversation(conversationId);
  const messages = useMessages(conversationId);
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const lastMarked = useRef<string | null>(null);

  const profile = conversation.data?.profile;
  const safety = useSafetyActions({ userId: profile?.userId ?? "", firstName: profile?.firstName ?? "" }, () =>
    navigation.goBack()
  );

  const items = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;
  const newestId = items[0]?.id ?? null;

  // Track the open conversation so realtime messages are not counted as unread.
  useFocusEffect(
    useCallback(() => {
      realtime.setActiveConversation(conversationId);
      return () => realtime.setActiveConversation(null);
    }, [conversationId, realtime])
  );

  // Mark as read when opening and whenever a new incoming message arrives.
  useEffect(() => {
    if (!newestId || lastMarked.current === newestId) {
      return;
    }
    lastMarked.current = newestId;
    chatApi
      .markRead(conversationId)
      .then(() => {
        patchConversation(client, conversationId, (c) => ({ ...c, unreadCount: 0 }));
      })
      .catch(() => undefined);
  }, [newestId, conversationId, client]);

  // The match may disappear (unmatch / block by the other member).
  useEffect(() => {
    if (conversation.isError) {
      showToast("Cette conversation n'est plus disponible.");
      navigation.goBack();
    }
  }, [conversation.isError, navigation]);

  const send = async () => {
    const body = draft.trim();
    if (!body || sending) {
      return;
    }
    setSending(true);
    try {
      const message = await chatApi.send(conversationId, body);
      insertMessage(client, message);
      patchConversation(client, conversationId, (c) => ({ ...c, lastMessage: message }));
      setDraft("");
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setSending(false);
    }
  };

  const hide = async () => {
    setMenuOpen(false);
    const ok = await confirm({
      title: "Supprimer la conversation ?",
      message: "L'historique sera masqué de votre côté uniquement.",
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (!ok) {
      return;
    }
    try {
      await chatApi.hide(conversationId);
      void client.invalidateQueries({ queryKey: keys.conversations });
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  if (conversation.isLoading || messages.isLoading) {
    return (
      <SafeAreaView style={[styles.flex, { backgroundColor: colors.background }]}>
        <LoadingState />
      </SafeAreaView>
    );
  }
  if (!profile || messages.isError) {
    return (
      <SafeAreaView style={[styles.flex, { backgroundColor: colors.background }]}>
        <ErrorState message={errorMessage(messages.error, "Conversation introuvable.")} onRetry={() => void messages.refetch()} />
      </SafeAreaView>
    );
  }

  const lastMineId = items.find((m) => m.senderId === user?.id)?.id;

  return (
    <SafeAreaView edges={["top", "left", "right", "bottom"]} style={[styles.flex, { backgroundColor: colors.background }]}>
      <View style={[styles.header, { borderBottomColor: colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} size={40} />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Voir le profil de ${profile.firstName}`}
          style={styles.headerProfile}
          onPress={() => navigation.navigate("ProfileDetail", { userId: profile.userId })}
        >
          <Avatar url={profile.photos[0]?.url} size={40} />
          <View>
            <Text variant="heading">{profile.firstName}</Text>
            <Text variant="caption" tone={realtime.connected ? "success" : "subtle"}>
              {realtime.connected ? "Messages en direct" : "Reconnexion…"}
            </Text>
          </View>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={() => setMenuOpen(true)} size={40} />
      </View>

      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        <FlatList
          inverted
          data={items}
          keyExtractor={(m) => m.id}
          contentContainerStyle={styles.messages}
          onEndReached={() => {
            if (messages.hasNextPage && !messages.isFetchingNextPage) {
              void messages.fetchNextPage();
            }
          }}
          onEndReachedThreshold={0.3}
          ListEmptyComponent={
            <View style={styles.empty}>
              <Avatar url={profile.photos[0]?.url} size={88} />
              <Text variant="heading" center>
                Vous avez matché avec {profile.firstName}
              </Text>
              <Text tone="muted" center>
                Un premier message simple et sincère suffit. Pourquoi pas une question sur ses centres d’intérêt ?
              </Text>
            </View>
          }
          renderItem={({ item, index }) => (
            <Bubble
              message={item}
              mine={item.senderId === user?.id}
              showDay={index === items.length - 1 || !sameDay(item.createdAt, items[index + 1].createdAt)}
              receipt={
                item.id === lastMineId
                  ? otherLastReadAt && new Date(otherLastReadAt) >= new Date(item.createdAt)
                    ? "Lu"
                    : "Envoyé"
                  : null
              }
            />
          )}
        />
        <View style={[styles.composer, { borderTopColor: colors.border, backgroundColor: colors.background }]}>
          <TextInput
            testID="chat-input"
            accessibilityLabel="Votre message"
            value={draft}
            onChangeText={setDraft}
            placeholder="Écrire un message…"
            placeholderTextColor={colors.textSubtle}
            multiline
            maxLength={MAX_LENGTH}
            onKeyPress={(e) => {
              const native = e.nativeEvent as { key: string; shiftKey?: boolean };
              if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                e.preventDefault();
                void send();
              }
            }}
            style={[styles.input, { color: colors.text, backgroundColor: colors.surfaceAlt, borderColor: colors.border }]}
          />
          <IconButton
            testID="chat-send"
            icon="arrow-up"
            label="Envoyer"
            onPress={() => void send()}
            disabled={!draft.trim() || sending}
            background={colors.primary}
            color={colors.onPrimary}
          />
        </View>
      </KeyboardAvoidingView>

      <Modal visible={menuOpen} transparent animationType="fade" onRequestClose={() => setMenuOpen(false)}>
        <Pressable style={[styles.menuBackdrop, { backgroundColor: colors.overlay }]} onPress={() => setMenuOpen(false)}>
          <View style={[styles.menu, { backgroundColor: colors.surface, borderColor: colors.border }]}>
            <ListRow
              icon="person-outline"
              label="Voir le profil"
              onPress={() => {
                setMenuOpen(false);
                navigation.navigate("ProfileDetail", { userId: profile.userId });
              }}
            />
            <ListRow
              icon="trash-outline"
              label="Supprimer la conversation"
              detail="Masquée de votre côté uniquement"
              onPress={hide}
            />
            <ListRow
              icon="heart-dislike-outline"
              label="Annuler le match"
              onPress={() => {
                setMenuOpen(false);
                if (conversation.data) {
                  void safety.unmatch(conversation.data.matchId);
                }
              }}
            />
            <ListRow
              icon="flag-outline"
              label="Signaler"
              danger
              onPress={() => {
                setMenuOpen(false);
                safety.openReport();
              }}
            />
            <ListRow
              icon="ban-outline"
              label="Bloquer"
              danger
              last
              onPress={() => {
                setMenuOpen(false);
                void safety.block();
              }}
            />
          </View>
        </Pressable>
      </Modal>
      <ReportSheet
        userId={safety.reportOpen ? profile.userId : null}
        firstName={profile.firstName}
        onClose={safety.closeReport}
        onReported={safety.onReported}
      />
    </SafeAreaView>
  );
}

function Bubble({
  message,
  mine,
  showDay,
  receipt
}: {
  message: Message;
  mine: boolean;
  showDay: boolean;
  receipt: string | null;
}) {
  const { colors } = useTheme();
  return (
    <View>
      {showDay ? (
        <Text variant="caption" tone="subtle" center style={styles.day}>
          {formatDay(message.createdAt)}
        </Text>
      ) : null}
      <View style={[styles.bubbleRow, mine ? styles.mineRow : null]}>
        <View
          style={[
            styles.bubble,
            mine
              ? { backgroundColor: colors.primary, borderBottomRightRadius: 6 }
              : { backgroundColor: colors.surfaceAlt, borderBottomLeftRadius: 6 }
          ]}
        >
          <Text tone={mine ? "onPrimary" : "default"} selectable>
            {message.body}
          </Text>
          <Text variant="caption" style={[styles.time, { color: mine ? colors.onPrimary : colors.textSubtle }]}>
            {formatClock(message.createdAt)}
          </Text>
        </View>
      </View>
      {receipt ? (
        <Text variant="caption" tone="subtle" style={styles.receipt} testID="chat-receipt">
          {receipt}
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  headerProfile: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm },
  messages: { padding: spacing.md, gap: 6, flexGrow: 1 },
  empty: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    gap: spacing.sm,
    padding: spacing.xl,
    transform: [{ scaleY: -1 }]
  },
  day: { marginVertical: spacing.sm },
  bubbleRow: { flexDirection: "row" },
  mineRow: { justifyContent: "flex-end" },
  bubble: { maxWidth: "80%", borderRadius: 20, paddingHorizontal: 14, paddingTop: 9, paddingBottom: 6, gap: 2 },
  time: { alignSelf: "flex-end", opacity: 0.75, fontSize: 11 },
  receipt: { alignSelf: "flex-end", marginTop: 2, marginRight: 4 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.xs,
    padding: spacing.sm,
    borderTopWidth: StyleSheet.hairlineWidth
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    borderRadius: radii.lg,
    borderWidth: 1,
    paddingHorizontal: spacing.md,
    paddingTop: 11,
    paddingBottom: 11,
    fontSize: fontSizes.md
  },
  menuBackdrop: { flex: 1, justifyContent: "flex-end", padding: spacing.md },
  menu: {
    borderRadius: radii.lg,
    borderWidth: 1,
    overflow: "hidden",
    maxWidth: 520,
    width: "100%",
    alignSelf: "center",
    marginBottom: spacing.lg
  }
});
