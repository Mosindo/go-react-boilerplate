import React, { useEffect, useLayoutEffect, useMemo, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, StyleSheet, View } from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { errorMessage, isApiError } from "../../api/client";
import { fetchMatch, listMessages, markConversationRead, sendMessage } from "../../api/matches";
import { queryKeys } from "../../api/queryKeys";
import type { Message } from "../../api/types";
import { ReportSheet } from "../../features/safety/ReportSheet";
import { useSafetyActions } from "../../features/safety/useSafetyActions";
import type { AppScreenProps } from "../../navigation/types";
import { addMessageToCache, updateMatchInCache } from "../../realtime/cache";
import { setActiveConversation, useRealtimeConnected } from "../../realtime/state";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, IconButton, Input, Loading, MenuItem, Sheet, Text, showToast } from "../../shared/ui";
import { formatMessageTime } from "../../utils/format";
import { MAX_MESSAGE_LENGTH } from "../../utils/validation";

function MessageBubble({ message, mine, showRead }: { message: Message; mine: boolean; showRead: boolean }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View style={[styles.bubbleRow, mine ? styles.mine : styles.theirs]} testID={`message-${message.id}`}>
      <View
        style={[
          styles.bubble,
          {
            backgroundColor: mine ? colors.accent : colors.surface,
            borderColor: mine ? colors.accent : colors.border,
            borderRadius: radii.lg,
            paddingHorizontal: spacing.md,
            paddingVertical: spacing.xs + 2
          },
          mine ? { borderBottomRightRadius: 6 } : { borderBottomLeftRadius: 6 }
        ]}
      >
        <Text tone={mine ? "onAccent" : "default"} selectable>
          {message.body}
        </Text>
      </View>
      <Text variant="caption" tone="subtle" style={{ marginTop: 2, marginHorizontal: spacing.xs }}>
        {formatMessageTime(message.createdAt)}
        {showRead ? " · Read" : ""}
      </Text>
    </View>
  );
}

