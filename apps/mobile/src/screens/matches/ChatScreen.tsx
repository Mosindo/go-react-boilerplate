import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, KeyboardAvoidingView, Platform, Pressable, TextInput, View } from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { SafeAreaView } from "react-native-safe-area-context";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { useMatch, useMessages, useMyProfile } from "../../api/hooks";
import { queryKeys } from "../../api/queryKeys";
import { chatApi } from "../../api/social";
import type { Message, MessagesPage } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { useSafetyMenu } from "../../components/SafetyMenu";
import { clockTime, dayLabel } from "../../lib/format";
import type { AppStackParamList } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, ErrorState, IconButton, LoadingState, MessageState, Text, toast } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "Chat">;

type LocalMessage = Message & { status?: "sending" | "failed" };

const MAX_LENGTH = 2000;

export function ChatScreen({ navigation, route }: Props) {
  const t = useTheme();
  const { matchId } = route.params;
  const queryClient = useQueryClient();
  const { user } = useAuth();
  const me = useMyProfile();
  const myId = me.data?.userId ?? user?.id ?? "";
  const { connected } = useRealtime();
  const match = useMatch(matchId);
  const messages = useMessages(matchId);
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<LocalMessage[]>([]);
  const inputRef = useRef<TextInput>(null);

  // Without a live socket (e.g. flaky network), fall back to light polling.
  useEffect(() => {
    if (connected) {
      return;
    }
    const id = setInterval(() => void messages.refetch(), 10_000);
    return () => clearInterval(id);
  }, [connected, messages]);

  const name = match.data?.user.firstName ?? "";
  const safety = useSafetyMenu({
    userId: match.data?.user.userId ?? "",
    name,
    matchId,
    onEnded: () => navigation.popToTop()
  });

  const serverMessages = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;
  const all: LocalMessage[] = useMemo(() => [...pending.slice().reverse(), ...serverMessages], [pending, serverMessages]);
  const newestIncoming = serverMessages.find((m) => m.senderId !== myId)?.id;

  const markRead = useCallback(() => {
    chatApi
      .markRead(matchId)
      .then(() => {
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      })
      .catch(() => undefined);
  }, [matchId, queryClient]);

  // Mark as read when the conversation is shown and whenever a new message arrives while it is open.
  useFocusEffect(
    useCallback(() => {
      if (newestIncoming) {
        markRead();
      }
    }, [markRead, newestIncoming])
  );

  const send = async (body: string, retryOf?: string) => {
    const text = body.trim();
    if (!text) {
      return;
    }
    const localId = retryOf ?? `local-${Date.now()}`;
    const local: LocalMessage = {
      id: localId,
      matchId,
      senderId: myId,
      body: text,
      createdAt: new Date().toISOString(),
      status: "sending"
    };
    setPending((cur) => [...cur.filter((m) => m.id !== localId), local]);
    if (!retryOf) {
      setDraft("");
    }
    try {
      const saved = await chatApi.send(matchId, text);
      queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(matchId), (data) => {
        if (!data || data.pages.length === 0) {
          return data;
        }
        const [first, ...rest] = data.pages;
        if (first.messages.some((m) => m.id === saved.id)) {
          return data;
        }
        return { ...data, pages: [{ ...first, messages: [saved, ...first.messages] }, ...rest] };
      });
      setPending((cur) => cur.filter((m) => m.id !== localId));
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    } catch (e) {
      setPending((cur) => cur.map((m) => (m.id === localId ? { ...m, status: "failed" } : m)));
      if (e instanceof ApiError && e.code === "match_not_found") {
        void match.refetch();
      }
      toast(errorMessage(e), "error");
    }
  };

  if (match.isLoading || messages.isLoading) {
    return <LoadingState />;
  }
  if (match.isError || messages.isError) {
    const gone = (match.error ?? messages.error) instanceof ApiError && ((match.error ?? messages.error) as ApiError).status === 404;
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: t.colors.background }}>
        {gone ? (
          <MessageState
            icon="chatbubbles-outline"
            title="Conversation unavailable"
            message="This match has ended."
            actionLabel="Back to matches"
            onAction={() => navigation.goBack()}
          />
        ) : (
          <ErrorState
            message={errorMessage(match.error ?? messages.error)}
            onRetry={() => {
              void match.refetch();
              void messages.refetch();
            }}
          />
        )}
      </SafeAreaView>
    );
  }

  const lastMineId = all.find((m) => m.senderId === myId && !m.status)?.id;

  return (
    <SafeAreaView edges={["top", "bottom"]} style={{ flex: 1, backgroundColor: t.colors.background }}>
      <View
        style={{
          flexDirection: "row",
          alignItems: "center",
          gap: t.spacing.xs,
          paddingHorizontal: t.spacing.xs,
          paddingVertical: t.spacing.xs,
          borderBottomWidth: 1,
          borderBottomColor: t.colors.border
        }}
      >
        <IconButton icon="chevron-back" label="Back" onPress={() => navigation.goBack()} />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`View ${name}'s profile`}
          onPress={() => match.data && navigation.navigate("ProfileDetail", { userId: match.data.user.userId, matchId })}
          style={{ flex: 1, flexDirection: "row", alignItems: "center", gap: t.spacing.sm }}
        >
          <Avatar path={match.data?.user.photoUrl} size={40} />
          <Text variant="heading" numberOfLines={1}>
            {name}
          </Text>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Conversation options" onPress={safety.open} testID="chat-menu" />
      </View>

      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        <FlatList
          inverted
          data={all}
          keyExtractor={(m) => m.id}
          contentContainerStyle={{ padding: t.spacing.md, gap: 4, flexGrow: 1 }}
          onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && void messages.fetchNextPage()}
          onEndReachedThreshold={0.3}
          ListFooterComponent={messages.isFetchingNextPage ? <ActivityIndicator color={t.colors.primary} style={{ margin: 12 }} /> : null}
          ListEmptyComponent={
            <View style={{ flex: 1, alignItems: "center", justifyContent: "center", gap: t.spacing.sm, transform: [{ scaleY: -1 }] }}>
              <Avatar path={match.data?.user.photoUrl} size={96} />
              <Text variant="heading">You matched with {name}</Text>
              <Text tone="muted" align="center">
                Ask about something from their profile — it’s a great way to start.
              </Text>
            </View>
          }
          renderItem={({ item, index }) => {
            const mine = item.senderId === myId;
            const older = all[index + 1];
            const showDay = !older || dayLabel(older.createdAt) !== dayLabel(item.createdAt);
            const read = mine && !item.status && otherLastReadAt !== null && Date.parse(item.createdAt) <= Date.parse(otherLastReadAt);
            return (
              <View>
                {showDay ? (
                  <Text variant="caption" tone="subtle" align="center" style={{ marginVertical: t.spacing.sm }}>
                    {dayLabel(item.createdAt)}
                  </Text>
                ) : null}
                <Pressable
                  disabled={item.status !== "failed"}
                  onPress={() => void send(item.body, item.id)}
                  accessibilityLabel={item.status === "failed" ? "Message not sent. Tap to retry." : undefined}
                  style={{
                    alignSelf: mine ? "flex-end" : "flex-start",
                    maxWidth: "80%",
                    backgroundColor: mine ? t.colors.primary : t.colors.surfaceMuted,
                    borderRadius: 20,
                    borderBottomRightRadius: mine ? 6 : 20,
                    borderBottomLeftRadius: mine ? 20 : 6,
                    paddingHorizontal: 14,
                    paddingVertical: 9,
                    opacity: item.status === "sending" ? 0.6 : 1
                  }}
                >
                  <Text style={{ color: mine ? t.colors.onPrimary : t.colors.text }} selectable>
                    {item.body}
                  </Text>
                  <Text
                    variant="caption"
                    style={{ color: mine ? t.colors.onPrimary : t.colors.textSubtle, opacity: 0.8, alignSelf: "flex-end", fontSize: 11 }}
                  >
                    {clockTime(item.createdAt)}
                  </Text>
                </Pressable>
                {item.status === "failed" ? (
                  <Text variant="caption" tone="danger" style={{ alignSelf: "flex-end" }}>
                    Not sent · tap to retry
                  </Text>
                ) : null}
                {item.id === lastMineId ? (
                  <Text variant="caption" tone="subtle" style={{ alignSelf: "flex-end", marginTop: 2 }} testID="chat-receipt">
                    {read ? "Seen" : "Sent"}
                  </Text>
                ) : null}
              </View>
            );
          }}
        />
        <View
          style={{
            flexDirection: "row",
            alignItems: "flex-end",
            gap: t.spacing.xs,
            padding: t.spacing.sm,
            borderTopWidth: 1,
            borderTopColor: t.colors.border,
            backgroundColor: t.colors.background
          }}
        >
          <TextInput
            ref={inputRef}
            value={draft}
            onChangeText={setDraft}
            placeholder="Write a message…"
            placeholderTextColor={t.colors.textSubtle}
            accessibilityLabel="Message"
            multiline
            maxLength={MAX_LENGTH}
            testID="chat-input"
            onKeyPress={(e) => {
              // Enter sends on web/desktop keyboards; Shift+Enter keeps a new line.
              const native = e.nativeEvent as { key: string; shiftKey?: boolean };
              if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                e.preventDefault();
                void send(draft);
              }
            }}
            style={[
              t.typography.body,
              {
                flex: 1,
                color: t.colors.text,
                backgroundColor: t.colors.surface,
                borderRadius: 22,
                borderWidth: 1,
                borderColor: t.colors.border,
                paddingHorizontal: 16,
                paddingTop: 11,
                paddingBottom: 11,
                maxHeight: 140
              }
            ]}
          />
          <IconButton
            icon="arrow-up"
            label="Send message"
            size={44}
            background={draft.trim() ? t.colors.primary : t.colors.surfaceMuted}
            color={draft.trim() ? t.colors.onPrimary : t.colors.textSubtle}
            disabled={!draft.trim()}
            onPress={() => void send(draft)}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>
      {safety.element}
    </SafeAreaView>
  );
}
