import React, { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { FlatList, Pressable, StyleSheet, TextInput, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useQueryClient } from "@tanstack/react-query";
import { chatApi } from "../../api/chat";
import { ApiError, errorMessage } from "../../api/client";
import { matchingApi } from "../../api/matching";
import { safetyApi } from "../../api/safety";
import type { Message } from "../../api/types";
import { ActionSheet } from "../../components/ActionSheet";
import { ReportSheet } from "../../components/ReportSheet";
import type { AppStackParamList } from "../../navigation/types";
import { upsertMessage, useRealtime } from "../../realtime/RealtimeProvider";
import { useAuth } from "../../state/auth";
import { queryKeys } from "../../state/queryClient";
import { useMessages } from "../../state/queries";
import { Avatar, EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, colors, radii, showToast, spacing } from "../../ui";
import { formatMessageTime } from "../../utils/format";
import { clientId as newClientId } from "../../utils/id";

type Props = NativeStackScreenProps<AppStackParamList, "Chat">;

type Pending = { clientId: string; body: string; createdAt: string; failed: boolean };

const MAX_LENGTH = 2000;

export default function ChatScreen({ navigation, route }: Props) {
  const { conversationId, matchId, userId, firstName, photoUrl } = route.params;
  const { user } = useAuth();
  const { connected } = useRealtime();
  const client = useQueryClient();
  const insets = useSafeAreaInsets();
  const query = useMessages(conversationId, !connected);
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<Pending[]>([]);
  const [menuOpen, setMenuOpen] = useState(false);
  const [confirm, setConfirm] = useState<"unmatch" | "block" | null>(null);
  const [reporting, setReporting] = useState(false);
  const inputRef = useRef<TextInput>(null);

  const messages = useMemo(() => query.data?.pages.flatMap((p) => p.messages) ?? [], [query.data]);
  const otherLastReadAt = query.data?.pages[0]?.otherLastReadAt ?? null;
  const newestFromOther = messages.find((m) => m.senderId !== user?.id)?.id;

  useLayoutEffect(() => {
    navigation.setOptions({
      headerTitle: () => (
        <Pressable
          style={styles.headerTitle}
          onPress={() => navigation.navigate("ProfileDetail", { userId, matchId, conversationId })}
          accessibilityRole="button"
          accessibilityLabel={`Voir le profil de ${firstName}`}
        >
          <Avatar name={firstName} photoUrl={photoUrl} size={34} />
          <Text variant="bodyStrong">{firstName}</Text>
        </Pressable>
      ),
      headerRight: () => (
        <IconButton
          icon="ellipsis-horizontal"
          label="Options de la conversation"
          onPress={() => setMenuOpen(true)}
          background="transparent"
          testID="chat-menu"
        />
      )
    });
  }, [navigation, firstName, photoUrl, userId, matchId, conversationId]);

  // Mark as read when the thread opens and whenever the other person writes.
  useEffect(() => {
    if (!query.isSuccess) return;
    chatApi
      .markRead(conversationId)
      .then(() => {
        void client.invalidateQueries({ queryKey: queryKeys.matches });
        void client.invalidateQueries({ queryKey: queryKeys.unread });
      })
      .catch(() => undefined);
  }, [client, conversationId, newestFromOther, query.isSuccess]);

  const deliver = useCallback(
    async (item: Pending) => {
      try {
        const message = await chatApi.send(conversationId, item.body, item.clientId);
        upsertMessage(client, message);
        setPending((current) => current.filter((p) => p.clientId !== item.clientId));
        void client.invalidateQueries({ queryKey: queryKeys.matches });
      } catch (e) {
        setPending((current) => current.map((p) => (p.clientId === item.clientId ? { ...p, failed: true } : p)));
        showToast(errorMessage(e), "error");
      }
    },
    [client, conversationId]
  );

  const send = () => {
    const body = draft.trim();
    if (!body) return;
    const item: Pending = { clientId: newClientId(), body, createdAt: new Date().toISOString(), failed: false };
    setPending((current) => [item, ...current]);
    setDraft("");
    void deliver(item);
  };

  const retry = (item: Pending) => {
    setPending((current) => current.map((p) => (p.clientId === item.clientId ? { ...p, failed: false } : p)));
    void deliver(item);
  };

  const leave = (message: string) => {
    void client.invalidateQueries({ queryKey: queryKeys.matches });
    client.removeQueries({ queryKey: queryKeys.messages(conversationId) });
    showToast(message, "success");
    navigation.goBack();
  };

  const runConfirmed = async () => {
    try {
      if (confirm === "unmatch") {
        await matchingApi.unmatch(matchId);
        leave(`Match avec ${firstName} annulé.`);
      } else if (confirm === "block") {
        await safetyApi.block(userId);
        void client.invalidateQueries({ queryKey: queryKeys.blocks });
        leave(`${firstName} est bloqué·e.`);
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const hide = async () => {
    try {
      await chatApi.hide(conversationId);
      leave("Conversation masquée. Elle réapparaîtra si vous recevez un nouveau message.");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  if (query.isLoading) {
    return (
      <Screen edges={[]}>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    const gone = query.error instanceof ApiError && query.error.status === 404;
    return (
      <Screen edges={[]}>
        {gone ? (
          <EmptyState
            icon="chatbubble-ellipses-outline"
            title="Conversation indisponible"
            message="Ce match n'existe plus."
            actionLabel="Retour"
            onAction={() => navigation.goBack()}
          />
        ) : (
          <ErrorState onRetry={() => void query.refetch()} />
        )}
      </Screen>
    );
  }

  const confirmedIds = new Set(messages.map((m) => m.clientId).filter(Boolean));
  const visiblePending = pending.filter((p) => !confirmedIds.has(p.clientId));
  type Row = { kind: "message"; message: Message } | { kind: "pending"; pending: Pending };
  const rows: Row[] = [
    ...visiblePending.map((p) => ({ kind: "pending" as const, pending: p })),
    ...messages.map((m) => ({ kind: "message" as const, message: m }))
  ];
  const lastMine = messages.find((m) => m.senderId === user?.id);

  return (
    <Screen edges={[]} padded={false} testID="chat-screen">
      <FlatList
        inverted
        data={rows}
        keyExtractor={(row) => (row.kind === "message" ? row.message.id : row.pending.clientId)}
        contentContainerStyle={styles.list}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
        }}
        onEndReachedThreshold={0.3}
        ListEmptyComponent={
          <View style={styles.emptyThread}>
            <Avatar name={firstName} photoUrl={photoUrl} size={88} ring />
            <Text variant="heading" align="center">
              Vous avez matché avec {firstName}
            </Text>
            <Text tone="muted" align="center">
              Un simple bonjour suffit souvent. Parlez d’un centre d’intérêt commun !
            </Text>
          </View>
        }
        renderItem={({ item }) => {
          if (item.kind === "pending") {
            return (
              <Pressable onPress={item.pending.failed ? () => retry(item.pending) : undefined} style={[styles.bubbleRow, styles.mineRow]}>
                <View style={[styles.bubble, styles.mine, styles.pendingBubble]}>
                  <Text tone="onPrimary">{item.pending.body}</Text>
                </View>
                <Text variant="caption" tone={item.pending.failed ? "danger" : "subtle"}>
                  {item.pending.failed ? "Échec de l'envoi · toucher pour réessayer" : "Envoi…"}
                </Text>
              </Pressable>
            );
          }
          const message = item.message;
          const mine = message.senderId === user?.id;
          const isLastMine = lastMine?.id === message.id;
          const read = isLastMine && otherLastReadAt !== null && new Date(otherLastReadAt) >= new Date(message.createdAt);
          return (
            <View style={[styles.bubbleRow, mine ? styles.mineRow : styles.theirsRow]} testID="chat-message">
              <View style={[styles.bubble, mine ? styles.mine : styles.theirs]}>
                <Text tone={mine ? "onPrimary" : "default"} selectable>
                  {message.body}
                </Text>
              </View>
              <Text variant="caption" tone="subtle" testID={isLastMine ? "chat-receipt" : undefined}>
                {formatMessageTime(message.createdAt)}
                {isLastMine ? (read ? " · Lu" : " · Envoyé") : ""}
              </Text>
            </View>
          );
        }}
      />
      <View style={[styles.composer, { paddingBottom: Math.max(insets.bottom, spacing.sm) }]}>
        <TextInput
          ref={inputRef}
          value={draft}
          onChangeText={setDraft}
          placeholder={`Écrire à ${firstName}…`}
          placeholderTextColor={colors.textSubtle}
          selectionColor={colors.primary}
          multiline
          maxLength={MAX_LENGTH}
          style={styles.input}
          accessibilityLabel="Message"
          testID="chat-input"
        />
        <IconButton
          icon="arrow-up"
          label="Envoyer"
          onPress={send}
          disabled={draft.trim().length === 0}
          color={colors.onPrimary}
          background={colors.primary}
          testID="chat-send"
        />
      </View>

      <ActionSheet
        visible={menuOpen}
        title={firstName}
        onClose={() => setMenuOpen(false)}
        actions={[
          { label: "Voir le profil", onPress: () => navigation.navigate("ProfileDetail", { userId, matchId, conversationId }) },
          { label: "Masquer la conversation", onPress: () => void hide() },
          { label: "Annuler le match", destructive: true, onPress: () => setConfirm("unmatch"), testID: "chat-unmatch" },
          { label: "Bloquer", destructive: true, onPress: () => setConfirm("block"), testID: "chat-block" },
          { label: "Signaler", destructive: true, onPress: () => setReporting(true), testID: "chat-report" }
        ]}
      />
      <ActionSheet
        visible={confirm !== null}
        title={confirm === "block" ? `Bloquer ${firstName} ?` : `Annuler le match avec ${firstName} ?`}
        message={
          confirm === "block"
            ? "Vous ne vous verrez plus, la conversation sera supprimée. Vous pourrez débloquer depuis les réglages."
            : "La conversation sera supprimée pour vous deux et vous ne vous reverrez plus."
        }
        onClose={() => setConfirm(null)}
        actions={[
          {
            label: confirm === "block" ? "Bloquer" : "Annuler le match",
            destructive: true,
            onPress: () => void runConfirmed(),
            testID: "confirm-action"
          }
        ]}
      />
      <ReportSheet
        visible={reporting}
        userId={userId}
        firstName={firstName}
        onClose={() => setReporting(false)}
        onDone={() => {
          setReporting(false);
          leave("Signalement envoyé.");
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  headerTitle: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  list: { padding: spacing.md, gap: spacing.xs, flexGrow: 1 },
  emptyThread: { flex: 1, alignItems: "center", justifyContent: "center", gap: spacing.md, padding: spacing.xl, transform: [{ scaleY: -1 }] },
  bubbleRow: { gap: 2, marginVertical: 3, maxWidth: "82%" },
  mineRow: { alignSelf: "flex-end", alignItems: "flex-end" },
  theirsRow: { alignSelf: "flex-start", alignItems: "flex-start" },
  bubble: { borderRadius: radii.lg, paddingHorizontal: spacing.md, paddingVertical: spacing.sm },
  mine: { backgroundColor: colors.primary, borderBottomRightRadius: 6 },
  theirs: { backgroundColor: colors.surfaceMuted, borderBottomLeftRadius: 6 },
  pendingBubble: { opacity: 0.7 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.sm,
    paddingHorizontal: spacing.md,
    paddingTop: spacing.sm,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: colors.border,
    backgroundColor: colors.backgroundElevated
  },
  input: {
    flex: 1,
    minHeight: 44,
    maxHeight: 140,
    borderRadius: radii.lg,
    backgroundColor: colors.surface,
    color: colors.text,
    paddingHorizontal: spacing.md,
    paddingTop: 11,
    paddingBottom: 11,
    fontSize: 16
  }
});
