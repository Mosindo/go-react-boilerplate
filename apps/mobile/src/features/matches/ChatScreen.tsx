import React, { useEffect, useMemo, useRef, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { ApiError, errorMessage } from "../../api/client";
import { matchesApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { Message, MessagesPage } from "../../api/types";
import { useMe } from "../../auth/AuthProvider";
import { clockTime, dayLabel } from "../../lib/format";
import type { MainStackParamList } from "../../navigation/types";
import { setActiveChat, useRealtimeConnected } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme/ThemeProvider";
import {
  ActionSheet,
  AppText,
  Avatar,
  EmptyState,
  ErrorState,
  IconButton,
  LoadingState,
  Screen,
  confirmAction,
  showToast
} from "../../ui";

type Props = NativeStackScreenProps<MainStackParamList, "Chat">;

type Row = { kind: "message"; message: Message; showDay: boolean };

export default function ChatScreen({ navigation, route }: Props) {
  const { matchId } = route.params;
  const t = useTheme();
  const queryClient = useQueryClient();
  const connected = useRealtimeConnected();
  const myId = useMe().data?.user.id;
  const [draft, setDraft] = useState("");
  const [menu, setMenu] = useState(false);

  const match = useQuery({ queryKey: queryKeys.match(matchId), queryFn: () => matchesApi.get(matchId) });
  const messages = useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => matchesApi.messages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor ?? undefined,
    refetchInterval: connected ? false : 5_000
  });

  useEffect(() => {
    setActiveChat(matchId);
    return () => setActiveChat(null);
  }, [matchId]);

  // Newest-first rows for the inverted list.
  const ordered = useMemo(() => {
    const pages = messages.data?.pages ?? [];
    const all: Message[] = [];
    for (const page of pages) {
      for (let i = page.messages.length - 1; i >= 0; i -= 1) {
        all.push(page.messages[i]);
      }
    }
    return all;
  }, [messages.data]);

  const rows: Row[] = useMemo(
    () =>
      ordered.map((message, i) => {
        const older = ordered[i + 1];
        return {
          kind: "message",
          message,
          showDay: !older || new Date(older.createdAt).toDateString() !== new Date(message.createdAt).toDateString()
        };
      }),
    [ordered]
  );

  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;
  const newestIncoming = ordered.find((m) => m.senderId !== myId)?.id;

  // Mark as read when opening the chat and whenever a new incoming message arrives.
  const lastMarked = useRef<string | undefined>(undefined);
  useEffect(() => {
    if (!messages.isSuccess || lastMarked.current === (newestIncoming ?? "none")) {
      return;
    }
    lastMarked.current = newestIncoming ?? "none";
    matchesApi
      .markRead(matchId)
      .then(() => {
        void queryClient.invalidateQueries({ queryKey: queryKeys.unreadMessages });
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      })
      .catch(() => undefined);
  }, [messages.isSuccess, newestIncoming, matchId, queryClient]);

  const send = useMutation({
    mutationFn: (body: string) => matchesApi.send(matchId, body),
    onSuccess: (message) => {
      queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(queryKeys.messages(matchId), (data) => {
        if (!data || data.pages.length === 0) {
          return data;
        }
        const [newest, ...older] = data.pages;
        if (newest.messages.some((m) => m.id === message.id)) {
          return data;
        }
        return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
      });
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    },
    onError: (e, body) => {
      setDraft(body);
      showToast(errorMessage(e), "error");
    }
  });

  const submit = () => {
    const body = draft.trim();
    if (!body || send.isPending) {
      return;
    }
    setDraft("");
    send.mutate(body);
  };

  const unmatch = async () => {
    const name = match.data?.user.firstName ?? "cette personne";
    if (
      !(await confirmAction(
        `Retirer le match avec ${name} ?`,
        "La conversation sera supprimée pour vous deux.",
        "Retirer"
      ))
    ) {
      return;
    }
    try {
      await matchesApi.unmatch(matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const gone =
    (match.error instanceof ApiError && match.error.status === 404) ||
    (messages.error instanceof ApiError && messages.error.status === 404);

  if (gone) {
    return (
      <Screen>
        <EmptyState
          actionLabel="Retour"
          body="Ce match a été retiré."
          icon="chatbubble-outline"
          onAction={navigation.goBack}
          testID="chat-gone"
          title="Conversation indisponible"
        />
      </Screen>
    );
  }

  const other = match.data?.user;
  const lastMine = ordered.find((m) => m.senderId === myId);

  return (
    <Screen edges={["top", "bottom"]} padded={false} testID="chat-screen">
      <View style={[styles.header, { borderBottomColor: t.colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={navigation.goBack} testID="back-button" />
        <Pressable
          accessibilityLabel={other ? `Voir le profil de ${other.firstName}` : "Profil"}
          accessibilityRole="button"
          disabled={!other}
          onPress={() => other && navigation.navigate("ProfileDetail", { userId: other.id, mode: "match", matchId })}
          style={styles.headerWho}
        >
          <Avatar name={other?.firstName ?? "?"} size={38} url={other?.photos[0]?.url} />
          <AppText numberOfLines={1} testID="chat-title" variant="heading">
            {other?.firstName ?? ""}
          </AppText>
        </Pressable>
        <IconButton
          icon="ellipsis-horizontal"
          label="Options de la conversation"
          onPress={() => setMenu(true)}
          testID="chat-menu"
        />
      </View>

      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={styles.fill}>
        {messages.isPending ? (
          <LoadingState />
        ) : messages.isError ? (
          <ErrorState message={errorMessage(messages.error)} onRetry={() => messages.refetch()} />
        ) : (
          <FlatList
            ListEmptyComponent={
              <View style={styles.emptyChat}>
                <AppText align="center" tone="muted">
                  Vous avez matché avec {other?.firstName ?? "cette personne"}. Lancez la conversation !
                </AppText>
              </View>
            }
            contentContainerStyle={styles.list}
            data={rows}
            inverted={rows.length > 0}
            keyExtractor={(r) => r.message.id}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && messages.fetchNextPage()}
            onEndReachedThreshold={0.3}
            renderItem={({ item }) => {
              const mine = item.message.senderId === myId;
              const isLastMine = lastMine?.id === item.message.id;
              const read =
                isLastMine &&
                otherLastReadAt !== null &&
                Date.parse(otherLastReadAt) >= Date.parse(item.message.createdAt);
              return (
                <View>
                  {item.showDay ? (
                    <AppText align="center" style={styles.day} tone="subtle" variant="caption">
                      {dayLabel(item.message.createdAt)}
                    </AppText>
                  ) : null}
                  <View style={[styles.bubbleRow, mine ? styles.right : styles.left]}>
                    <View
                      style={[
                        styles.bubble,
                        {
                          backgroundColor: mine ? t.colors.bubbleMine : t.colors.bubbleTheirs,
                          borderBottomRightRadius: mine ? 6 : 20,
                          borderBottomLeftRadius: mine ? 20 : 6
                        }
                      ]}
                      testID="chat-message"
                    >
                      <AppText style={{ color: mine ? t.colors.onBubbleMine : t.colors.text }}>
                        {item.message.body}
                      </AppText>
                    </View>
                    <AppText style={styles.meta} tone="subtle" variant="caption">
                      {clockTime(new Date(item.message.createdAt))}
                      {isLastMine ? (read ? " · Lu" : " · Envoyé") : ""}
                    </AppText>
                  </View>
                </View>
              );
            }}
          />
        )}

        <View style={[styles.composer, { borderTopColor: t.colors.border, backgroundColor: t.colors.background }]}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={2000}
            multiline
            onChangeText={setDraft}
            placeholder="Écrire un message…"
            placeholderTextColor={t.colors.textSubtle}
            style={[
              styles.input,
              { color: t.colors.text, backgroundColor: t.colors.surface, borderColor: t.colors.border }
            ]}
            testID="chat-input"
            value={draft}
          />
          <Pressable
            accessibilityLabel="Envoyer"
            accessibilityRole="button"
            disabled={!draft.trim() || send.isPending}
            onPress={submit}
            style={[styles.send, { backgroundColor: draft.trim() ? t.colors.primary : t.colors.surfaceRaised }]}
            testID="chat-send"
          >
            <Ionicons color={draft.trim() ? t.colors.onPrimary : t.colors.textSubtle} name="arrow-up" size={22} />
          </Pressable>
        </View>
      </KeyboardAvoidingView>

      <ActionSheet
        actions={[
          ...(other
            ? [
                {
                  label: "Voir le profil",
                  icon: "person-outline" as const,
                  onPress: () => navigation.navigate("ProfileDetail", { userId: other.id, mode: "match", matchId })
                },
                {
                  label: "Signaler ou bloquer",
                  icon: "flag-outline" as const,
                  destructive: true,
                  testID: "chat-report",
                  onPress: () => navigation.navigate("Report", { userId: other.id, firstName: other.firstName })
                }
              ]
            : []),
          {
            label: "Retirer le match",
            icon: "heart-dislike-outline",
            destructive: true,
            onPress: unmatch,
            testID: "chat-unmatch"
          }
        ]}
        onClose={() => setMenu(false)}
        title={other?.firstName}
        visible={menu}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: 6,
    height: 60,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  headerWho: { flex: 1, flexDirection: "row", alignItems: "center", gap: 10 },
  list: { padding: 14, gap: 4, flexGrow: 1 },
  emptyChat: { flex: 1, justifyContent: "center", padding: 32 },
  day: { marginVertical: 12 },
  bubbleRow: { maxWidth: "82%", marginVertical: 3 },
  left: { alignSelf: "flex-start" },
  right: { alignSelf: "flex-end", alignItems: "flex-end" },
  bubble: { borderRadius: 20, paddingHorizontal: 14, paddingVertical: 10 },
  meta: { marginTop: 3, marginHorizontal: 6 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 10,
    padding: 10,
    borderTopWidth: StyleSheet.hairlineWidth
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    borderRadius: 22,
    borderWidth: 1,
    paddingHorizontal: 16,
    paddingTop: 11,
    paddingBottom: 11,
    fontSize: 16
  },
  send: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" }
});
