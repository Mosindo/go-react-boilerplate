import React, { memo, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { markConversationRead, sendMessage, unmatch } from "../../api/chat";
import type { Message, MessagesPage } from "../../api/types";
import { SafetyDialogs, type SafetyMode } from "../../components/SafetyDialogs";
import { queryKeys } from "../../hooks/queryClient";
import { useMessages } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import { conversationRemovedKey } from "../../hooks/useRealtime";
import type { MainScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Dialog, EmptyState, ErrorState, IconButton, LoadingState, Text, showToast } from "../../ui";
import { dayHeading, messageTime } from "../../utils/format";
import { MAX_MESSAGE } from "../../utils/validation";

type BubbleProps = {
  message: Message;
  mine: boolean;
  showDay: boolean;
  status: "read" | "sent" | null;
};

const Bubble = memo(function Bubble({ message, mine, showDay, status }: BubbleProps) {
  const theme = useTheme();
  return (
    <View>
      {showDay ? (
        <Text align="center" color="textSubtle" style={styles.day} variant="caption">
          {dayHeading(message.createdAt)}
        </Text>
      ) : null}
      <View style={[styles.bubbleRow, { justifyContent: mine ? "flex-end" : "flex-start" }]}>
        <View
          style={[
            styles.bubble,
            {
              backgroundColor: mine ? theme.colors.accent : theme.colors.surface,
              borderColor: mine ? theme.colors.accent : theme.colors.border,
              borderBottomRightRadius: mine ? 6 : 20,
              borderBottomLeftRadius: mine ? 20 : 6
            }
          ]}
        >
          <Text selectable style={{ color: mine ? theme.colors.onAccent : theme.colors.text }}>
            {message.body}
          </Text>
          <Text
            style={[styles.time, { color: mine ? theme.colors.onAccent : theme.colors.textSubtle }]}
            variant="caption"
          >
            {messageTime(message.createdAt)}
          </Text>
        </View>
      </View>
      {status ? (
        <Text color="textSubtle" style={styles.status} testID={status === "read" ? "message-read" : "message-sent"} variant="caption">
          {status === "read" ? "Lu" : "Envoyé"}
        </Text>
      ) : null}
    </View>
  );
});

function sameDay(a: string, b: string): boolean {
  return new Date(a).toDateString() === new Date(b).toDateString();
}

export default function ConversationScreen({ navigation, route }: MainScreenProps<"Conversation">) {
  const { conversationId, matchId, user } = route.params;
  const theme = useTheme();
  const client = useQueryClient();
  const { me } = useAuth();
  const myId = me?.id ?? "";
  const query = useMessages(conversationId);
  const removed = useQuery({
    queryKey: conversationRemovedKey(conversationId),
    queryFn: () => false,
    initialData: false,
    staleTime: Infinity
  });
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const [confirmUnmatch, setConfirmUnmatch] = useState(false);
  const [safety, setSafety] = useState<SafetyMode>(null);
  const inputRef = useRef<TextInput>(null);

  const messages = useMemo(() => query.data?.pages.flatMap((page) => page.messages) ?? [], [query.data]);
  const otherLastReadAt = query.data?.pages[0]?.otherLastReadAt ?? null;
  const newest = messages[0];
  const lastMineId = messages.find((message) => message.senderId === myId)?.id;
  const notFound = query.error instanceof ApiError && query.error.status === 404;
  const gone = removed.data || notFound;

  const markRead = useMutation({
    mutationFn: () => markConversationRead(conversationId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
    }
  });
  const { mutate: markReadMutate } = markRead;

  const newestId = newest?.id ?? null;
  useEffect(() => {
    if (!gone && query.isSuccess) {
      markReadMutate();
    }
  }, [gone, markReadMutate, newestId, query.isSuccess]);

  const send = useMutation({
    mutationFn: (body: string) => sendMessage(conversationId, body),
    onSuccess: (message) => {
      client.setQueryData<InfiniteData<MessagesPage, string | null>>(queryKeys.messages(conversationId), (data) => {
        if (!data || data.pages.length === 0) return data;
        if (data.pages.some((page) => page.messages.some((item) => item.id === message.id))) return data;
        const [first, ...rest] = data.pages;
        return { ...data, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
      });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
    },
    onError: (error, body) => {
      setDraft(body);
      showToast(errorMessage(error), "error");
    }
  });

  const submit = () => {
    const body = draft.trim();
    if (!body || send.isPending) return;
    setDraft("");
    send.mutate(body);
    inputRef.current?.focus();
  };

  const unmatchMutation = useMutation({
    mutationFn: () => unmatch(matchId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      showToast(`Vous n'êtes plus en contact avec ${user.firstName}`, "success");
      navigation.goBack();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const renderItem = useCallback(
    ({ item, index }: { item: Message; index: number }) => {
      const older = messages[index + 1];
      const mine = item.senderId === myId;
      const status =
        mine && item.id === lastMineId
          ? otherLastReadAt && new Date(otherLastReadAt) >= new Date(item.createdAt)
            ? "read"
            : "sent"
          : null;
      return <Bubble message={item} mine={mine} showDay={!older || !sameDay(older.createdAt, item.createdAt)} status={status} />;
    },
    [lastMineId, messages, myId, otherLastReadAt]
  );

  return (
    <SafeAreaView edges={["top", "bottom"]} style={[styles.flex, { backgroundColor: theme.colors.background }]} testID="conversation-screen">
      <View style={[styles.header, { borderBottomColor: theme.colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="header-back" />
        <Pressable
          accessibilityLabel={`Voir le profil de ${user.firstName}`}
          accessibilityRole="button"
          onPress={() => navigation.navigate("ProfileDetail", { userId: user.userId, source: "chat" })}
          style={styles.headerUser}
        >
          <Avatar name={user.firstName} size={40} uri={user.photoUrl} />
          <View>
            <Text variant="bodyStrong">{user.firstName}</Text>
            <Text color="textMuted" variant="caption">
              {user.age} ans
            </Text>
          </View>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Plus d'options" onPress={() => setMenuOpen(true)} testID="conversation-menu" />
      </View>
      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={styles.flex}>
        {gone ? (
          <EmptyState
            actionLabel="Retour aux messages"
            icon="chatbubble-outline"
            message="Cette conversation n'est plus disponible."
            onAction={() => navigation.goBack()}
            title="Conversation terminée"
          />
        ) : query.isLoading ? (
          <LoadingState />
        ) : query.isError ? (
          <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
        ) : (
          <FlatList
            contentContainerStyle={styles.messages}
            data={messages}
            inverted={messages.length > 0}
            keyboardShouldPersistTaps="handled"
            keyExtractor={(item) => item.id}
            ListEmptyComponent={
              <EmptyState
                icon="hand-left-outline"
                message={`Vous avez matché avec ${user.firstName}. Un simple bonjour suffit pour commencer.`}
                title="Brisez la glace"
              />
            }
            ListFooterComponent={query.isFetchingNextPage ? <LoadingState /> : null}
            onEndReached={() => {
              if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
            }}
            onEndReachedThreshold={0.3}
            renderItem={renderItem}
          />
        )}
        {!gone ? (
          <View style={[styles.composer, { borderTopColor: theme.colors.border, backgroundColor: theme.colors.background }]}>
            <TextInput
              accessibilityLabel="Votre message"
              maxLength={MAX_MESSAGE}
              multiline
              onChangeText={setDraft}
              placeholder="Écrire un message…"
              placeholderTextColor={theme.colors.textSubtle}
              ref={inputRef}
              style={[
                styles.input,
                theme.typography.body,
                { color: theme.colors.text, backgroundColor: theme.colors.surface, borderColor: theme.colors.border }
              ]}
              testID="chat-input"
              value={draft}
              onKeyPress={(event) => {
                // On web, Enter sends and Shift+Enter adds a line break.
                const native = event.nativeEvent as { key: string; shiftKey?: boolean };
                if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                  event.preventDefault();
                  submit();
                }
              }}
            />
            <IconButton
              background="accent"
              color="onAccent"
              disabled={!draft.trim() || send.isPending}
              icon="arrow-up"
              label="Envoyer"
              onPress={submit}
              size={20}
              testID="chat-send"
            />
          </View>
        ) : null}
      </KeyboardAvoidingView>

      <Dialog onClose={() => setMenuOpen(false)} title={user.firstName} visible={menuOpen}>
        <View style={styles.menu}>
          <Button
            icon="person-outline"
            label="Voir le profil"
            onPress={() => {
              setMenuOpen(false);
              navigation.navigate("ProfileDetail", { userId: user.userId, source: "chat" });
            }}
            variant="secondary"
          />
          <Button
            icon="heart-dislike-outline"
            label="Annuler le match"
            onPress={() => {
              setMenuOpen(false);
              setConfirmUnmatch(true);
            }}
            testID="conversation-unmatch"
            variant="secondary"
          />
          <Button
            icon="flag-outline"
            label="Signaler"
            onPress={() => {
              setMenuOpen(false);
              setSafety("report");
            }}
            testID="conversation-report"
            variant="secondary"
          />
          <Button
            icon="ban-outline"
            label="Bloquer"
            onPress={() => {
              setMenuOpen(false);
              setSafety("block");
            }}
            testID="conversation-block"
            variant="danger"
          />
        </View>
      </Dialog>
      <Dialog
        confirmLabel="Annuler le match"
        confirmLoading={unmatchMutation.isPending}
        confirmVariant="danger"
        message={`La conversation sera supprimée pour vous deux et ${user.firstName} ne vous sera plus proposé·e.`}
        onClose={() => setConfirmUnmatch(false)}
        onConfirm={() => unmatchMutation.mutate()}
        title="Annuler ce match ?"
        visible={confirmUnmatch}
      />
      <SafetyDialogs
        firstName={user.firstName}
        mode={safety}
        onClose={() => setSafety(null)}
        onDone={() => navigation.goBack()}
        userId={user.userId}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center", gap: 6, paddingHorizontal: 8, paddingVertical: 6, borderBottomWidth: StyleSheet.hairlineWidth },
  headerUser: { flex: 1, flexDirection: "row", alignItems: "center", gap: 10 },
  messages: { padding: 16, gap: 6, flexGrow: 1 },
  day: { marginVertical: 10 },
  bubbleRow: { flexDirection: "row" },
  bubble: { maxWidth: "80%", paddingHorizontal: 14, paddingVertical: 9, borderRadius: 20, borderWidth: 1, gap: 2 },
  time: { opacity: 0.75, alignSelf: "flex-end", fontSize: 11 },
  status: { alignSelf: "flex-end", marginTop: 2 },
  composer: { flexDirection: "row", alignItems: "flex-end", gap: 10, padding: 10, borderTopWidth: StyleSheet.hairlineWidth },
  input: { flex: 1, maxHeight: 120, minHeight: 44, borderRadius: 22, borderWidth: 1, paddingHorizontal: 16, paddingVertical: 10 },
  menu: { gap: 10 }
});
