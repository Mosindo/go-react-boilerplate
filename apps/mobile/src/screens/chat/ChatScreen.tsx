import { useFocusEffect } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  AppState,
  FlatList,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  StyleSheet,
  TextInput,
  View
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { ApiError, errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import type { Message } from "../../api/types";
import { openSafetyMenu } from "../../components/safety";
import { isAppVisible, setActiveConversation } from "../../hooks/activeConversation";
import { keys } from "../../hooks/queryClient";
import { clearUnread, insertMessage, removeMessage, useConversation, useMessages } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { MainStackParamList } from "../../navigation/types";
import { registerPush } from "../../push";
import { useTheme } from "../../theme";
import { Avatar, ErrorState, IconButton, LoadingState, Text, showToast } from "../../ui";
import { formatClock, formatDayLabel, sameDay } from "../../utils/format";

type Props = NativeStackScreenProps<MainStackParamList, "Chat">;

const MAX_LENGTH = 2000;

/** Unique among the messages of one sender in one conversation, which is all the server needs. */
function newClientId(): string {
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
}

let askedForPush = false;

async function askForPushOnce() {
  if (askedForPush) return;
  askedForPush = true;
  await registerPush({ ask: true });
}

export default function ChatScreen({ navigation, route }: Props) {
  const { conversationId } = route.params;
  const { me } = useAuth();
  const client = useQueryClient();
  const { colors, radii, spacing } = useTheme();
  const conversation = useConversation(conversationId);
  const messages = useMessages(conversationId);
  const [draft, setDraft] = useState("");
  const inputRef = useRef<TextInput>(null);
  // The last send that failed. It may have reached the server all the same, so
  // sending the same text again reuses its id.
  const failedSend = useRef<{ body: string; clientId: string } | null>(null);

  const list = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const peerLastReadAt = messages.data?.pages[0]?.peerLastReadAt ?? conversation.data?.peerLastReadAt ?? null;
  const peer = conversation.data?.peer;
  const newestIncoming = list.find((m) => m.senderId !== me?.id)?.id;

  // Mark as read on focus, whenever a new incoming message is displayed, and
  // when the app comes back: a message received in the background is not read.
  const markRead = useCallback(() => {
    if (!isAppVisible()) return;
    client.setQueryData(keys.conversations, (data: Parameters<typeof clearUnread>[0]) => clearUnread(data, conversationId));
    chatApi.markRead(conversationId).catch(() => undefined);
  }, [client, conversationId]);

  useFocusEffect(
    useCallback(() => {
      setActiveConversation(conversationId);
      markRead();
      const appState = AppState.addEventListener("change", (state) => {
        if (state === "active") markRead();
      });
      return () => {
        appState.remove();
        setActiveConversation(null);
      };
    }, [conversationId, markRead])
  );

  useEffect(() => {
    if (newestIncoming) {
      markRead();
    }
  }, [newestIncoming, markRead]);

  const send = async () => {
    const body = draft.trim();
    if (!body || !me) return;
    const clientId = failedSend.current?.body === body ? failedSend.current.clientId : newClientId();
    failedSend.current = null;
    const tempId = `pending-${clientId}`;
    const optimistic: Message = { id: tempId, conversationId, senderId: me.id, body, createdAt: new Date().toISOString(), pending: true };
    setDraft("");
    client.setQueryData(keys.messages(conversationId), (data: Parameters<typeof insertMessage>[0]) => insertMessage(data, optimistic));
    try {
      const saved = await chatApi.send(conversationId, body, clientId);
      client.setQueryData(keys.messages(conversationId), (data: Parameters<typeof insertMessage>[0]) => insertMessage(data, saved, tempId));
      void client.invalidateQueries({ queryKey: keys.conversations });
      // The moment when being told of the answer makes sense.
      void askForPushOnce();
    } catch (e) {
      failedSend.current = { body, clientId };
      client.setQueryData(keys.messages(conversationId), (data: Parameters<typeof removeMessage>[0]) => removeMessage(data, tempId));
      // Give the text back without erasing what was typed meanwhile.
      setDraft((typed) => (typed.trim() ? `${body}\n${typed}`.slice(0, MAX_LENGTH) : body));
      showToast(errorMessage(e, "Message non envoyé."), "error");
    }
  };

  const safety = async () => {
    if (!peer || !conversation.data) return;
    if (await openSafetyMenu({ userId: peer.userId, firstName: peer.firstName, matchId: conversation.data.matchId })) {
      navigation.goBack();
    }
  };

  // Only a 404 means the conversation is over. After any other failure, keep
  // showing what is already loaded.
  const failure = conversation.error ?? messages.error;
  const closed = [conversation.error, messages.error].some((e) => e instanceof ApiError && e.status === 404);
  const reload = () => {
    void conversation.refetch();
    void messages.refetch();
  };

  const renderMessage = ({ item, index }: { item: Message; index: number }) => {
    const mine = item.senderId === me?.id;
    const older = list[index + 1];
    const showDay = !older || !sameDay(older.createdAt, item.createdAt);
    const isLastMine = mine && list.findIndex((m) => m.senderId === me?.id) === index;
    const read = isLastMine && peerLastReadAt && !item.pending && new Date(peerLastReadAt) >= new Date(item.createdAt);
    return (
      <View>
        {showDay ? (
          <Text variant="caption" tone="subtle" align="center" style={{ marginVertical: spacing.sm }}>
            {formatDayLabel(item.createdAt)}
          </Text>
        ) : null}
        <View style={[styles.bubbleRow, mine ? styles.mineRow : null]}>
          <View
            style={[
              styles.bubble,
              {
                borderRadius: radii.lg,
                backgroundColor: mine ? colors.primary : colors.surface,
                borderColor: mine ? colors.primary : colors.border,
                opacity: item.pending ? 0.7 : 1
              },
              mine ? { borderBottomRightRadius: 6 } : { borderBottomLeftRadius: 6 }
            ]}
          >
            <Text tone={mine ? "onPrimary" : "default"} selectable>
              {item.body}
            </Text>
            <Text variant="caption" tone={mine ? "onPrimary" : "subtle"} style={styles.time}>
              {formatClock(new Date(item.createdAt))}
            </Text>
          </View>
        </View>
        {isLastMine ? (
          <Text variant="caption" tone="subtle" align="right" style={styles.receipt} testID="message-receipt">
            {item.pending ? "Envoi…" : read ? "Lu" : "Envoyé"}
          </Text>
        ) : null}
      </View>
    );
  };

  return (
    <SafeAreaView
      style={[styles.flex, { backgroundColor: colors.background }]}
      edges={["top", "left", "right", "bottom"]}
      testID="chat-screen"
    >
      <View style={[styles.header, { borderBottomColor: colors.border, paddingHorizontal: spacing.sm }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="chat-back" />
        <Pressable
          style={styles.peer}
          disabled={!peer}
          accessibilityRole="button"
          accessibilityLabel={peer ? `Voir le profil de ${peer.firstName}` : undefined}
          onPress={() => peer && navigation.navigate("ProfileDetail", { userId: peer.userId })}
        >
          <Avatar uri={peer?.photoUrl} name={peer?.firstName ?? "?"} size={38} />
          <Text variant="heading" numberOfLines={1} style={styles.flex}>
            {peer?.firstName ?? ""}
          </Text>
        </Pressable>
        {peer ? <IconButton icon="ellipsis-horizontal" label="Options de sécurité" onPress={safety} testID="chat-safety" /> : null}
      </View>

      {messages.isLoading ? (
        <LoadingState />
      ) : closed ? (
        <ErrorState message="Cette conversation n'est plus disponible." />
      ) : !messages.data ? (
        <ErrorState message={errorMessage(failure)} onRetry={reload} />
      ) : (
        <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined} keyboardVerticalOffset={0}>
          <FlatList
            inverted
            data={list}
            keyExtractor={(m) => m.id}
            renderItem={renderMessage}
            contentContainerStyle={[styles.listContent, { padding: spacing.md }]}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && messages.fetchNextPage()}
            onEndReachedThreshold={0.4}
            ListFooterComponent={messages.isFetchingNextPage ? <ActivityIndicator color={colors.primary} /> : null}
            ListEmptyComponent={
              <View style={[styles.empty, { transform: [{ scaleY: -1 }] }]}>
                <Avatar uri={peer?.photoUrl} name={peer?.firstName ?? "?"} size={88} ring />
                <Text variant="heading" align="center">
                  Vous avez matché avec {peer?.firstName}
                </Text>
                <Text tone="muted" align="center">
                  Un simple « bonjour » et une question sur son profil, c’est parfait pour commencer.
                </Text>
              </View>
            }
          />
          <View style={[styles.composer, { borderTopColor: colors.border, padding: spacing.sm, backgroundColor: colors.background }]}>
            <TextInput
              ref={inputRef}
              value={draft}
              onChangeText={setDraft}
              placeholder="Votre message…"
              placeholderTextColor={colors.textSubtle}
              multiline
              maxLength={MAX_LENGTH}
              accessibilityLabel="Votre message"
              style={[
                styles.input,
                { color: colors.text, backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg }
              ]}
              testID="chat-input"
            />
            <IconButton
              icon="arrow-up"
              label="Envoyer"
              variant="primary"
              size={44}
              disabled={!draft.trim()}
              onPress={send}
              testID="chat-send"
            />
          </View>
        </KeyboardAvoidingView>
      )}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center", gap: 6, paddingVertical: 6, borderBottomWidth: StyleSheet.hairlineWidth },
  peer: { flex: 1, flexDirection: "row", alignItems: "center", gap: 10 },
  listContent: { flexGrow: 1, width: "100%", maxWidth: 720, alignSelf: "center" },
  bubbleRow: { flexDirection: "row", marginVertical: 3 },
  mineRow: { justifyContent: "flex-end" },
  bubble: { maxWidth: "80%", paddingHorizontal: 14, paddingVertical: 9, borderWidth: 1, gap: 2 },
  time: { opacity: 0.75, alignSelf: "flex-end" },
  receipt: { marginTop: 2, marginRight: 4 },
  empty: { flex: 1, alignItems: "center", justifyContent: "center", gap: 10, padding: 24 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 8,
    borderTopWidth: StyleSheet.hairlineWidth,
    width: "100%",
    maxWidth: 720,
    alignSelf: "center"
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    paddingHorizontal: 14,
    paddingTop: 11,
    paddingBottom: 11,
    fontSize: 16,
    borderWidth: 1,
    outlineStyle: "none"
  } as object
});
