import React, { useEffect, useMemo, useRef, useState } from "react";
import { FlatList, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { matchesApi } from "../../api/social";
import { errorMessage, isApiError } from "../../api/errors";
import type { Message } from "../../api/types";
import { insertMessage, keys, useMatch, useMessages, type MessagesCache } from "../../hooks/queries";
import { formatClock, formatDayLabel } from "../../lib/format";
import type { MainScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useSession } from "../../session/SessionProvider";
import { radii, spacing, typography, useTheme } from "../../theme";
import { Avatar, EmptyState, IconButton, Loading, Screen, Text, confirm, showToast } from "../../ui";

type Row = { kind: "message"; message: Message; showRead: boolean } | { kind: "day"; id: string; label: string };

const MAX_LENGTH = 2000;

export default function ChatScreen({ navigation, route }: MainScreenProps<"Chat">) {
  const { matchId } = route.params;
  const { colors } = useTheme();
  const { user } = useSession();
  const { connected } = useRealtime();
  const client = useQueryClient();
  const match = useMatch(matchId);
  const messages = useMessages(matchId, connected ? false : 8_000);
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const inputRef = useRef<TextInput>(null);

  const list = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const newestPeerMessage = list.find((m) => m.senderId !== user?.id)?.id;

  // Mark as read when opening the conversation and whenever a new message arrives.
  useEffect(() => {
    if (!messages.isSuccess) return;
    matchesApi
      .markRead(matchId)
      .then(() => {
        void client.invalidateQueries({ queryKey: keys.badges });
        void client.invalidateQueries({ queryKey: keys.matches });
        void client.invalidateQueries({ queryKey: keys.notifications });
      })
      .catch(() => undefined);
  }, [client, matchId, messages.isSuccess, newestPeerMessage]);

  // Rows for an inverted list: newest first, with a day label after each day's oldest message.
  const rows = useMemo<Row[]>(() => {
    const out: Row[] = [];
    const lastOwnRead = list.find((m) => m.senderId === user?.id);
    list.forEach((m, i) => {
      out.push({ kind: "message", message: m, showRead: lastOwnRead?.id === m.id });
      const older = list[i + 1];
      const day = formatDayLabel(m.createdAt);
      if (!older || formatDayLabel(older.createdAt) !== day) {
        out.push({ kind: "day", id: `day-${m.id}`, label: day });
      }
    });
    return out;
  }, [list, user?.id]);

  const send = async () => {
    const body = draft.trim();
    if (!body || sending) return;
    setSending(true);
    try {
      const message = await matchesApi.send(matchId, body);
      client.setQueryData<MessagesCache>(keys.messages(matchId), (c) => insertMessage(c, message));
      void client.invalidateQueries({ queryKey: keys.matches });
      setDraft("");
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setSending(false);
      inputRef.current?.focus();
    }
  };

  const clear = async () => {
    const ok = await confirm({
      title: "Effacer l'historique ?",
      message: "Les messages disparaîtront de votre côté uniquement.",
      confirmLabel: "Effacer",
      destructive: true
    });
    if (!ok) return;
    try {
      await matchesApi.clear(matchId);
      void client.invalidateQueries({ queryKey: keys.messages(matchId) });
      void client.invalidateQueries({ queryKey: keys.matches });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const unavailable = isApiError(match.error, "match_not_found") || isApiError(messages.error, "match_not_found");
  const peer = match.data?.profile;
  const photo = peer?.photos[0];

  const header = (
    <View style={[styles.header, { borderBottomColor: colors.border }]}>
      <IconButton icon="chevron-back" label="Retour" onPress={navigation.goBack} />
      {peer ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Voir le profil de ${peer.firstName}`}
          style={styles.peer}
          onPress={() => navigation.navigate("ProfileDetail", { userId: peer.userId, matchId })}
        >
          <Avatar uri={photo?.url} cacheKey={photo?.id} name={peer.firstName} size={38} />
          <Text variant="heading" numberOfLines={1}>
            {peer.firstName}
          </Text>
        </Pressable>
      ) : (
        <View style={styles.peer} />
      )}
      {!unavailable ? <IconButton icon="trash-outline" label="Effacer l'historique" onPress={clear} /> : null}
    </View>
  );

  if (unavailable) {
    return (
      <Screen header={header}>
        <EmptyState
          icon="chatbubbles-outline"
          title="Conversation indisponible"
          body="Ce match a pris fin."
          actionLabel="Retour"
          onAction={navigation.goBack}
        />
      </Screen>
    );
  }

  return (
    <Screen header={header} padded={false} edges={["top", "left", "right", "bottom"]} testID="chat-screen">
      {messages.isPending ? (
        <Loading />
      ) : (
        <FlatList
          inverted
          data={rows}
          keyExtractor={(r) => (r.kind === "day" ? r.id : r.message.id)}
          contentContainerStyle={styles.list}
          onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && messages.fetchNextPage()}
          onEndReachedThreshold={0.3}
          ListEmptyComponent={
            <View style={styles.empty}>
              <Text tone="muted" center>
                C&apos;est un match ! Brisez la glace avec {peer?.firstName ?? "votre match"}.
              </Text>
            </View>
          }
          renderItem={({ item }) => {
            if (item.kind === "day") {
              return (
                <Text variant="caption" tone="subtle" center style={styles.day}>
                  {item.label}
                </Text>
              );
            }
            const mine = item.message.senderId === user?.id;
            return (
              <View style={[styles.bubbleRow, mine ? styles.mineRow : null]}>
                <View
                  style={[
                    styles.bubble,
                    mine
                      ? { backgroundColor: colors.primary, borderBottomRightRadius: 6 }
                      : { backgroundColor: colors.surfaceMuted, borderBottomLeftRadius: 6 }
                  ]}
                >
                  <Text style={{ color: mine ? colors.onPrimary : colors.text }} selectable>
                    {item.message.body}
                  </Text>
                </View>
                <Text variant="caption" tone="subtle" style={styles.meta}>
                  {formatClock(item.message.createdAt)}
                  {mine && item.showRead ? (item.message.read ? " · Lu" : " · Envoyé") : ""}
                </Text>
              </View>
            );
          }}
        />
      )}
      <View style={[styles.composer, { borderTopColor: colors.border, backgroundColor: colors.background }]}>
        <TextInput
          ref={inputRef}
          testID="chat-input"
          accessibilityLabel="Votre message"
          value={draft}
          onChangeText={setDraft}
          placeholder="Votre message…"
          placeholderTextColor={colors.textSubtle}
          multiline
          maxLength={MAX_LENGTH}
          style={[typography.body, styles.input, { color: colors.text, backgroundColor: colors.surfaceMuted }]}
          onKeyPress={(e) => {
            if (Platform.OS !== "web") return;
            // On the web, Enter sends and Shift+Enter adds a new line.
            const native = e.nativeEvent as unknown as { key: string; shiftKey?: boolean };
            if (native.key === "Enter" && !native.shiftKey) {
              (e as unknown as { preventDefault?: () => void }).preventDefault?.();
              void send();
            }
          }}
        />
        <IconButton
          icon="arrow-up"
          label="Envoyer"
          testID="chat-send"
          size={44}
          color={colors.onPrimary}
          background={colors.primary}
          disabled={!draft.trim() || sending}
          onPress={send}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: spacing.xs,
    height: 60,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  peer: { flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm },
  list: { paddingHorizontal: spacing.md, paddingVertical: spacing.md, flexGrow: 1 },
  empty: { flex: 1, justifyContent: "center", padding: spacing.xl, transform: [{ scaleY: -1 }] },
  day: { marginVertical: spacing.sm },
  bubbleRow: { alignItems: "flex-start", marginVertical: 3, maxWidth: "82%" },
  mineRow: { alignSelf: "flex-end", alignItems: "flex-end" },
  bubble: { paddingHorizontal: spacing.md, paddingVertical: spacing.xs + 2, borderRadius: radii.lg },
  meta: { marginTop: 2, marginHorizontal: 4 },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.xs,
    padding: spacing.sm,
    borderTopWidth: StyleSheet.hairlineWidth
  },
  input: {
    flex: 1,
    maxHeight: 140,
    minHeight: 44,
    borderRadius: radii.lg,
    paddingHorizontal: spacing.md,
    paddingTop: 10,
    paddingBottom: 10
  }
});