export default function ConversationScreen({ navigation, route }: AppScreenProps<"Conversation">) {
  const { matchId } = route.params;
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const queryClient = useQueryClient();
  const { me } = useSession();
  const connected = useRealtimeConnected();
  const safety = useSafetyActions();
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const [reportOpen, setReportOpen] = useState(false);

  const matchQuery = useQuery({ queryKey: queryKeys.match(matchId), queryFn: () => fetchMatch(matchId) });
  const messagesQuery = useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => listMessages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => (lastPage.hasMore ? lastPage.messages[0]?.id : undefined),
    refetchInterval: connected ? false : 5_000
  });

  const name = matchQuery.data?.user.firstName ?? route.params.name ?? "Conversation";
  const otherUserId = matchQuery.data?.user.userId;

  useLayoutEffect(() => {
    navigation.setOptions({
      title: name,
      headerRight: () => <IconButton glyph="⋯" size={36} accessibilityLabel="Conversation options" onPress={() => setMenuOpen(true)} testID="conversation-menu-button" />
    });
  }, [name, navigation]);

  useFocusEffect(
    React.useCallback(() => {
      setActiveConversation(matchId);
      return () => setActiveConversation(null);
    }, [matchId])
  );

  // Newest first for the inverted list: pages are newest-first, messages inside a page are chronological.
  const items = useMemo(
    () => (messagesQuery.data?.pages ?? []).flatMap((page) => [...page.messages].reverse()),
    [messagesQuery.data]
  );
  const latestIncomingId = items.find((message) => message.senderUserId !== me?.id)?.id;
  const lastReadMineId = items.find((message) => message.senderUserId === me?.id && message.read)?.id;
  const newestIsMine = items[0]?.senderUserId === me?.id;

  // Mark as read on open and whenever a new incoming message lands while the screen is open.
  useEffect(() => {
    if (!latestIncomingId) {
      return;
    }
    markConversationRead(matchId)
      .then(() => {
        updateMatchInCache(queryClient, matchId, (match) => ({ ...match, unreadCount: 0 }));
        void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      })
      .catch(() => undefined);
  }, [latestIncomingId, matchId, queryClient]);

  const send = useMutation({
    mutationFn: (body: string) => sendMessage(matchId, body),
    onSuccess: (message) => {
      addMessageToCache(queryClient, message);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    },
    onError: (error, body) => {
      setDraft((current) => current || body);
      showToast({ title: "Message not sent", body: errorMessage(error), tone: "error" });
    }
  });

  function submit() {
    const body = draft.trim();
    if (!body || send.isPending) {
      return;
    }
    setDraft("");
    send.mutate(body);
  }

  function leave() {
    setMenuOpen(false);
    navigation.goBack();
  }

  if (matchQuery.isError && isApiError(matchQuery.error) && matchQuery.error.status === 404) {
    return <EmptyState title="This conversation is no longer available" message="The match may have ended." actionLabel="Back to matches" onAction={() => navigation.goBack()} />;
  }

  return (
    <KeyboardAvoidingView
      behavior={Platform.OS === "ios" ? "padding" : undefined}
      keyboardVerticalOffset={Platform.OS === "ios" ? insets.top + 44 : 0}
      style={[styles.flex, { backgroundColor: colors.background }]}
      testID="conversation-screen"
    >
      {messagesQuery.isPending ? (
        <Loading />
      ) : messagesQuery.isError ? (
        <ErrorState message={errorMessage(messagesQuery.error)} onRetry={() => void messagesQuery.refetch()} />
      ) : (
        <FlatList
          inverted
          data={items}
          keyExtractor={(item) => item.id}
          contentContainerStyle={{ padding: spacing.lg, flexGrow: 1 }}
          onEndReached={() => {
            if (messagesQuery.hasNextPage && !messagesQuery.isFetchingNextPage) {
              void messagesQuery.fetchNextPage();
            }
          }}
          onEndReachedThreshold={0.3}
          ListFooterComponent={messagesQuery.isFetchingNextPage ? <Loading /> : null}
          ListEmptyComponent={
            <View style={[styles.empty, styles.flip]}>
              <Avatar photo={matchQuery.data?.user.photo} name={name} size={88} />
              <Text variant="heading" align="center" style={{ marginTop: spacing.md }}>
                You matched with {name}
              </Text>
              <Text tone="muted" align="center" style={{ marginTop: spacing.xs }}>
                Break the ice — ask about something on their profile.
              </Text>
            </View>
          }
          renderItem={({ item }) => (
            <MessageBubble
              message={item}
              mine={item.senderUserId === me?.id}
              showRead={item.id === lastReadMineId && newestIsMine}
            />
          )}
        />
      )}
      <View
        style={[
          styles.composer,
          { borderTopColor: colors.border, backgroundColor: colors.surface, padding: spacing.sm, paddingBottom: Math.max(insets.bottom, spacing.sm), gap: spacing.sm }
        ]}
      >
        <View style={styles.flex}>
          <Input
            value={draft}
            onChangeText={setDraft}
            placeholder="Write a message…"
            accessibilityLabel="Message"
            multiline
            maxLength={MAX_MESSAGE_LENGTH}
            style={styles.input}
            testID="conversation-input"
          />
        </View>
        <IconButton
          glyph="➤"
          tone="accent"
          size={48}
          accessibilityLabel="Send message"
          disabled={!draft.trim() || send.isPending}
          onPress={submit}
          testID="conversation-send-button"
        />
      </View>

      <Sheet visible={menuOpen} title={name} onClose={() => setMenuOpen(false)}>
        {otherUserId ? (
          <MenuItem
            label="View profile"
            onPress={() => {
              setMenuOpen(false);
              navigation.navigate("ProfileDetail", { userId: otherUserId, matchId });
            }}
          />
        ) : null}
        <MenuItem
          label="Hide conversation"
          description="Removes it from your list until a new message arrives."
          onPress={() => safety.hide.mutate(matchId, { onSuccess: leave })}
        />
        <MenuItem
          label="Unmatch"
          description="Ends the match and deletes the conversation for both of you."
          destructive
          onPress={() => safety.unmatch.mutate(matchId, { onSuccess: leave })}
          testID="conversation-unmatch"
        />
        {otherUserId ? (
          <>
            <MenuItem
              label={`Block ${name}`}
              description="They won't be able to see you or message you."
              destructive
              onPress={() =>
                safety.block.mutate(otherUserId, {
                  onSuccess: () => {
                    showToast({ title: `${name} is blocked`, tone: "success" });
                    leave();
                  }
                })
              }
              testID="conversation-block"
            />
            <MenuItem
              label={`Report ${name}`}
              destructive
              onPress={() => {
                setMenuOpen(false);
                setReportOpen(true);
              }}
              testID="conversation-report"
            />
          </>
        ) : null}
      </Sheet>
      {otherUserId ? (
        <ReportSheet
          visible={reportOpen}
          userId={otherUserId}
          name={name}
          onClose={() => setReportOpen(false)}
          onDone={() => {
            setReportOpen(false);
            navigation.goBack();
          }}
        />
      ) : null}
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  flip: { transform: [{ scaleY: -1 }] },
  empty: { flex: 1, alignItems: "center", justifyContent: "center", padding: 32 },
  bubbleRow: { marginVertical: 3, maxWidth: "80%" },
  mine: { alignSelf: "flex-end", alignItems: "flex-end" },
  theirs: { alignSelf: "flex-start", alignItems: "flex-start" },
  bubble: { borderWidth: 1 },
  composer: { flexDirection: "row", alignItems: "flex-end", borderTopWidth: StyleSheet.hairlineWidth },
  input: { minHeight: 48, maxHeight: 140 }
});
