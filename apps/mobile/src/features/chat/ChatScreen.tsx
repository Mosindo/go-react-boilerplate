import { useMutation, useQueryClient } from "@tanstack/react-query";
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { errorMessage, mediaUrl } from "../../api/client";
import { chatApi, discoveryApi, safetyApi } from "../../api/lueur";
import type { Message } from "../../api/types";
import { clockTime, dayLabel, isSameDay } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { keys } from "../../state/queryClient";
import { useConversation, useMessages, useSendMessage } from "../../state/queries";
import { useRealtime } from "../../state/RealtimeProvider";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, ConfirmDialog, ErrorState, IconButton, ListRow, LoadingState, Text, showToast } from "../../ui";

type PendingAction = "hide" | "unmatch" | "block" | null;

export function ChatScreen({ navigation, route }: AppScreenProps<"Chat">) {
  const { conversationId } = route.params;
  const { colors } = useTheme();
  const { user } = useAuth();
  const qc = useQueryClient();
  const realtime = useRealtime();
  const conversation = useConversation(conversationId);
  const messages = useMessages(conversationId);
  const send = useSendMessage(conversationId);
  const [draft, setDraft] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);
  const [pending, setPending] = useState<PendingAction>(null);
  const leaving = useRef(false);
  const leave = useCallback(() => {
    if (leaving.current) return;
    leaving.current = true;
    if (navigation.canGoBack()) navigation.goBack();
  }, [navigation]);

  const list = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const peerLastReadAt = messages.data?.pages[0]?.peerLastReadAt ?? null;
  const peer = conversation.data?.peer;
  const newestIncoming = list.find((m) => m.senderUserId !== user?.id)?.id;

  // Mark as read when opening and whenever a new incoming message shows up.
  useEffect(() => {
    if (!messages.isSuccess) return;
    chatApi
      .markRead(conversationId)
      .then(() => {
        void qc.invalidateQueries({ queryKey: keys.badges });
        void qc.invalidateQueries({ queryKey: keys.conversations });
      })
      .catch(() => undefined);
  }, [conversationId, newestIncoming, messages.isSuccess, qc]);

  // Leave when the match ends (unmatch or block from either side).
  useEffect(
    () =>
      realtime.subscribe((event) => {
        if (event.type === "match.ended" && event.data.conversationId === conversationId && !leaving.current && navigation.isFocused()) {
          showToast("Cette conversation n'est plus disponible.");
          leave();
        }
      }),
    [realtime, conversationId, navigation, leave]
  );

  // Fallback polling while the realtime connection is down.
  const { refetch } = messages;
  useEffect(() => {
    if (realtime.connected) return;
    const id = setInterval(() => void refetch(), 10_000);
    return () => clearInterval(id);
  }, [realtime.connected, refetch]);

  const action = useMutation({
    mutationFn: async (kind: Exclude<PendingAction, null>) => {
      if (!conversation.data) return;
      if (kind === "hide") await chatApi.hide(conversationId);
      if (kind === "unmatch") await discoveryApi.unmatch(conversation.data.matchId);
      if (kind === "block") await safetyApi.block(conversation.data.peer.userId);
    },
    onSuccess: (_, kind) => {
      void qc.invalidateQueries({ queryKey: keys.conversations });
      qc.removeQueries({ queryKey: keys.messages(conversationId) });
      showToast(kind === "hide" ? "Conversation supprimée de votre liste." : kind === "unmatch" ? "Match annulé." : "Membre bloqué.", "success");
      setPending(null);
      leave();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const submit = () => {
    const body = draft.trim();
    if (!body || send.isPending) return;
    setDraft("");
    send.mutate(body, {
      onError: (error) => {
        setDraft(body);
        showToast(errorMessage(error), "error");
      }
    });
  };

  if (conversation.isError || messages.isError) {
    return (
      <SafeAreaView style={[styles.root, { backgroundColor: colors.background }]}>
        <ErrorState title="Conversation indisponible" message="Elle a peut-être été fermée." actionLabel="Retour" onAction={navigation.goBack} />
      </SafeAreaView>
    );
  }

  const myLastId = list.find((m) => m.senderUserId === user?.id)?.id;
  const renderItem = ({ item, index }: { item: Message; index: number }) => {
    const mine = item.senderUserId === user?.id;
    const older = list[index + 1];
    const showDay = !older || !isSameDay(older.createdAt, item.createdAt);
    const read = peerLastReadAt !== null && new Date(peerLastReadAt) >= new Date(item.createdAt);
    return (
      <View>
        {showDay ? (
          <Text variant="caption" tone="subtle" align="center" style={styles.day}>
            {dayLabel(item.createdAt)}
          </Text>
        ) : null}
        <View style={[styles.bubbleRow, mine ? styles.mineRow : null]}>
          <View
            style={[
              styles.bubble,
              mine ? { backgroundColor: colors.primary, borderBottomRightRadius: 6 } : { backgroundColor: colors.surfaceAlt, borderBottomLeftRadius: 6 }
            ]}
          >
            <Text style={{ color: mine ? colors.onPrimary : colors.text }}>{item.body}</Text>
            <Text variant="caption" style={[styles.time, { color: mine ? colors.onPrimary : colors.textSubtle }]}>
              {clockTime(item.createdAt)}
            </Text>
          </View>
        </View>
        {mine && item.id === myLastId ? (
          <Text variant="caption" tone="subtle" style={styles.receipt} testID="read-receipt">
            {read ? "Lu" : "Envoyé"}
          </Text>
        ) : null}
      </View>
    );
  };

  return (
    <SafeAreaView edges={["top", "bottom"]} style={[styles.root, { backgroundColor: colors.background }]} testID="chat-screen">
      <View style={[styles.header, { borderBottomColor: colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={navigation.goBack} />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={peer ? `Voir le profil de ${peer.firstName}` : "Profil"}
          style={styles.headerPeer}
          onPress={() => peer && navigation.navigate("ProfileDetail", { userId: peer.userId, profile: peer, actions: "none" })}
        >
          <Avatar uri={mediaUrl(peer?.photos[0]?.url)} name={peer?.firstName ?? "?"} size={40} />
          <Text variant="heading" numberOfLines={1}>
            {peer?.firstName ?? ""}
          </Text>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={() => setMenuOpen((v) => !v)} testID="chat-menu" />
      </View>
      {menuOpen && peer ? (
        <View style={[styles.menu, { backgroundColor: colors.surface, borderColor: colors.border }]}>
          <ListRow icon="trash-outline" title="Supprimer la conversation" subtitle="Seulement de votre côté" onPress={() => setPending("hide")} />
          <ListRow icon="heart-dislike-outline" title="Annuler le match" onPress={() => setPending("unmatch")} />
          <ListRow icon="ban-outline" title={`Bloquer ${peer.firstName}`} danger onPress={() => setPending("block")} testID="chat-block" />
          <ListRow
            icon="flag-outline"
            title={`Signaler ${peer.firstName}`}
            danger
            onPress={() => {
              setMenuOpen(false);
              navigation.navigate("Report", { userId: peer.userId, firstName: peer.firstName });
            }}
          />
        </View>
      ) : null}

      <KeyboardAvoidingView style={styles.root} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {messages.isLoading ? (
          <LoadingState />
        ) : (
          <FlatList
            inverted
            data={list}
            keyExtractor={(m) => m.id}
            renderItem={renderItem}
            contentContainerStyle={styles.thread}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && void messages.fetchNextPage()}
            ListHeaderComponent={
              send.isPending && send.variables ? (
                <View style={[styles.bubbleRow, styles.mineRow]}>
                  <View style={[styles.bubble, { backgroundColor: colors.primary, opacity: 0.6 }]}>
                    <Text style={{ color: colors.onPrimary }}>{send.variables}</Text>
                  </View>
                </View>
              ) : null
            }
            ListEmptyComponent={
              peer ? (
                <View style={styles.empty}>
                  <Text tone="muted" align="center">
                    Vous avez matché avec {peer.firstName}. Un petit mot sur ses centres d’intérêt est souvent un bon début !
                  </Text>
                </View>
              ) : null
            }
          />
        )}
        <View style={[styles.composer, { borderTopColor: colors.border, backgroundColor: colors.background }]}>
          <TextInput
            value={draft}
            onChangeText={setDraft}
            placeholder="Votre message…"
            placeholderTextColor={colors.textSubtle}
            multiline
            maxLength={2000}
            accessibilityLabel="Votre message"
            style={[styles.input, { backgroundColor: colors.surface, borderColor: colors.border, color: colors.text }]}
            testID="chat-input"
            onKeyPress={(e) => {
              const native = e.nativeEvent as { key: string; shiftKey?: boolean };
              if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                e.preventDefault();
                submit();
              }
            }}
          />
          <IconButton
            icon="send"
            label="Envoyer"
            size={46}
            color={colors.onPrimary}
            background={colors.primary}
            disabled={!draft.trim()}
            onPress={submit}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>

      <ConfirmDialog
        visible={pending !== null}
        title={pending === "hide" ? "Supprimer la conversation ?" : pending === "unmatch" ? "Annuler ce match ?" : `Bloquer ${peer?.firstName ?? ""} ?`}
        message={
          pending === "hide"
            ? "Elle disparaîtra de votre liste. Si un nouveau message arrive, elle réapparaîtra sans l'historique."
            : pending === "unmatch"
              ? "La conversation sera fermée pour vous deux. Cette action est définitive."
              : "Vous ne vous verrez plus, nulle part dans l'application. Vous pourrez le débloquer dans les réglages."
        }
        confirmLabel={pending === "hide" ? "Supprimer" : pending === "unmatch" ? "Annuler le match" : "Bloquer"}
        destructive
        loading={action.isPending}
        onConfirm={() => pending && action.mutate(pending)}
        onCancel={() => setPending(null)}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.xs,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  headerPeer: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm },
  menu: {
    position: "absolute",
    top: 64,
    right: spacing.md,
    zIndex: 10,
    borderWidth: 1,
    borderRadius: radii.md,
    padding: spacing.xs,
    width: 300,
    elevation: 8,
    shadowColor: "#000",
    shadowOpacity: 0.15,
    shadowRadius: 16
  },
  thread: { paddingHorizontal: spacing.md, paddingVertical: spacing.md, gap: 4, flexGrow: 1 },
  day: { marginVertical: spacing.sm },
  bubbleRow: { flexDirection: "row", marginVertical: 2 },
  mineRow: { justifyContent: "flex-end" },
  bubble: { maxWidth: "80%", paddingHorizontal: 14, paddingVertical: 9, borderRadius: 20, gap: 2 },
  time: { alignSelf: "flex-end", opacity: 0.75, fontSize: 11 },
  receipt: { alignSelf: "flex-end", marginRight: 4 },
  empty: { flex: 1, justifyContent: "center", padding: spacing.xl, transform: [{ scaleY: -1 }] },
  composer: { flexDirection: "row", alignItems: "flex-end", gap: spacing.xs, padding: spacing.sm, borderTopWidth: StyleSheet.hairlineWidth },
  input: {
    flex: 1,
    minHeight: 46,
    maxHeight: 140,
    borderRadius: 23,
    borderWidth: 1,
    paddingHorizontal: spacing.md,
    paddingTop: 12,
    paddingBottom: 12,
    fontSize: 16
  }
});
