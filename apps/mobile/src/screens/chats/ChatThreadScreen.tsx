import React, { useCallback, useEffect, useLayoutEffect, useMemo, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { useFocusEffect } from "@react-navigation/native";
import { useMutation } from "@tanstack/react-query";
import { clearConversation, markConversationRead, sendMessage } from "../../api/chat";
import { ApiError } from "../../api/client";
import type { Message } from "../../api/types";
import { ReportDialog } from "../../components/ReportDialog";
import { useMessages } from "../../hooks/queries";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import { useAuth } from "../../hooks/useAuth";
import { confirmAction, useSafetyActions } from "../../hooks/useSafetyActions";
import type { AppScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { showToast } from "../../shared/feedback";
import { Avatar, Button, EmptyState, IconButton, LoadingState, Text, colors, radii, spacing } from "../../shared/ui";
import { formatDayLabel, formatTime } from "../../utils/format";

type Row = { kind: "day"; key: string; label: string } | { kind: "message"; key: string; message: Message; showRead: boolean };

export default function ChatThreadScreen({ navigation, route }: AppScreenProps<"ChatThread">) {
  const { userId, firstName, photoUrl } = route.params;
  const { user } = useAuth();
  const { connected, setActiveChat } = useRealtime();
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const [reporting, setReporting] = useState(false);
  const query = useMessages(userId, !connected);
  const { block, endMatch } = useSafetyActions(() => navigation.popToTop());
  const forbidden = query.error instanceof ApiError && query.error.status === 403;

  useLayoutEffect(() => {
    navigation.setOptions({
      headerTitle: () => (
        <Pressable
          accessibilityLabel={`Voir le profil de ${firstName}`}
          accessibilityRole="button"
          onPress={() => navigation.navigate("ProfileDetail", { userId })}
          style={styles.headerTitle}
        >
          <Avatar name={firstName} size={34} uri={photoUrl} />
          <Text variant="heading">{firstName}</Text>
        </Pressable>
      ),
      headerRight: () => (
        <IconButton
          accessibilityLabel="Options de la conversation"
          background={colors.transparent}
          icon="ellipsis-horizontal"
          onPress={() => setMenuOpen((v) => !v)}
          testID="chat-menu"
        />
      )
    });
  }, [firstName, navigation, photoUrl, userId]);

  // Mark as read when the thread is focused and whenever new messages arrive.
  const newestId = query.data?.pages[0]?.messages.at(-1)?.id;
  useFocusEffect(
    useCallback(() => {
      setActiveChat(userId);
      return () => setActiveChat(null);
    }, [setActiveChat, userId])
  );
  useEffect(() => {
    if (!newestId || forbidden) return;
    markConversationRead(userId)
      .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.chats }))
      .catch(() => undefined);
  }, [forbidden, newestId, userId]);

  const send = useMutation({
    mutationFn: (content: string) => sendMessage(userId, content),
    onSuccess: (message) => {
      queryClient.setQueryData(queryKeys.messages(userId), (cache: typeof query.data) => {
        if (!cache || cache.pages.length === 0) return cache;
        const [first, ...rest] = cache.pages;
        if (first.messages.some((m) => m.id === message.id)) return cache;
        return { ...cache, pages: [{ ...first, messages: [...first.messages, message] }, ...rest] };
      });
      void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
    },
    onError: (err: Error, content) => {
      setDraft(content);
      showToast(err.message, "danger");
    }
  });

  const rows = useMemo<Row[]>(() => {
    const pages = query.data?.pages ?? [];
    const messages = [...pages].reverse().flatMap((p) => p.messages);
    const otherRead = pages[0]?.otherLastReadAt ? new Date(pages[0].otherLastReadAt).getTime() : 0;
    const lastMine = [...messages].reverse().find((m) => m.senderUserId === user?.id);
    const out: Row[] = [];
    let lastDay = "";
    for (const m of messages) {
      const day = formatDayLabel(m.createdAt);
      if (day !== lastDay) {
        out.push({ kind: "day", key: `day-${m.createdAt}`, label: day });
        lastDay = day;
      }
      out.push({
        kind: "message",
        key: m.id,
        message: m,
        showRead: m.id === lastMine?.id && otherRead >= new Date(m.createdAt).getTime()
      });
    }
    return out.reverse(); // inverted list: newest first
  }, [query.data?.pages, user?.id]);

  function submit() {
    const content = draft.trim();
    if (!content || send.isPending) return;
    setDraft("");
    send.mutate(content);
  }

  if (forbidden) {
    return (
      <EmptyState
        actionLabel="Retour"
        icon="chatbubble-outline"
        message="Ce match a pris fin. La conversation n'est plus disponible."
        onAction={() => navigation.goBack()}
        title="Conversation fermée"
      />
    );
  }

  return (
    <SafeAreaView edges={["bottom"]} style={styles.safe} testID="chat-thread-screen">
      {menuOpen ? (
        <View style={styles.menu}>
          <Button
            compact
            icon="person-outline"
            label="Voir le profil"
            onPress={() => {
              setMenuOpen(false);
              navigation.navigate("ProfileDetail", { userId });
            }}
            variant="ghost"
          />
          <Button
            compact
            icon="trash-outline"
            label="Effacer l'historique (pour moi)"
            onPress={() => {
              setMenuOpen(false);
              confirmAction(
                "Effacer l'historique ?",
                `Les messages seront masqués pour vous uniquement. ${firstName} les conserve.`,
                "Effacer",
                () => {
                  clearConversation(userId)
                    .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.messages(userId) }))
                    .catch((err: Error) => showToast(err.message, "danger"));
                }
              );
            }}
            variant="ghost"
          />
          <Button
            compact
            icon="heart-dislike-outline"
            label="Annuler le match"
            onPress={() => {
              setMenuOpen(false);
              endMatch(userId, firstName);
            }}
            variant="ghost"
          />
          <Button
            compact
            icon="ban-outline"
            label="Bloquer"
            onPress={() => {
              setMenuOpen(false);
              block(userId, firstName);
            }}
            variant="ghost"
          />
          <Button
            compact
            icon="flag-outline"
            label="Signaler"
            onPress={() => {
              setMenuOpen(false);
              setReporting(true);
            }}
            testID="chat-report"
            variant="danger"
          />
        </View>
      ) : null}
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : undefined}
        keyboardVerticalOffset={90}
        style={styles.flex}
      >
        {query.isLoading ? (
          <LoadingState />
        ) : (
          <FlatList
            contentContainerStyle={styles.list}
            data={rows}
            inverted={rows.length > 0}
            keyExtractor={(r) => r.key}
            ListEmptyComponent={
              <View style={styles.empty}>
                <Avatar name={firstName} ring size={88} uri={photoUrl} />
                <Text center variant="heading">
                  Vous avez matché avec {firstName}
                </Text>
                <Text center tone="muted">
                  Un message simple et sincère suffit. Parlez d’un centre d’intérêt commun !
                </Text>
              </View>
            }
            onEndReached={() => {
              if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
            }}
            onEndReachedThreshold={0.3}
            renderItem={({ item }) => {
              if (item.kind === "day") {
                return (
                  <Text center style={styles.day} tone="subtle" variant="caption">
                    {item.label}
                  </Text>
                );
              }
              const mine = item.message.senderUserId === user?.id;
              return (
                <View style={[styles.bubbleRow, mine ? styles.rowMine : null]}>
                  <View style={[styles.bubble, mine ? styles.mine : styles.theirs]} testID="chat-message">
                    <Text style={mine ? styles.mineText : null}>{item.message.content}</Text>
                    <Text style={[styles.time, mine ? styles.mineTime : null]} variant="caption">
                      {formatTime(item.message.createdAt)}
                    </Text>
                  </View>
                  {item.showRead ? (
                    <View style={styles.read}>
                      <Ionicons color={colors.sage} name="checkmark-done" size={14} />
                      <Text tone="subtle" variant="caption">
                        Lu
                      </Text>
                    </View>
                  ) : null}
                </View>
              );
            }}
          />
        )}
        <View style={styles.composer}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={2000}
            multiline
            onChangeText={setDraft}
            onSubmitEditing={Platform.OS === "web" ? submit : undefined}
            placeholder={`Écrire à ${firstName}…`}
            placeholderTextColor={colors.textSubtle}
            selectionColor={colors.primary}
            style={styles.input}
            testID="chat-input"
            value={draft}
          />
          <IconButton
            accessibilityLabel="Envoyer"
            background={draft.trim() ? colors.primary : colors.surfaceMuted}
            color={draft.trim() ? colors.onPrimary : colors.textSubtle}
            disabled={!draft.trim()}
            icon="arrow-up"
            onPress={submit}
            size={20}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>
      <ReportDialog
        firstName={firstName}
        onClose={() => setReporting(false)}
        onReported={() => {
          setReporting(false);
          void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
          navigation.popToTop();
        }}
        userId={userId}
        visible={reporting}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.background },
  flex: { flex: 1 },
  headerTitle: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  menu: {
    position: "absolute",
    top: spacing.xs,
    right: spacing.md,
    zIndex: 10,
    backgroundColor: colors.surfaceSubtle,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.borderStrong,
    padding: spacing.xs,
    alignItems: "flex-start"
  },
  list: { padding: spacing.lg, gap: spacing.xs, flexGrow: 1, width: "100%", maxWidth: 720, alignSelf: "center" },
  empty: { flex: 1, alignItems: "center", justifyContent: "center", gap: spacing.md, padding: spacing.xl },
  day: { marginVertical: spacing.md },
  bubbleRow: { alignItems: "flex-start" },
  rowMine: { alignItems: "flex-end" },
  bubble: { maxWidth: "80%", borderRadius: radii.lg, paddingHorizontal: spacing.md, paddingVertical: spacing.sm, gap: 2 },
  mine: { backgroundColor: colors.primary, borderBottomRightRadius: 6 },
  theirs: { backgroundColor: colors.surfaceMuted, borderBottomLeftRadius: 6 },
  mineText: { color: colors.onPrimary },
  time: { color: colors.textSubtle, alignSelf: "flex-end", fontSize: 11 },
  mineTime: { color: "rgba(30,15,11,0.7)" },
  read: { flexDirection: "row", alignItems: "center", gap: 2, marginTop: 2 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.sm,
    padding: spacing.md,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: colors.border,
    backgroundColor: colors.backgroundElevated
  },
  input: {
    flex: 1,
    minHeight: 46,
    maxHeight: 140,
    color: colors.text,
    backgroundColor: colors.surface,
    borderRadius: radii.lg,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    fontSize: 16
  }
});
