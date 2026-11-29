import React, { useCallback, useEffect, useMemo, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import { queryClient, queryKeys } from "../../api/queryClient";
import type { Message } from "../../api/types";
import { formatClock, formatDayLabel, isSameDay } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useMatch, useMessages, useSendMessage, useUnmatch } from "../../state/matching";
import { useSession } from "../../state/session";
import { useTheme } from "../../theme";
import { Avatar, ErrorState, Icon, IconButton, LoadingState, Screen, Sheet, Button, Text, showToast } from "../../ui";
import { SafetySheet } from "../safety/SafetySheet";

type Row = { kind: "message"; message: Message; showDay: boolean } | { kind: "tip" };

export default function ChatScreen({ navigation, route }: AppScreenProps<"Chat">) {
  const { conversationId, matchId } = route.params;
  const session = useSession();
  const myId = session?.user.id ?? "";
  const match = useMatch(matchId);
  const name = match.data?.peer.firstName ?? route.params.name;
  const messages = useMessages(conversationId);
  const send = useSendMessage(conversationId);
  const unmatch = useUnmatch();
  const [draft, setDraft] = useState("");
  const [menu, setMenu] = useState(false);
  const [confirmUnmatch, setConfirmUnmatch] = useState(false);
  const { colors, radii, spacing, typography } = useTheme();
  const insets = useSafeAreaInsets();

  const pages = messages.data?.pages;
  const ordered = useMemo(() => {
    if (!pages) return [] as Message[];
    // Pages are newest-first; each page is chronological.
    return [...pages].reverse().flatMap((p) => p.messages);
  }, [pages]);
  const peerLastReadAt = pages?.[0]?.peerLastReadAt ?? match.data?.peerLastReadAt ?? null;
  const lastIncomingId = [...ordered].reverse().find((m) => m.senderId !== myId)?.id;

  const markRead = useCallback(() => {
    void chatApi
      .markRead(conversationId)
      .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.matches }))
      .catch(() => undefined);
  }, [conversationId]);

  useFocusEffect(
    useCallback(() => {
      markRead();
    }, [markRead])
  );
  // Mark read again when a new incoming message arrives while the thread is open.
  useEffect(() => {
    if (lastIncomingId) markRead();
  }, [lastIncomingId, markRead]);

  // Inverted list: newest at the bottom, rendered first.
  const rows: Row[] = useMemo(() => {
    const list: Row[] = ordered.map((m, i) => ({
      kind: "message" as const,
      message: m,
      showDay: i === 0 || !isSameDay(ordered[i - 1].createdAt, m.createdAt)
    }));
    if (!messages.hasNextPage) list.unshift({ kind: "tip" });
    return list.reverse();
  }, [ordered, messages.hasNextPage]);

  const lastMine = [...ordered].reverse().find((m) => m.senderId === myId);
  const seen = lastMine && peerLastReadAt && new Date(peerLastReadAt) >= new Date(lastMine.createdAt);

  async function submit() {
    const content = draft.trim();
    if (!content || send.isPending) return;
    setDraft("");
    try {
      await send.mutateAsync(content);
    } catch (e) {
      setDraft(content);
      showToast(errorMessage(e), "error");
    }
  }

  async function doUnmatch() {
    if (!match.data) return;
    try {
      await unmatch.mutateAsync(match.data);
      setConfirmUnmatch(false);
      showToast(`Vous ne matchez plus avec ${name}.`, "info");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  const peer = match.data?.peer;
  const header = (
    <View style={[styles.header, { borderBottomColor: colors.border, paddingHorizontal: spacing.sm }]}>
      <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Voir le profil de ${name}`}
        style={styles.headerPeer}
        onPress={() => peer && navigation.navigate("ProfileView", { userId: peer.userId, source: "chat" })}
      >
        <Avatar url={peer?.photo?.url} name={name} size={38} />
        <Text variant="subheading" numberOfLines={1}>
          {name}
        </Text>
      </Pressable>
      <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={() => setMenu(true)} testID="chat-menu" />
    </View>
  );

  if (messages.isError || match.isError) {
    return (
      <Screen padded={false}>
        {header}
        <ErrorState
          message={errorMessage(messages.error ?? match.error)}
          onRetry={() => {
            void messages.refetch();
            void match.refetch();
          }}
        />
      </Screen>
    );
  }

  return (
    <Screen padded={false} edges={["top", "left", "right"]} testID="chat-screen">
      {header}
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {messages.isPending ? (
          <LoadingState />
        ) : (
          <FlatList
            inverted
            data={rows}
            keyExtractor={(row) => (row.kind === "tip" ? "tip" : row.message.id)}
            contentContainerStyle={{ padding: spacing.md, gap: 4 }}
            onEndReached={() => {
              if (messages.hasNextPage && !messages.isFetchingNextPage) void messages.fetchNextPage();
            }}
            onEndReachedThreshold={0.3}
            renderItem={({ item }) => {
              if (item.kind === "tip") {
                return (
                  <View style={[styles.tip, { backgroundColor: colors.goldSoft, borderRadius: radii.md }]}>
                    <Icon name="shield-checkmark-outline" size={18} color={colors.gold} />
                    <Text variant="caption" style={styles.flex}>
                      Vous avez matché avec {name}. Restez prudent·e : ne partagez pas d’informations sensibles trop vite et
                      privilégiez un lieu public pour un premier rendez-vous.
                    </Text>
                  </View>
                );
              }
              const m = item.message;
              const mine = m.senderId === myId;
              return (
                <View>
                  {item.showDay ? (
                    <Text variant="caption" tone="subtle" align="center" style={{ marginVertical: spacing.sm }}>
                      {formatDayLabel(m.createdAt)}
                    </Text>
                  ) : null}
                  <View
                    style={[
                      styles.bubble,
                      {
                        alignSelf: mine ? "flex-end" : "flex-start",
                        backgroundColor: mine ? colors.accent : colors.surface,
                        borderColor: mine ? colors.accent : colors.border,
                        borderRadius: radii.lg,
                        borderBottomRightRadius: mine ? 6 : radii.lg,
                        borderBottomLeftRadius: mine ? radii.lg : 6
                      }
                    ]}
                    accessibilityLabel={`${mine ? "Vous" : name}, ${formatClock(new Date(m.createdAt))} : ${m.content}`}
                  >
                    <Text style={{ color: mine ? colors.textOnAccent : colors.text }} selectable>
                      {m.content}
                    </Text>
                    <Text variant="caption" style={{ color: mine ? "rgba(255,255,255,0.75)" : colors.textSubtle, alignSelf: "flex-end" }}>
                      {formatClock(new Date(m.createdAt))}
                    </Text>
                  </View>
                  {lastMine?.id === m.id ? (
                    <Text variant="caption" tone="subtle" style={styles.receipt} testID="chat-receipt">
                      {seen ? "Vu" : "Envoyé"}
                    </Text>
                  ) : null}
                </View>
              );
            }}
          />
        )}
        <View style={[styles.composer, { borderTopColor: colors.border, paddingBottom: Math.max(insets.bottom, spacing.sm), backgroundColor: colors.background }]}>
          <TextInput
            value={draft}
            onChangeText={setDraft}
            placeholder={`Écrire à ${name}…`}
            placeholderTextColor={colors.textSubtle}
            multiline
            maxLength={2000}
            accessibilityLabel="Message"
            testID="chat-input"
            style={[
              typography.body,
              styles.input,
              { color: colors.text, backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg }
            ]}
          />
          <IconButton
            icon="arrow-up"
            label="Envoyer"
            variant="accent"
            size={44}
            onPress={() => void submit()}
            disabled={!draft.trim() || send.isPending}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>

      {peer ? (
        <SafetySheet
          userId={peer.userId}
          name={name}
          visible={menu}
          onClose={() => setMenu(false)}
          onDone={() => navigation.goBack()}
          extraActions={[
            { label: "Voir le profil", onPress: () => navigation.navigate("ProfileView", { userId: peer.userId, source: "chat" }) },
            { label: "Ne plus matcher", destructive: true, onPress: () => setConfirmUnmatch(true), testID: "chat-unmatch" }
          ]}
        />
      ) : null}
      <Sheet visible={confirmUnmatch} onClose={() => setConfirmUnmatch(false)} title={`Ne plus matcher avec ${name} ?`}>
        <View style={{ gap: 12 }}>
          <Text tone="muted">La conversation sera supprimée pour vous deux. Cette action est définitive.</Text>
          <Button label="Ne plus matcher" variant="danger" onPress={() => void doUnmatch()} loading={unmatch.isPending} testID="chat-unmatch-confirm" />
          <Button label="Annuler" variant="ghost" onPress={() => setConfirmUnmatch(false)} />
        </View>
      </Sheet>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center", gap: 6, paddingVertical: 6, borderBottomWidth: StyleSheet.hairlineWidth },
  headerPeer: { flex: 1, flexDirection: "row", alignItems: "center", gap: 10 },
  bubble: { maxWidth: "80%", paddingHorizontal: 14, paddingVertical: 8, borderWidth: StyleSheet.hairlineWidth, gap: 2, marginVertical: 2 },
  receipt: { alignSelf: "flex-end", marginRight: 4, marginTop: 2 },
  tip: { flexDirection: "row", gap: 10, padding: 12, marginBottom: 12, alignItems: "flex-start" },
  composer: { flexDirection: "row", alignItems: "flex-end", gap: 10, paddingHorizontal: 12, paddingTop: 10, borderTopWidth: StyleSheet.hairlineWidth },
  input: { flex: 1, minHeight: 44, maxHeight: 140, borderWidth: 1, paddingHorizontal: 14, paddingTop: 10, paddingBottom: 10 }
});
