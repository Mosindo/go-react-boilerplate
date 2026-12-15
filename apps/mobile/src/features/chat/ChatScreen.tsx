import React, { useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useInfiniteQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { ApiError, errorMessage } from "../../api/client";
import { chatApi, matchingApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { Message, MessagesPage } from "../../api/types";
import { Avatar, Button, Dialog, EmptyState, ErrorState, LoadingState, Screen, Text, useToast } from "../../components";
import { isReadBy, messageTime } from "../../domain/format";
import type { MainScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { useSafetyActions } from "../discovery/SafetyActions";

type Cache = InfiniteData<MessagesPage, string | undefined>;
type PendingMessage = Message & { pending?: boolean; failed?: boolean };

export function ChatScreen({ route, navigation }: MainScreenProps<"Chat">) {
  const { matchId, userId, firstName, photoUrl } = route.params;
  const { colors, radii, spacing, typography } = useTheme();
  const { user } = useSession();
  const realtime = useRealtime();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<PendingMessage[]>([]);
  const [menuOpen, setMenuOpen] = useState(false);
  const [confirm, setConfirm] = useState<"unmatch" | "hide" | null>(null);
  const [busy, setBusy] = useState(false);
  const pendingCounter = useRef(0);
  const leaving = useRef(false);
  // Several paths can close the screen (own action + realtime echo): leave once.
  const leave = () => {
    if (leaving.current) return;
    leaving.current = true;
    navigation.goBack();
  };
  const safety = useSafetyActions({ userId, firstName }, leave);

  const query = useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => chatApi.messages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => (last.hasMore ? last.messages[last.messages.length - 1]?.id : undefined)
  });

  const otherLastReadAt = query.data?.pages[0]?.otherLastReadAt ?? null;
  const messages = useMemo(() => {
    const loaded = query.data?.pages.flatMap((p) => p.messages) ?? [];
    return [...pending, ...loaded];
  }, [query.data, pending]);
  const newestIncoming = messages.find((m) => m.senderId !== user?.id)?.id;

  // Mark as read on open and whenever a new incoming message shows up.
  useEffect(() => {
    if (!query.isSuccess) return;
    chatApi
      .markRead(matchId)
      .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.matches }))
      .catch(() => undefined);
  }, [matchId, newestIncoming, query.isSuccess, queryClient]);

  // Leave the screen if the conversation disappears (unmatch / block).
  useEffect(
    () =>
      realtime.subscribe((event) => {
        if (event.type === "match.removed" && event.data.matchId === matchId && !leaving.current) {
          toast("Cette conversation n'est plus disponible.");
          leave();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [matchId, realtime, toast]
  );

  const send = async (body: string, retryOf?: PendingMessage) => {
    const text = body.trim();
    if (!text) return;
    pendingCounter.current += 1;
    const temp: PendingMessage = retryOf
      ? { ...retryOf, failed: false }
      : {
          id: `pending-${pendingCounter.current}`,
          matchId,
          senderId: user?.id ?? "",
          body: text,
          createdAt: new Date().toISOString(),
          pending: true
        };
    setPending((list) => [temp, ...list.filter((m) => m.id !== temp.id)]);
    if (!retryOf) setDraft("");
    try {
      const saved = await chatApi.send(matchId, text);
      queryClient.setQueryData<Cache>(queryKeys.messages(matchId), (cache) => {
        if (!cache) return cache;
        if (cache.pages.some((p) => p.messages.some((m) => m.id === saved.id))) return cache;
        const [first, ...rest] = cache.pages;
        return { ...cache, pages: [{ ...first, messages: [saved, ...first.messages] }, ...rest] };
      });
      setPending((list) => list.filter((m) => m.id !== temp.id));
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    } catch (e) {
      if (e instanceof ApiError && e.code === "conversation_not_found") {
        toast("Cette conversation n'est plus disponible.");
        leave();
        return;
      }
      toast(errorMessage(e), "danger");
      setPending((list) => list.map((m) => (m.id === temp.id ? { ...m, failed: true } : m)));
    }
  };

  const runConfirm = async () => {
    setBusy(true);
    leaving.current = confirm === "unmatch";
    try {
      if (confirm === "unmatch") {
        await matchingApi.unmatch(matchId);
        toast(`Vous n'êtes plus en match avec ${firstName}`);
      } else if (confirm === "hide") {
        await chatApi.hide(matchId);
        toast("Conversation supprimée de votre côté");
      }
      queryClient.removeQueries({ queryKey: queryKeys.messages(matchId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      setConfirm(null);
      leaving.current = false;
      leave();
    } catch (e) {
      leaving.current = false;
      toast(errorMessage(e), "danger");
    } finally {
      setBusy(false);
    }
  };

  let list: React.ReactNode;
  if (query.isLoading) {
    list = <LoadingState />;
  } else if (query.isError) {
    list = <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  } else if (messages.length === 0) {
    list = (
      <EmptyState
        icon="chatbubbles-outline"
        title={`Dites bonjour à ${firstName}`}
        message="Une question sur ses passions est souvent un bon début."
      />
    );
  } else {
    list = (
      <FlatList
        inverted
        data={messages}
        keyExtractor={(m) => m.id}
        contentContainerStyle={{ paddingHorizontal: spacing.md, paddingVertical: spacing.sm }}
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        onEndReachedThreshold={0.3}
        ListFooterComponent={query.isFetchingNextPage ? <ActivityIndicator style={{ margin: spacing.md }} /> : null}
        renderItem={({ item, index }) => {
          const mine = item.senderId === user?.id;
          const isLastMine = mine && messages.findIndex((m) => m.senderId === user?.id) === index;
          const p = item as PendingMessage;
          return (
            <View style={[styles.bubbleRow, { justifyContent: mine ? "flex-end" : "flex-start" }]}>
              <Pressable
                disabled={!p.failed}
                onPress={() => void send(item.body, p)}
                accessibilityLabel={p.failed ? "Échec de l'envoi, toucher pour réessayer" : undefined}
                style={[
                  styles.bubble,
                  {
                    backgroundColor: mine ? colors.primary : colors.surface,
                    borderColor: mine ? colors.primary : colors.border,
                    borderRadius: radii.lg,
                    opacity: p.pending && !p.failed ? 0.7 : 1
                  },
                  mine ? { borderBottomRightRadius: 6 } : { borderBottomLeftRadius: 6 }
                ]}
                testID="chat-message"
              >
                <Text style={{ color: mine ? colors.onPrimary : colors.text }}>{item.body}</Text>
                <Text
                  variant="caption"
                  style={{
                    color: mine ? colors.onPrimary : colors.textSubtle,
                    opacity: 0.8,
                    marginTop: 2,
                    alignSelf: "flex-end"
                  }}
                >
                  {p.failed ? "Échec · réessayer" : p.pending ? "Envoi…" : messageTime(item.createdAt)}
                  {isLastMine && !p.pending && isReadBy(item.createdAt, otherLastReadAt) ? " · Lu" : ""}
                </Text>
              </Pressable>
            </View>
          );
        }}
      />
    );
  }

  return (
    <Screen padded={false} edges={["top", "left", "right", "bottom"]} testID="chat-screen">
      <View style={[styles.header, { borderBottomColor: colors.border, paddingHorizontal: spacing.md }]}>
        <Pressable
          onPress={navigation.goBack}
          accessibilityRole="button"
          accessibilityLabel="Retour"
          hitSlop={12}
          style={styles.iconBtn}
        >
          <Ionicons name="chevron-back" size={24} color={colors.text} />
        </Pressable>
        <Pressable
          style={styles.headerUser}
          onPress={() => navigation.navigate("ProfileDetail", { userId })}
          accessibilityRole="button"
          accessibilityLabel={`Voir le profil de ${firstName}`}
        >
          <Avatar name={firstName} photoUrl={photoUrl} size={38} />
          <View style={{ marginLeft: spacing.sm }}>
            <Text variant="bodyStrong">{firstName}</Text>
            <Text variant="caption" color="textSubtle">
              {realtime.connected ? "Messages en temps réel" : "Connexion…"}
            </Text>
          </View>
        </Pressable>
        <Pressable
          onPress={() => setMenuOpen(true)}
          accessibilityRole="button"
          accessibilityLabel="Options de la conversation"
          hitSlop={12}
          style={styles.iconBtn}
          testID="chat-menu"
        >
          <Ionicons name="ellipsis-horizontal" size={22} color={colors.text} />
        </Pressable>
      </View>
      <View style={styles.flex}>{list}</View>
      <View style={[styles.composer, { borderTopColor: colors.border, padding: spacing.sm, backgroundColor: colors.background }]}>
        <TextInput
          value={draft}
          onChangeText={setDraft}
          placeholder="Votre message…"
          placeholderTextColor={colors.textSubtle}
          multiline
          maxLength={2000}
          accessibilityLabel="Votre message"
          testID="chat-input"
          style={[
            typography.body,
            styles.input,
            {
              color: colors.text,
              backgroundColor: colors.surface,
              borderColor: colors.border,
              borderRadius: radii.lg,
              paddingHorizontal: spacing.md
            }
          ]}
          onKeyPress={(e) => {
            // Enter sends on web; Shift+Enter inserts a line break.
            const native = e.nativeEvent as { key: string; shiftKey?: boolean };
            if (native.key === "Enter" && !native.shiftKey && typeof document !== "undefined") {
              e.preventDefault();
              void send(draft);
            }
          }}
        />
        <Pressable
          onPress={() => void send(draft)}
          disabled={!draft.trim()}
          accessibilityRole="button"
          accessibilityLabel="Envoyer"
          testID="chat-send"
          style={[styles.send, { backgroundColor: draft.trim() ? colors.primary : colors.surfaceMuted, marginLeft: spacing.xs }]}
        >
          <Ionicons name="arrow-up" size={22} color={draft.trim() ? colors.onPrimary : colors.textSubtle} />
        </Pressable>
      </View>

      <Dialog
        visible={menuOpen}
        title={firstName}
        confirmLabel="Fermer"
        onConfirm={() => setMenuOpen(false)}
        onCancel={() => setMenuOpen(false)}
        cancelLabel="Annuler"
      >
        <Button
          label="Supprimer la conversation (pour moi)"
          variant="secondary"
          onPress={() => {
            setMenuOpen(false);
            setConfirm("hide");
          }}
          style={{ marginBottom: spacing.xs }}
        />
        <Button
          label="Annuler le match"
          variant="secondary"
          onPress={() => {
            setMenuOpen(false);
            setConfirm("unmatch");
          }}
          style={{ marginBottom: spacing.xs }}
          testID="chat-unmatch"
        />
        <Button
          label="Bloquer"
          variant="danger"
          onPress={() => {
            setMenuOpen(false);
            safety.openBlock();
          }}
          style={{ marginBottom: spacing.xs }}
          testID="chat-block"
        />
        <Button
          label="Signaler"
          variant="danger"
          onPress={() => {
            setMenuOpen(false);
            safety.openReport();
          }}
          testID="chat-report"
        />
      </Dialog>
      <Dialog
        visible={confirm !== null}
        title={confirm === "unmatch" ? `Annuler le match avec ${firstName} ?` : "Supprimer la conversation ?"}
        message={
          confirm === "unmatch"
            ? "La conversation sera supprimée pour vous deux et vous ne vous reverrez plus dans Découvrir."
            : "Elle disparaîtra de votre liste. Si votre match vous écrit à nouveau, seuls les nouveaux messages réapparaîtront."
        }
        confirmLabel={confirm === "unmatch" ? "Annuler le match" : "Supprimer"}
        destructive
        loading={busy}
        onConfirm={runConfirm}
        onCancel={() => setConfirm(null)}
      />
      {safety.dialog}
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center", height: 60, borderBottomWidth: StyleSheet.hairlineWidth },
  headerUser: { flex: 1, flexDirection: "row", alignItems: "center" },
  iconBtn: { padding: 6 },
  bubbleRow: { flexDirection: "row", marginVertical: 3 },
  bubble: { maxWidth: "80%", paddingHorizontal: 14, paddingVertical: 8, borderWidth: 1 },
  composer: { flexDirection: "row", alignItems: "flex-end", borderTopWidth: StyleSheet.hairlineWidth },
  input: { flex: 1, minHeight: 44, maxHeight: 120, paddingTop: 10, paddingBottom: 10, borderWidth: 1 },
  send: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" }
});
