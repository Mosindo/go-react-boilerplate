import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  StyleSheet,
  TextInput,
  View
} from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import { useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { SafeAreaView } from "react-native-safe-area-context";
import { clearConversation, fetchConversation, markConversationRead, sendMessage } from "../../api/chat";
import { errorMessage } from "../../api/client";
import { unmatch } from "../../api/matching";
import { queryKeys } from "../../api/queryKeys";
import { blockUser } from "../../api/safety";
import type { Message, MessagesPage } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { useMessages } from "../../features/chat/hooks";
import type { AppScreenProps } from "../../navigation/types";
import { addMessageToCache, useRealtimeEvent } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme";
import { Avatar, Button, Dialog, EmptyState, ErrorState, IconButton, LoadingState, Text, useToast } from "../../ui";
import { clockTime, dayHeading } from "../../utils/format";
import { clientId as newClientId } from "../../utils/validation";

type Pending = { clientId: string; body: string; createdAt: string; failed: boolean };
type Row = { kind: "message"; message: Message } | { kind: "pending"; pending: Pending };

const MAX_LENGTH = 2000;

export default function ChatScreen({ navigation, route }: AppScreenProps<"Chat">) {
  const { conversationId } = route.params;
  const { colors, radii } = useTheme();
  const { user } = useAuth();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<Pending[]>([]);
  const [menu, setMenu] = useState(false);
  const [confirm, setConfirm] = useState<"unmatch" | "block" | "clear" | null>(null);
  const [busy, setBusy] = useState(false);
  const inputRef = useRef<TextInput>(null);

  const conversation = useQuery({
    queryKey: queryKeys.conversation(conversationId),
    queryFn: () => fetchConversation(conversationId)
  });
  const messages = useMessages(conversationId);
  const peer = conversation.data?.peer;

  const list = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const peerLastReadAt = messages.data?.pages[0]?.peerLastReadAt ?? null;
  const rows: Row[] = useMemo(
    () => [
      ...[...pending].reverse().map((p) => ({ kind: "pending" as const, pending: p })),
      ...list.map((m) => ({ kind: "message" as const, message: m }))
    ],
    [pending, list]
  );

  // The newest own message the peer has read gets the "Lu" marker.
  const lastReadOwnId = useMemo(() => {
    if (!peerLastReadAt) return null;
    const readAt = new Date(peerLastReadAt).getTime();
    return list.find((m) => m.senderId === user?.id && new Date(m.createdAt).getTime() <= readAt)?.id ?? null;
  }, [list, peerLastReadAt, user?.id]);

  const newestFromPeer = list.find((m) => m.senderId !== user?.id)?.id;
  const markRead = useCallback(() => {
    void markConversationRead(conversationId)
      .then(() => {
        void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
        void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      })
      .catch(() => undefined);
  }, [conversationId, queryClient]);

  useFocusEffect(
    useCallback(() => {
      if (newestFromPeer) markRead();
    }, [newestFromPeer, markRead])
  );

  useRealtimeEvent((event) => {
    if (event.type === "match.removed" && event.data.conversationId === conversationId) {
      toast.show("Cette conversation n'est plus disponible.");
      navigation.goBack();
    }
  });

  // A 404 means the match ended (unmatch/block) while the screen was open.
  useEffect(() => {
    if (conversation.isError || messages.isError) {
      const status = (conversation.error ?? messages.error) as { status?: number } | null;
      if (status?.status === 404) {
        toast.show("Cette conversation n'est plus disponible.");
        navigation.goBack();
      }
    }
  }, [conversation.isError, conversation.error, messages.isError, messages.error, navigation, toast]);

  const deliver = async (item: Pending) => {
    try {
      const message = await sendMessage(conversationId, item.body, item.clientId);
      queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(conversationId), (data) =>
        addMessageToCache(data, message)
      );
      setPending((current) => current.filter((p) => p.clientId !== item.clientId));
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
    } catch (error) {
      setPending((current) => current.map((p) => (p.clientId === item.clientId ? { ...p, failed: true } : p)));
      toast.show(errorMessage(error, "Message non envoyé."), "error");
    }
  };

  const send = () => {
    const body = draft.trim();
    if (!body) return;
    const item: Pending = { clientId: newClientId(), body, createdAt: new Date().toISOString(), failed: false };
    setPending((current) => [...current, item]);
    setDraft("");
    void deliver(item);
  };

  const retry = (item: Pending) => {
    setPending((current) => current.map((p) => (p.clientId === item.clientId ? { ...p, failed: false } : p)));
    void deliver(item);
  };

  const runConfirmed = async () => {
    if (!confirm || !conversation.data) return;
    setBusy(true);
    try {
      if (confirm === "unmatch") {
        await unmatch(conversation.data.matchId);
      } else if (confirm === "block") {
        await blockUser(conversation.data.peer.id);
      } else {
        await clearConversation(conversationId);
        await messages.refetch();
        setConfirm(null);
        toast.show("Historique effacé de votre côté.", "success");
        return;
      }
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      toast.show(confirm === "block" ? "Membre bloqué." : "Match supprimé.", "success");
      navigation.goBack();
    } catch (error) {
      toast.show(errorMessage(error), "error");
    } finally {
      setBusy(false);
    }
  };

  const renderRow = ({ item, index }: { item: Row; index: number }) => {
    const mine = item.kind === "pending" || item.message.senderId === user?.id;
    const body = item.kind === "pending" ? item.pending.body : item.message.body;
    const createdAt = item.kind === "pending" ? item.pending.createdAt : item.message.createdAt;
    const older = rows[index + 1];
    const olderAt = older ? (older.kind === "pending" ? older.pending.createdAt : older.message.createdAt) : null;
    const showDay = !olderAt || dayHeading(olderAt) !== dayHeading(createdAt);
    const failed = item.kind === "pending" && item.pending.failed;

    return (
      <View>
        {showDay ? (
          <Text variant="caption" tone="subtle" align="center" style={styles.day}>
            {dayHeading(createdAt)}
          </Text>
        ) : null}
        <Pressable
          disabled={!failed}
          onPress={() => item.kind === "pending" && retry(item.pending)}
          style={[styles.bubbleRow, mine ? styles.mineRow : styles.theirRow]}
        >
          <View
            style={[
              styles.bubble,
              {
                borderRadius: radii.lg,
                backgroundColor: mine ? colors.primary : colors.surface,
                borderColor: mine ? colors.primary : colors.border,
                opacity: item.kind === "pending" && !failed ? 0.7 : 1
              },
              mine ? styles.mineBubble : styles.theirBubble
            ]}
          >
            <Text style={{ color: mine ? colors.primaryText : colors.text }}>{body}</Text>
          </View>
          <Text variant="caption" tone={failed ? "danger" : "subtle"} style={styles.meta}>
            {failed
              ? "Échec — toucher pour réessayer"
              : item.kind === "pending"
                ? "Envoi…"
                : `${clockTime(createdAt)}${item.message.id === lastReadOwnId ? " · Lu" : ""}`}
          </Text>
        </Pressable>
      </View>
    );
  };

  return (
    <SafeAreaView
      style={[styles.flex, { backgroundColor: colors.background }]}
      edges={["top", "left", "right", "bottom"]}
    >
      <View style={[styles.header, { borderColor: colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <Pressable
          style={styles.peer}
          disabled={!peer}
          onPress={() => peer && navigation.navigate("ProfileDetail", { userId: peer.id })}
          accessibilityRole="button"
          accessibilityLabel={peer ? `Voir le profil de ${peer.firstName}` : undefined}
        >
          <Avatar uri={peer?.photoUrl} name={peer?.firstName ?? "?"} size={40} />
          <View>
            <Text weight="600">{peer ? `${peer.firstName}, ${peer.age}` : " "}</Text>
            {peer?.isDemo ? (
              <Text variant="caption" tone="subtle">
                Profil de démonstration
              </Text>
            ) : null}
          </View>
        </Pressable>
        <IconButton
          icon="ellipsis-vertical"
          label="Options de la conversation"
          onPress={() => setMenu(true)}
          disabled={!conversation.data}
        />
      </View>

      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {messages.isPending ? (
          <LoadingState />
        ) : messages.isError && rows.length === 0 ? (
          <ErrorState message={errorMessage(messages.error)} onRetry={() => void messages.refetch()} />
        ) : rows.length === 0 ? (
          <EmptyState
            icon="chatbubbles-outline"
            title={peer ? `Dites bonjour à ${peer.firstName}` : "Nouvelle conversation"}
            message="Un message simple et sincère est souvent le meilleur."
          />
        ) : (
          <FlatList
            inverted
            data={rows}
            keyExtractor={(r) => (r.kind === "pending" ? r.pending.clientId : r.message.id)}
            renderItem={renderRow}
            contentContainerStyle={styles.messages}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && void messages.fetchNextPage()}
            onEndReachedThreshold={0.3}
            ListFooterComponent={messages.isFetchingNextPage ? <ActivityIndicator color={colors.primary} /> : null}
            keyboardShouldPersistTaps="handled"
          />
        )}

        <View style={[styles.composer, { borderColor: colors.border, backgroundColor: colors.background }]}>
          <TextInput
            ref={inputRef}
            value={draft}
            onChangeText={setDraft}
            placeholder="Votre message…"
            placeholderTextColor={colors.textSubtle}
            multiline
            maxLength={MAX_LENGTH}
            accessibilityLabel="Votre message"
            testID="chat-input"
            style={[
              styles.input,
              {
                color: colors.text,
                backgroundColor: colors.surface,
                borderColor: colors.border,
                borderRadius: radii.lg
              }
            ]}
            onKeyPress={(e) => {
              // Web: Enter sends, Shift+Enter adds a line.
              const native = e.nativeEvent as unknown as { key: string; shiftKey?: boolean };
              if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
          />
          <IconButton
            icon="send"
            label="Envoyer"
            onPress={send}
            disabled={!draft.trim()}
            color={colors.primaryText}
            background={colors.primary}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>

      <Dialog visible={menu} title="Conversation" onClose={() => setMenu(false)}>
        <Button
          label="Effacer l'historique (pour moi)"
          icon="trash-outline"
          variant="secondary"
          onPress={() => {
            setMenu(false);
            setConfirm("clear");
          }}
        />
        <Button
          label="Supprimer le match"
          icon="heart-dislike-outline"
          variant="secondary"
          onPress={() => {
            setMenu(false);
            setConfirm("unmatch");
          }}
        />
        <Button
          label="Signaler"
          icon="flag-outline"
          variant="secondary"
          onPress={() => {
            setMenu(false);
            if (peer) navigation.navigate("Report", { userId: peer.id, firstName: peer.firstName });
          }}
        />
        <Button
          label="Bloquer"
          icon="ban-outline"
          variant="danger"
          onPress={() => {
            setMenu(false);
            setConfirm("block");
          }}
        />
      </Dialog>
      <Dialog
        visible={!!confirm}
        title={
          confirm === "block"
            ? `Bloquer ${peer?.firstName ?? ""} ?`
            : confirm === "unmatch"
              ? "Supprimer ce match ?"
              : "Effacer l'historique ?"
        }
        message={
          confirm === "clear"
            ? "Les messages actuels disparaîtront de votre côté uniquement."
            : "La conversation sera supprimée pour vous deux et vous ne vous reverrez plus dans Découvrir."
        }
        onClose={() => setConfirm(null)}
      >
        <Button label="Confirmer" variant="danger" onPress={() => void runConfirmed()} loading={busy} />
        <Button label="Annuler" variant="ghost" onPress={() => setConfirm(null)} />
      </Dialog>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
    paddingHorizontal: 8,
    paddingVertical: 6,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  peer: { flex: 1, flexDirection: "row", alignItems: "center", gap: 10 },
  messages: { padding: 16, gap: 2, maxWidth: 760, width: "100%", alignSelf: "center" },
  day: { marginVertical: 12 },
  bubbleRow: { marginVertical: 3, maxWidth: "82%" },
  mineRow: { alignSelf: "flex-end", alignItems: "flex-end" },
  theirRow: { alignSelf: "flex-start", alignItems: "flex-start" },
  bubble: { paddingHorizontal: 14, paddingVertical: 10, borderWidth: 1 },
  mineBubble: { borderBottomRightRadius: 6 },
  theirBubble: { borderBottomLeftRadius: 6 },
  meta: { marginTop: 3, marginHorizontal: 4 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 10,
    padding: 12,
    borderTopWidth: StyleSheet.hairlineWidth
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    borderWidth: 1,
    paddingHorizontal: 14,
    paddingTop: 11,
    paddingBottom: 11,
    fontSize: 16
  }
});
