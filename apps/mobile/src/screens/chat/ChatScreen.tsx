import React, { useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useQuery, type InfiniteData } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import type { Message, MessagesPage } from "../../api/types";
import { SafetyMenu } from "../../components/SafetyMenu";
import { formatDayLabel, formatMessageTime } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useMessages } from "../../state/hooks";
import { queryClient, queryKeys } from "../../state/queryClient";
import { radii, spacing, typography, useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, showToast } from "../../ui";

const MAX_LENGTH = 2000;

function addToCache(conversationId: string, message: Message) {
  queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(conversationId), (old) => {
    if (!old || old.pages.length === 0 || old.pages[0].messages.some((m) => m.id === message.id)) {
      return old;
    }
    const [first, ...rest] = old.pages;
    return { ...old, pages: [{ ...first, messages: [...first.messages, message] }, ...rest] };
  });
}

function removeFromCache(conversationId: string, id: string) {
  queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(conversationId), (old) =>
    old ? { ...old, pages: old.pages.map((p) => ({ ...p, messages: p.messages.filter((m) => m.id !== id) })) } : old
  );
}

export default function ChatScreen({ route, navigation }: AppScreenProps<"Chat">) {
  const { conversationId } = route.params;
  const { colors } = useTheme();
  const { user } = useAuth();
  const conversation = useQuery({
    queryKey: queryKeys.conversation(conversationId),
    queryFn: () => chatApi.get(conversationId)
  });
  const messages = useMessages(conversationId);
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const lastMarked = useRef<string | null>(null);

  const ordered = useMemo(() => {
    const pages = messages.data?.pages ?? [];
    const chronological = [...pages].reverse().flatMap((p) => p.messages);
    return chronological.reverse(); // newest first for the inverted list
  }, [messages.data]);
  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;

  // Mark as read whenever a newer message from the other member is visible.
  useEffect(() => {
    const latestIncoming = ordered.find((m) => m.senderId !== user?.id);
    if (!latestIncoming || lastMarked.current === latestIncoming.id) {
      return;
    }
    lastMarked.current = latestIncoming.id;
    chatApi
      .markRead(conversationId)
      .then(() => {
        void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      })
      .catch(() => {
        lastMarked.current = null;
      });
  }, [ordered, conversationId, user?.id]);

  const lastOwnRead = useMemo(() => {
    const lastOwn = ordered.find((m) => m.senderId === user?.id);
    if (!lastOwn) {
      return null;
    }
    const read = !!otherLastReadAt && new Date(otherLastReadAt).getTime() >= new Date(lastOwn.createdAt).getTime();
    return { id: lastOwn.id, read };
  }, [ordered, otherLastReadAt, user?.id]);

  async function send() {
    const body = draft.trim();
    if (!body || !user) {
      return;
    }
    const temp: Message = {
      id: `pending-${Date.now()}`,
      conversationId,
      senderId: user.id,
      body,
      createdAt: new Date().toISOString()
    };
    setDraft("");
    addToCache(conversationId, temp);
    try {
      const saved = await chatApi.send(conversationId, body);
      removeFromCache(conversationId, temp.id);
      addToCache(conversationId, saved);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
    } catch (e) {
      removeFromCache(conversationId, temp.id);
      setDraft(body);
      showToast(errorMessage(e, "Message non envoyé."), "error");
    }
  }

  const gone =
    (conversation.error instanceof ApiError && conversation.error.status === 404) ||
    (messages.error instanceof ApiError && messages.error.status === 404);

  if (gone) {
    return (
      <Screen>
        <EmptyState
          actionLabel="Retour"
          icon="chatbubbles-outline"
          message="Cette conversation nâest plus disponible."
          onAction={() => navigation.goBack()}
          title="Conversation fermée"
        />
      </Screen>
    );
  }

  const other = conversation.data?.other;

  return (
    <Screen contentStyle={styles.noPad} edges={["top", "left", "right", "bottom"]} testID="chat-screen">
      <View style={[styles.header, { borderColor: colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <Pressable
          accessibilityRole="button"
          disabled={!other}
          onPress={() =>
            other &&
            navigation.navigate("ProfileDetail", { userId: other.userId, conversationId, matchId: conversation.data?.matchId })
          }
          style={styles.headerWho}
        >
          <Avatar size={40} uri={other?.photoUrl} />
          <View style={styles.flex}>
            <Text numberOfLines={1} variant="heading">
              {other ? `${other.firstName}, ${other.age}` : "…"}
            </Text>
            {other?.isDemo ? (
              <Text tone="subtle" variant="caption">
                Profil de démonstration
              </Text>
            ) : null}
          </View>
        </Pressable>
        <IconButton
          icon="ellipsis-horizontal"
          label="Options de la conversation"
          onPress={() => setMenuOpen(true)}
          testID="chat-menu"
        />
      </View>

      {messages.isLoading ? (
        <LoadingState />
      ) : messages.isError ? (
        <ErrorState onRetry={() => messages.refetch()} />
      ) : (
        <FlatList
          ListEmptyComponent={
            <View style={[styles.emptyWrap, { transform: [{ scaleY: -1 }] }]}>
              <Text center tone="muted">
                Vous avez matché{other ? ` avec ${other.firstName}` : ""} ! Lancez la conversation avec un message sincère.
              </Text>
            </View>
          }
          ListFooterComponent={
            messages.isFetchingNextPage ? <ActivityIndicator color={colors.primary} style={styles.older} /> : null
          }
          contentContainerStyle={styles.list}
          data={ordered}
          inverted
          keyExtractor={(m) => m.id}
          keyboardShouldPersistTaps="handled"
          onEndReached={() => {
            if (messages.hasNextPage && !messages.isFetchingNextPage) {
              void messages.fetchNextPage();
            }
          }}
          onEndReachedThreshold={0.3}
          renderItem={({ item, index }) => {
            const mine = item.senderId === user?.id;
            const older = ordered[index + 1];
            const showDay = !older || formatDayLabel(older.createdAt) !== formatDayLabel(item.createdAt);
            const pending = item.id.startsWith("pending-");
            return (
              <View>
                {showDay ? (
                  <Text center style={styles.day} tone="subtle" variant="caption">
                    {formatDayLabel(item.createdAt)}
                  </Text>
                ) : null}
                <View style={[styles.bubbleRow, mine ? styles.right : styles.left]}>
                  <View
                    style={[
                      styles.bubble,
                      mine
                        ? { backgroundColor: colors.primary, borderBottomRightRadius: 6 }
                        : {
                            backgroundColor: colors.surface,
                            borderColor: colors.border,
                            borderWidth: 1,
                            borderBottomLeftRadius: 6
                          },
                      pending ? { opacity: 0.6 } : null
                    ]}
                    testID={mine ? "message-mine" : "message-theirs"}
                  >
                    <Text style={{ color: mine ? colors.onPrimary : colors.text }}>{item.body}</Text>
                    <Text style={[styles.time, { color: mine ? colors.onPrimary : colors.textSubtle }]} variant="caption">
                      {formatMessageTime(item.createdAt)}
                    </Text>
                  </View>
                </View>
                {lastOwnRead?.id === item.id ? (
                  <Text style={styles.receipt} tone="subtle" testID="read-receipt" variant="caption">
                    {lastOwnRead.read ? "Lu" : "Envoyé"}
                  </Text>
                ) : null}
              </View>
            );
          }}
        />
      )}

      <View style={[styles.composer, { borderColor: colors.border, backgroundColor: colors.background }]}>
        <TextInput
          accessibilityLabel="Votre message"
          maxLength={MAX_LENGTH}
          multiline
          onChangeText={setDraft}
          placeholder="Écrire un message…"
          placeholderTextColor={colors.textSubtle}
          style={[
            styles.input,
            typography.body,
            { color: colors.text, backgroundColor: colors.surface, borderColor: colors.border }
          ]}
          testID="chat-input"
          value={draft}
        />
        <IconButton
          background={draft.trim() ? colors.primary : colors.surfaceAlt}
          color={draft.trim() ? colors.onPrimary : colors.textSubtle}
          disabled={!draft.trim()}
          icon="arrow-up"
          label="Envoyer"
          onPress={send}
          size={46}
          testID="chat-send"
        />
      </View>

      {other && conversation.data ? (
        <SafetyMenu
          firstName={other.firstName}
          matchId={conversation.data.matchId}
          onClose={() => setMenuOpen(false)}
          onHideConversation={async () => {
            setMenuOpen(false);
            try {
              await chatApi.hide(conversationId);
              void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
              showToast("Conversation supprimée de votre liste.", "success");
              navigation.goBack();
            } catch (e) {
              showToast(errorMessage(e), "error");
            }
          }}
          onRemoved={() => navigation.goBack()}
          onViewProfile={() => {
            setMenuOpen(false);
            navigation.navigate("ProfileDetail", { userId: other.userId, conversationId, matchId: conversation.data?.matchId });
          }}
          userId={other.userId}
          visible={menuOpen}
        />
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  noPad: { padding: 0, gap: 0 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.xs,
    paddingHorizontal: spacing.xs,
    paddingVertical: spacing.xs,
    borderBottomWidth: 1
  },
  headerWho: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm },
  flex: { flex: 1 },
  list: { padding: spacing.md, gap: 4, flexGrow: 1 },
  emptyWrap: { flex: 1, justifyContent: "center", padding: spacing.xl },
  older: { margin: spacing.md },
  day: { marginVertical: spacing.sm },
  bubbleRow: { flexDirection: "row", marginVertical: 2 },
  left: { justifyContent: "flex-start" },
  right: { justifyContent: "flex-end" },
  bubble: { maxWidth: "80%", borderRadius: radii.md + 2, paddingHorizontal: spacing.sm + 2, paddingVertical: spacing.xs, gap: 2 },
  time: { alignSelf: "flex-end", opacity: 0.75, fontSize: 11 },
  receipt: { alignSelf: "flex-end", marginTop: 2, marginRight: 4 },
  composer: { flexDirection: "row", alignItems: "flex-end", gap: spacing.xs, padding: spacing.sm, borderTopWidth: 1 },
  input: {
    flex: 1,
    minHeight: 46,
    maxHeight: 140,
    borderWidth: 1,
    borderRadius: 23,
    paddingHorizontal: spacing.md,
    paddingTop: 11,
    paddingBottom: 11
  }
});
