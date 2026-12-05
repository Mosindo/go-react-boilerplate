import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { FlatList, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { chatApi, discoveryApi, safetyApi } from "../../api/endpoints";
import type { Message } from "../../api/types";
import { queryKeys } from "../../hooks/queryClient";
import { upsertMessage, useConversation, useMessages, type MessagesCache } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { RootScreenProps } from "../../navigation/types";
import { onRealtimeEvent } from "../../realtime/events";
import { useRealtimeStatus } from "../../realtime/RealtimeProvider";
import { colors, radii, spacing, typography } from "../../theme/tokens";
import {
  ActionSheet,
  Avatar,
  EmptyState,
  IconButton,
  LoadingState,
  Screen,
  Text,
  confirmAction,
  showToast
} from "../../ui";
import { formatMessageTime } from "../../utils/format";
import { uuidv4 } from "../../utils/id";

export default function ChatScreen({ navigation, route }: RootScreenProps<"Chat">) {
  const { conversationId } = route.params;
  const { user } = useAuth();
  const client = useQueryClient();
  const { connected } = useRealtimeStatus();
  const conversation = useConversation(conversationId);
  const messages = useMessages(conversationId);
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const focused = useRef(false);
  const other = conversation.data?.user;

  // Poll only as a fallback when the realtime socket is down.
  useEffect(() => {
    if (connected) {
      return;
    }
    const timer = setInterval(() => void messages.refetch(), 10_000);
    return () => clearInterval(timer);
  }, [connected, messages]);

  const markRead = useCallback(() => {
    chatApi
      .markRead(conversationId)
      .then(() => {
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        void client.invalidateQueries({ queryKey: queryKeys.notifications });
      })
      .catch(() => undefined);
  }, [client, conversationId]);

  useFocusEffect(
    useCallback(() => {
      focused.current = true;
      markRead();
      return () => {
        focused.current = false;
      };
    }, [markRead])
  );

  useEffect(
    () =>
      onRealtimeEvent((event) => {
        if (
          event.type === "message.new" &&
          event.data.conversationId === conversationId &&
          event.data.senderId !== user?.id &&
          focused.current
        ) {
          markRead();
        }
        if (event.type === "match.removed" && event.data.matchId === conversation.data?.matchId) {
          showToast("Cette conversation n'est plus disponible.");
          navigation.goBack();
        }
      }),
    [conversation.data?.matchId, conversationId, markRead, navigation, user?.id]
  );

  // Inverted list: newest first.
  const items = useMemo(() => {
    const pages = messages.data?.pages ?? [];
    return pages.flatMap((p) => [...p.messages].reverse());
  }, [messages.data]);
  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;
  const lastMineId = items.find((m) => m.senderId === user?.id && !m.pending && !m.failed)?.id;

  const updateCache = (fn: (cache: MessagesCache | undefined) => MessagesCache | undefined) =>
    client.setQueryData<MessagesCache>(queryKeys.messages(conversationId), fn);

  const send = async (body: string, clientMessageId = uuidv4()) => {
    if (!user) {
      return;
    }
    const optimistic: Message = {
      id: `local-${clientMessageId}`,
      conversationId,
      senderId: user.id,
      body,
      clientMessageId,
      createdAt: new Date().toISOString(),
      pending: true
    };
    updateCache((cache) => upsertMessage(cache, optimistic));
    try {
      const saved = await chatApi.send(conversationId, body, clientMessageId);
      updateCache((cache) => upsertMessage(cache, saved));
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
    } catch (error) {
      updateCache((cache) => upsertMessage(cache, { ...optimistic, pending: false, failed: true }));
      showToast(errorMessage(error), "error");
    }
  };

  const submit = () => {
    const body = draft.trim();
    if (!body) {
      return;
    }
    setDraft("");
    void send(body);
  };

  const leave = () => {
    void client.invalidateQueries({ queryKey: queryKeys.conversations });
    navigation.goBack();
  };

  const clearConversation = async () => {
    const ok = await confirmAction({
      title: "Supprimer la conversation ?",
      message: "L'historique sera masqué pour vous uniquement. Le match est conservé.",
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (ok) {
      await chatApi.clear(conversationId).catch((e) => showToast(errorMessage(e), "error"));
      client.removeQueries({ queryKey: queryKeys.messages(conversationId) });
      leave();
    }
  };

  const unmatch = async () => {
    if (!conversation.data) {
      return;
    }
    const ok = await confirmAction({
      title: `Annuler le match avec ${other?.firstName} ?`,
      message: "La conversation sera supprimée pour vous deux. Ce profil ne vous sera plus proposé.",
      confirmLabel: "Annuler le match",
      destructive: true
    });
    if (ok) {
      try {
        await discoveryApi.unmatch(conversation.data.matchId);
        leave();
      } catch (e) {
        showToast(errorMessage(e), "error");
      }
    }
  };

  const block = async () => {
    if (!other) {
      return;
    }
    const ok = await confirmAction({
      title: `Bloquer ${other.firstName} ?`,
      message: "Le match et la conversation seront supprimés et vous ne vous verrez plus.",
      confirmLabel: "Bloquer",
      destructive: true
    });
    if (ok) {
      try {
        await safetyApi.block(other.userId);
        void client.invalidateQueries({ queryKey: queryKeys.blocks });
        leave();
      } catch (e) {
        showToast(errorMessage(e), "error");
      }
    }
  };

  const gone =
    isApiError(messages.error, "conversation_not_found") || isApiError(conversation.error, "conversation_not_found");
  if (gone) {
    return (
      <Screen onBack={() => navigation.goBack()}>
        <EmptyState
          icon="chatbubble-ellipses-outline"
          title="Conversation indisponible"
          message="Ce match a été annulé."
        />
      </Screen>
    );
  }

  return (
    <Screen
      edges={["top", "bottom"]}
      onBack={() => navigation.goBack()}
      testID="chat-screen"
      right={
        <View style={styles.headerRight}>
          {other ? (
            <Pressable
              style={styles.headerUser}
              onPress={() => navigation.navigate("ProfileDetail", { userId: other.userId })}
              accessibilityRole="button"
              accessibilityLabel={`Voir le profil de ${other.firstName}`}
            >
              <Avatar url={other.photoUrl} name={other.firstName} size={38} />
              <Text variant="heading" numberOfLines={1} style={styles.headerName} testID="chat-title">
                {other.firstName}
              </Text>
            </Pressable>
          ) : (
            <View style={styles.headerUser} />
          )}
          <IconButton
            icon="ellipsis-horizontal"
            label="Options de la conversation"
            onPress={() => setMenuOpen(true)}
            testID="chat-menu"
          />
        </View>
      }
    >
      {messages.isLoading ? (
        <LoadingState />
      ) : (
        <FlatList
          inverted
          data={items}
          keyExtractor={(m) => m.id}
          contentContainerStyle={styles.list}
          onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && messages.fetchNextPage()}
          onEndReachedThreshold={0.3}
          ListEmptyComponent={
            <View style={styles.emptyChat}>
              <Text tone="muted" center>
                C’est un match ! Dites bonjour à {other?.firstName ?? "votre match"} 👋
              </Text>
            </View>
          }
          renderItem={({ item }) => {
            const mine = item.senderId === user?.id;
            const read = mine && otherLastReadAt !== null && otherLastReadAt >= item.createdAt;
            return (
              <View style={[styles.bubbleRow, mine ? styles.rowMine : null]}>
                <Pressable
                  disabled={!item.failed}
                  onPress={() => item.clientMessageId && send(item.body, item.clientMessageId)}
                  style={[
                    styles.bubble,
                    mine ? styles.bubbleMine : styles.bubbleTheirs,
                    item.failed ? styles.bubbleFailed : null
                  ]}
                  accessibilityLabel={item.failed ? "Échec de l'envoi, toucher pour réessayer" : undefined}
                >
                  <Text tone={mine ? "inverse" : "default"} testID="message-body">
                    {item.body}
                  </Text>
                </Pressable>
                <Text variant="caption" tone={item.failed ? "danger" : "subtle"} style={styles.meta}>
                  {item.failed
                    ? "Échec · toucher pour réessayer"
                    : item.pending
                      ? "Envoi…"
                      : `${formatMessageTime(item.createdAt)}${item.id === lastMineId ? (read ? " · Lu" : " · Envoyé") : ""}`}
                </Text>
              </View>
            );
          }}
        />
      )}
      <View style={styles.composer}>
        <TextInput
          value={draft}
          onChangeText={setDraft}
          placeholder="Votre message…"
          placeholderTextColor={colors.textSubtle}
          multiline
          maxLength={2000}
          style={styles.input}
          accessibilityLabel="Votre message"
          testID="chat-input"
        />
        <IconButton
          icon="arrow-up"
          label="Envoyer"
          onPress={submit}
          disabled={!draft.trim()}
          background={colors.accent}
          color={colors.accentText}
          testID="chat-send"
        />
      </View>
      <ActionSheet
        visible={menuOpen}
        onClose={() => setMenuOpen(false)}
        title={other?.firstName}
        actions={[
          ...(other
            ? [
                {
                  label: "Voir le profil",
                  icon: "person-outline" as const,
                  onPress: () => navigation.navigate("ProfileDetail", { userId: other.userId })
                }
              ]
            : []),
          {
            label: "Supprimer la conversation (pour moi)",
            icon: "trash-outline",
            onPress: clearConversation,
            testID: "chat-clear"
          },
          {
            label: "Annuler le match",
            icon: "heart-dislike-outline",
            onPress: unmatch,
            destructive: true,
            testID: "chat-unmatch"
          },
          ...(other
            ? [
                {
                  label: "Signaler",
                  icon: "flag-outline" as const,
                  onPress: () => navigation.navigate("Report", { userId: other.userId, firstName: other.firstName }),
                  destructive: true,
                  testID: "chat-report"
                },
                {
                  label: "Bloquer",
                  icon: "ban-outline" as const,
                  onPress: block,
                  destructive: true,
                  testID: "chat-block"
                }
              ]
            : [])
        ]}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  headerRight: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.xs },
  headerUser: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm },
  headerName: { flex: 1 },
  list: { paddingHorizontal: spacing.md, paddingVertical: spacing.sm, gap: spacing.xs, flexGrow: 1 },
  emptyChat: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: spacing.xl,
    transform: [{ scaleY: -1 }]
  },
  bubbleRow: { alignItems: "flex-start", gap: 2, marginVertical: 2 },
  rowMine: { alignItems: "flex-end" },
  bubble: { maxWidth: "80%", paddingHorizontal: spacing.md, paddingVertical: spacing.xs + 2, borderRadius: radii.lg },
  bubbleMine: { backgroundColor: colors.accent, borderBottomRightRadius: 6 },
  bubbleTheirs: { backgroundColor: colors.surfaceRaised, borderBottomLeftRadius: 6 },
  bubbleFailed: { opacity: 0.6 },
  meta: { paddingHorizontal: spacing.xs },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.xs,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: colors.border
  },
  input: {
    ...typography.body,
    flex: 1,
    color: colors.text,
    backgroundColor: colors.surface,
    borderRadius: radii.lg,
    paddingHorizontal: spacing.md,
    paddingTop: 10,
    paddingBottom: 10,
    maxHeight: 120,
    minHeight: 44
  }
});
