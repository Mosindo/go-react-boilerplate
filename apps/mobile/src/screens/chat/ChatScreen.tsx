import { Ionicons } from "@expo/vector-icons";
import { useFocusEffect } from "@react-navigation/native";
import { useMutation } from "@tanstack/react-query";
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { chatApi, discoveryApi, safetyApi } from "../../api/endpoints";
import type { Conversation, Message } from "../../api/types";
import { errorCode, errorMessage } from "../../lib/errors";
import { formatDay, formatTime } from "../../lib/format";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient, useAuth } from "../../state/AuthProvider";
import { keys, useMessages, type MessagesData } from "../../state/queries";
import { useRealtime } from "../../state/RealtimeProvider";
import { showToast } from "../../state/toast";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, ConfirmDialog, EmptyState, ErrorState, Header, IconButton, Loading, Sheet, Text } from "../../ui";

type Pending = { tempId: string; content: string; failed: boolean; sentAt: number };
type Row = { kind: "message"; message: Message } | { kind: "day"; label: string; key: string };

export function ChatScreen({ navigation, route }: RootScreenProps<"Chat">) {
  const { conversationId, peerName, peerUserId, matchId, peerPhotoUrl } = route.params;
  const { user } = useAuth();
  const { status } = useRealtime();
  const { colors, radii, spacing } = useTheme();
  const query = useMessages(conversationId, status === "online");
  const [text, setText] = useState("");
  const [pending, setPending] = useState<Pending[]>([]);
  const [menu, setMenu] = useState(false);
  const [confirm, setConfirm] = useState<null | "clear" | "unmatch" | "block">(null);
  const lastMarked = useRef<string | null>(null);

  const messages = useMemo(
    () =>
      (query.data?.pages ?? [])
        .slice()
        .reverse()
        .flatMap((p) => p.messages),
    [query.data]
  );
  const peerLastReadAt = query.data?.pages[0]?.peerLastReadAt ?? null;
  const notFound = errorCode(query.error) === "conversation_not_found";

  // Mark as read whenever a new incoming message is displayed.
  const newestIncoming = [...messages].reverse().find((m) => m.senderUserId !== user?.id);
  const markRead = useCallback(() => {
    if (!newestIncoming || lastMarked.current === newestIncoming.id) return;
    lastMarked.current = newestIncoming.id;
    void chatApi.markRead(conversationId).then(() => {
      queryClient.setQueryData<Conversation[]>(keys.conversations, (list) =>
        list?.map((c) => (c.id === conversationId ? { ...c, unreadCount: 0 } : c))
      );
      void queryClient.invalidateQueries({ queryKey: keys.notifications });
    });
  }, [conversationId, newestIncoming]);
  useFocusEffect(markRead);
  useEffect(markRead, [markRead]);

  const sendMessage = async (content: string, tempId: string) => {
    setPending((p) => [...p.filter((x) => x.tempId !== tempId), { tempId, content, failed: false, sentAt: Date.now() }]);
    try {
      const message = await chatApi.send(conversationId, content);
      queryClient.setQueryData<MessagesData>(keys.messages(conversationId), (d) => {
        if (!d || d.pages.length === 0) return d;
        if (d.pages.some((p) => p.messages.some((m) => m.id === message.id))) return d;
        const [newest, ...older] = d.pages;
        return { ...d, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
      });
      setPending((p) => p.filter((x) => x.tempId !== tempId));
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
    } catch (error) {
      setPending((p) => p.map((x) => (x.tempId === tempId ? { ...x, failed: true } : x)));
      showToast(errorMessage(error), { tone: "error" });
    }
  };

  const submit = () => {
    const content = text.trim();
    if (!content) return;
    setText("");
    void sendMessage(content, `tmp-${Date.now()}`);
  };

  const leave = () => {
    void queryClient.invalidateQueries({ queryKey: keys.conversations });
    navigation.goBack();
  };

  const action = useMutation({
    mutationFn: async (kind: "clear" | "unmatch" | "block") => {
      if (kind === "clear") await chatApi.clear(conversationId);
      if (kind === "unmatch" && matchId) await discoveryApi.unmatch(matchId);
      if (kind === "block" && peerUserId) await safetyApi.block(peerUserId);
      return kind;
    },
    onSuccess: (kind) => {
      setConfirm(null);
      queryClient.removeQueries({ queryKey: keys.messages(conversationId) });
      showToast(
        kind === "clear" ? "Conversation supprimée de votre côté." : kind === "unmatch" ? "Match annulé." : `${peerName} est bloqué·e.`,
        { tone: "success" }
      );
      leave();
    },
    onError: (error) => {
      setConfirm(null);
      showToast(errorMessage(error), { tone: "error" });
    }
  });

  const rows = useMemo<Row[]>(() => {
    const out: Row[] = [];
    let lastDay = "";
    for (const m of messages) {
      const day = formatDay(m.createdAt);
      if (day !== lastDay) {
        out.push({ kind: "day", label: day, key: `day-${m.id}` });
        lastDay = day;
      }
      out.push({ kind: "message", message: m });
    }
    return out.reverse(); // inverted list: newest first
  }, [messages]);

  const lastMine = [...messages].reverse().find((m) => m.senderUserId === user?.id);

  // The realtime echo of our own message can arrive before the HTTP response:
  // hide the optimistic bubble as soon as the delivered copy is displayed.
  const visiblePending = pending.filter(
    (p) =>
      p.failed ||
      !messages.some((m) => m.senderUserId === user?.id && m.content === p.content && Date.parse(m.createdAt) >= p.sentAt - 60_000)
  );

  const headerTitle = (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`Voir le profil de ${peerName}`}
      disabled={!peerUserId}
      onPress={() => peerUserId && navigation.navigate("ProfileDetail", { userId: peerUserId, matchId, conversationId })}
      style={styles.headerTitle}
    >
      <Avatar uri={peerPhotoUrl} name={peerName} size={36} />
      <Text variant="heading" numberOfLines={1}>
        {peerName}
      </Text>
    </Pressable>
  );

  let body: React.ReactNode;
  if (query.isLoading) {
    body = <Loading />;
  } else if (notFound) {
    body = (
      <EmptyState
        icon="chatbubble-outline"
        title="Conversation indisponible"
        body="Ce match a pris fin."
        actionLabel="Retour"
        onAction={leave}
      />
    );
  } else if (query.isError) {
    body = <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  } else {
    body = (
      <FlatList
        testID="chat-messages"
        inverted
        data={rows}
        keyExtractor={(r) => (r.kind === "day" ? r.key : r.message.id)}
        contentContainerStyle={{ padding: spacing.md, gap: 4, flexGrow: 1 }}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
        }}
        onEndReachedThreshold={0.3}
        ListHeaderComponent={
          <View style={{ gap: 4 }}>
            {visiblePending
              .slice()
              .reverse()
              .map((p) => (
                <Pressable
                  key={p.tempId}
                  disabled={!p.failed}
                  onPress={() => void sendMessage(p.content, p.tempId)}
                  accessibilityLabel={p.failed ? "Échec de l'envoi, toucher pour réessayer" : "Envoi en cours"}
                  style={[
                    styles.bubble,
                    styles.mine,
                    { backgroundColor: colors.primary, borderRadius: radii.md, opacity: p.failed ? 0.6 : 0.8 }
                  ]}
                >
                  <Text style={{ color: colors.onPrimary }}>{p.content}</Text>
                  <Text variant="caption" style={{ color: colors.onPrimary, opacity: 0.8 }}>
                    {p.failed ? "Échec · toucher pour réessayer" : "Envoi…"}
                  </Text>
                </Pressable>
              ))}
          </View>
        }
        ListFooterComponent={
          query.isFetchingNextPage ? (
            <ActivityIndicator color={colors.primary} style={{ margin: 12 }} />
          ) : messages.length === 0 ? (
            <View style={styles.intro}>
              <Avatar uri={peerPhotoUrl} name={peerName} size={88} ring />
              <Text variant="heading" center>
                Vous avez matché avec {peerName}
              </Text>
              <Text tone="muted" center>
                Lancez la conversation avec un message sincère. Restez bienveillant·e.
              </Text>
            </View>
          ) : null
        }
        renderItem={({ item }) => {
          if (item.kind === "day") {
            return (
              <Text variant="caption" tone="subtle" center style={styles.day}>
                {item.label}
              </Text>
            );
          }
          const m = item.message;
          const mine = m.senderUserId === user?.id;
          const isLastMine = lastMine?.id === m.id;
          const read = isLastMine && peerLastReadAt !== null && new Date(peerLastReadAt) >= new Date(m.createdAt);
          return (
            <View style={mine ? styles.mineWrap : styles.theirsWrap}>
              <View
                style={[
                  styles.bubble,
                  mine ? styles.mine : styles.theirs,
                  { backgroundColor: mine ? colors.primary : colors.surface, borderColor: colors.border, borderRadius: radii.md }
                ]}
              >
                <Text selectable style={{ color: mine ? colors.onPrimary : colors.text }}>
                  {m.content}
                </Text>
                <Text variant="caption" style={{ color: mine ? colors.onPrimary : colors.textSubtle, opacity: 0.8, alignSelf: "flex-end" }}>
                  {formatTime(m.createdAt)}
                </Text>
              </View>
              {isLastMine ? (
                <Text variant="caption" tone="subtle" style={styles.receipt}>
                  {read ? "Lu" : "Envoyé"}
                </Text>
              ) : null}
            </View>
          );
        }}
      />
    );
  }

  return (
    <SafeAreaView edges={["top", "bottom"]} style={[styles.flex, { backgroundColor: colors.background }]} testID="chat-screen">
      <View style={[styles.header, { borderBottomColor: colors.border, paddingHorizontal: spacing.md }]}>
        <Header
          onBack={navigation.goBack}
          right={<IconButton icon="ellipsis-horizontal" label="Options" tone="plain" onPress={() => setMenu(true)} />}
        />
        <View style={styles.headerCenter} pointerEvents="box-none">
          {headerTitle}
        </View>
      </View>
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {body}
        {!notFound ? (
          <View style={[styles.composer, { borderTopColor: colors.border, backgroundColor: colors.background }]}>
            <TextInput
              testID="chat-input"
              accessibilityLabel="Votre message"
              value={text}
              onChangeText={setText}
              placeholder="Écrire un message…"
              placeholderTextColor={colors.textSubtle}
              multiline
              maxLength={2000}
              style={[
                styles.input,
                { color: colors.text, backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg }
              ]}
              onKeyPress={(e) => {
                const native = e.nativeEvent as { key: string; shiftKey?: boolean };
                if (Platform.OS === "web" && native.key === "Enter" && !native.shiftKey) {
                  e.preventDefault();
                  submit();
                }
              }}
            />
            <Pressable
              testID="chat-send"
              accessibilityRole="button"
              accessibilityLabel="Envoyer"
              disabled={!text.trim()}
              onPress={submit}
              style={[styles.send, { backgroundColor: text.trim() ? colors.primary : colors.surfaceAlt }]}
            >
              <Ionicons name="arrow-up" size={22} color={text.trim() ? colors.onPrimary : colors.textSubtle} />
            </Pressable>
          </View>
        ) : null}
      </KeyboardAvoidingView>

      <Sheet
        visible={menu}
        title={peerName}
        onClose={() => setMenu(false)}
        options={[
          ...(peerUserId
            ? [
                {
                  label: "Voir le profil",
                  icon: "person-outline" as const,
                  onPress: () => navigation.navigate("ProfileDetail", { userId: peerUserId, matchId, conversationId })
                }
              ]
            : []),
          { label: "Supprimer la conversation (pour moi)", icon: "trash-outline" as const, onPress: () => setConfirm("clear") },
          ...(matchId ? [{ label: "Annuler le match", icon: "heart-dislike-outline" as const, onPress: () => setConfirm("unmatch") }] : []),
          ...(peerUserId
            ? [
                { label: "Bloquer", icon: "ban-outline" as const, danger: true, onPress: () => setConfirm("block") },
                {
                  label: "Signaler",
                  icon: "flag-outline" as const,
                  danger: true,
                  onPress: () => navigation.navigate("Report", { userId: peerUserId, firstName: peerName })
                }
              ]
            : [])
        ]}
      />
      <ConfirmDialog
        visible={confirm !== null}
        title={
          confirm === "clear"
            ? "Supprimer la conversation ?"
            : confirm === "unmatch"
              ? `Annuler le match avec ${peerName} ?`
              : `Bloquer ${peerName} ?`
        }
        body={
          confirm === "clear"
            ? "L'historique sera effacé de votre côté uniquement."
            : confirm === "unmatch"
              ? "Vous ne pourrez plus vous écrire et vous ne vous reverrez plus."
              : "Cette personne ne pourra plus vous voir ni vous écrire. Elle n'en sera pas informée."
        }
        confirmLabel={confirm === "clear" ? "Supprimer" : confirm === "unmatch" ? "Annuler le match" : "Bloquer"}
        danger
        loading={action.isPending}
        onCancel={() => setConfirm(null)}
        onConfirm={() => confirm && action.mutate(confirm)}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { borderBottomWidth: StyleSheet.hairlineWidth },
  headerCenter: { ...StyleSheet.absoluteFillObject, alignItems: "center", justifyContent: "center" },
  headerTitle: { flexDirection: "row", alignItems: "center", gap: 10, maxWidth: "60%" },
  bubble: { paddingHorizontal: 14, paddingVertical: 9, maxWidth: "80%", gap: 2, borderWidth: StyleSheet.hairlineWidth },
  mine: { alignSelf: "flex-end", borderBottomRightRadius: 4 },
  theirs: { alignSelf: "flex-start", borderBottomLeftRadius: 4 },
  mineWrap: { alignItems: "flex-end" },
  theirsWrap: { alignItems: "flex-start" },
  receipt: { marginTop: 2, marginRight: 4 },
  day: { marginVertical: 10 },
  intro: { alignItems: "center", gap: 10, padding: 24, marginBottom: 12 },
  composer: { flexDirection: "row", alignItems: "flex-end", gap: 10, padding: 10, borderTopWidth: StyleSheet.hairlineWidth },
  input: { flex: 1, minHeight: 44, maxHeight: 140, paddingHorizontal: 16, paddingTop: 11, paddingBottom: 11, fontSize: 16, borderWidth: 1 },
  send: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" }
});
