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
import { SafeAreaView } from "react-native-safe-area-context";
import { useFocusEffect } from "@react-navigation/native";
import { useInfiniteQuery, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { listMessages, markConversationRead, sendMessage } from "../../api/chat";
import { ApiError, errorMessage } from "../../api/client";
import { getMatch, unmatch } from "../../api/matching";
import { queryKeys } from "../../api/queryKeys";
import type { MatchSummary, Message, MessagesPage } from "../../api/types";
import { formatClock, formatDay, isSameDay } from "../../lib/format";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { appendMessage, setActiveConversation, useRealtime } from "../../state/realtime";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Avatar, Button, Dialog, EmptyState, IconButton, LoadingState, Text, showToast } from "../../ui";
import { SafetyDialogs } from "../safety/SafetyDialogs";

type Pending = { localId: string; content: string; failed: boolean; createdAt: string };
type Row =
  | { kind: "message"; message: Message; mine: boolean; receipt?: string }
  | { kind: "pending"; pending: Pending }
  | { kind: "day"; label: string; key: string };

const MAX_LENGTH = 2000;

export function ChatScreen({ navigation, route }: RootScreenProps<"Chat">) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const { user } = useAuth();
  const { connected } = useRealtime();
  const { matchId } = route.params;
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<Pending[]>([]);
  const [menu, setMenu] = useState(false);
  const [confirmUnmatch, setConfirmUnmatch] = useState(false);
  const [safety, setSafety] = useState<"report" | "block" | null>(null);
  const inputRef = useRef<TextInput>(null);

  const matchQuery = useQuery({
    queryKey: queryKeys.match(matchId),
    queryFn: () => getMatch(matchId),
    initialData: () => queryClient.getQueryData<MatchSummary[]>(queryKeys.matches)?.find((m) => m.id === matchId),
    retry: (count, err) => !(err instanceof ApiError && err.status === 404) && count < 2
  });
  const match = matchQuery.data;
  const conversationId = match?.conversationId;

  const messages = useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId ?? "none"),
    enabled: Boolean(conversationId),
    queryFn: ({ pageParam }) => listMessages(conversationId as string, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => (last.hasMore ? last.messages[0]?.id : undefined),
    refetchInterval: connected ? false : 8000
  });

  const newestId = messages.data?.pages[0]?.messages.at(-1)?.id;
  const markRead = useCallback(() => {
    if (!conversationId) return;
    markConversationRead(conversationId)
      .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.matches }))
      .catch(() => undefined);
  }, [conversationId, queryClient]);

  useFocusEffect(
    useCallback(() => {
      if (!conversationId) return undefined;
      setActiveConversation(conversationId);
      return () => setActiveConversation(null);
    }, [conversationId])
  );

  useEffect(() => {
    if (newestId) markRead();
  }, [newestId, markRead]);

  const otherReadAt = messages.data?.pages[0]?.otherLastReadAt;
  const rows = useMemo<Row[]>(() => {
    const chronological = [...(messages.data?.pages ?? [])].reverse().flatMap((p) => p.messages);
    const lastMine = [...chronological].reverse().find((m) => m.senderUserId === user?.id);
    const out: Row[] = [];
    chronological.forEach((message, i) => {
      const prev = chronological[i - 1];
      if (!prev || !isSameDay(prev.createdAt, message.createdAt)) {
        out.push({ kind: "day", label: formatDay(message.createdAt), key: `day-${message.id}` });
      }
      const mine = message.senderUserId === user?.id;
      let receipt: string | undefined;
      if (mine && lastMine?.id === message.id) {
        receipt = otherReadAt && new Date(otherReadAt) >= new Date(message.createdAt) ? "Vu" : "Envoyé";
      }
      out.push({ kind: "message", message, mine, receipt });
    });
    pending.forEach((p) => out.push({ kind: "pending", pending: p }));
    return out.reverse(); // inverted list: newest first
  }, [messages.data, pending, otherReadAt, user?.id]);

  const deliver = async (p: Pending) => {
    if (!conversationId) return;
    try {
      const sent = await sendMessage(conversationId, p.content);
      queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(
        queryKeys.messages(conversationId),
        (data) => appendMessage(data, sent)
      );
      setPending((list) => list.filter((x) => x.localId !== p.localId));
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    } catch (err) {
      setPending((list) => list.map((x) => (x.localId === p.localId ? { ...x, failed: true } : x)));
      if (err instanceof ApiError && err.status === 404) {
        showToast("Cette conversation n'est plus disponible.", "error");
      }
    }
  };

  const send = () => {
    const content = draft.trim();
    if (!content) return;
    const p: Pending = { localId: `local-${Date.now()}`, content, failed: false, createdAt: new Date().toISOString() };
    setPending((list) => [...list, p]);
    setDraft("");
    void deliver(p);
  };

  const retry = (p: Pending) => {
    setPending((list) => list.map((x) => (x.localId === p.localId ? { ...x, failed: false } : x)));
    void deliver({ ...p, failed: false });
  };

  const doUnmatch = async () => {
    try {
      await unmatch(matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      showToast("Match retiré.", "success");
      navigation.goBack();
    } catch (err) {
      showToast(errorMessage(err), "error");
    }
  };

  if (matchQuery.isLoading) {
    return <LoadingState />;
  }
  if (!match) {
    return (
      <SafeAreaView style={styles.safe}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} style={styles.backAlone} />
        <EmptyState
          icon="chatbubbles-outline"
          message="Ce match a été retiré ou n'existe plus."
          title="Conversation indisponible"
        />
      </SafeAreaView>
    );
  }

  const other = match.user;
  return (
    <SafeAreaView edges={["top", "bottom"]} style={styles.safe} testID="chat-screen">
      <View style={styles.header}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="chat-back" />
        <Pressable
          accessibilityLabel={`Voir le profil de ${other.firstName}`}
          accessibilityRole="button"
          onPress={() => navigation.navigate("ProfileDetail", { userId: other.userId, matchId })}
          style={styles.headerUser}
        >
          <Avatar size={40} url={other.photos[0]?.url} />
          <View>
            <Text variant="heading">{other.firstName}</Text>
            <Text color="textSubtle" variant="caption">
              {connected ? "Match" : "Hors ligne · synchronisation…"}
            </Text>
          </View>
        </Pressable>
        <IconButton
          icon="ellipsis-horizontal"
          label="Options de la conversation"
          onPress={() => setMenu(true)}
          testID="chat-menu"
        />
      </View>

      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={styles.flex}>
        {messages.isLoading ? (
          <LoadingState />
        ) : (
          <FlatList
            contentContainerStyle={styles.list}
            data={rows}
            inverted
            keyExtractor={(row) =>
              row.kind === "message" ? row.message.id : row.kind === "pending" ? row.pending.localId : row.key
            }
            ListEmptyComponent={
              <View style={styles.emptyChat}>
                <Avatar size={88} url={other.photos[0]?.url} />
                <Text align="center" variant="heading">
                  Vous et {other.firstName} avez matché
                </Text>
                <Text align="center" color="textMuted">
                  Un petit mot sincère vaut mieux qu’un long discours. Lancez-vous !
                </Text>
              </View>
            }
            ListFooterComponent={
              messages.isFetchingNextPage ? <ActivityIndicator color={theme.colors.primary} /> : null
            }
            onEndReached={() => {
              if (messages.hasNextPage && !messages.isFetchingNextPage) void messages.fetchNextPage();
            }}
            onEndReachedThreshold={0.3}
            renderItem={({ item }) => {
              if (item.kind === "day") {
                return (
                  <Text align="center" color="textSubtle" style={styles.day} variant="caption">
                    {item.label}
                  </Text>
                );
              }
              if (item.kind === "pending") {
                return (
                  <Pressable
                    disabled={!item.pending.failed}
                    onPress={() => retry(item.pending)}
                    style={[styles.bubble, styles.mine, styles.pending]}
                  >
                    <Text style={{ color: theme.colors.onPrimary }}>{item.pending.content}</Text>
                    <Text style={[styles.meta, { color: theme.colors.onPrimary }]} variant="caption">
                      {item.pending.failed ? "Échec de l'envoi · toucher pour réessayer" : "Envoi…"}
                    </Text>
                  </Pressable>
                );
              }
              const { message, mine, receipt } = item;
              return (
                <View style={styles.messageWrap}>
                  <View
                    style={[styles.bubble, mine ? styles.mine : styles.theirs]}
                    testID={mine ? "message-mine" : "message-theirs"}
                  >
                    <Text selectable style={mine ? { color: theme.colors.onPrimary } : undefined}>
                      {message.content}
                    </Text>
                    <Text
                      style={[styles.meta, { color: mine ? theme.colors.onPrimary : theme.colors.textSubtle }]}
                      variant="caption"
                    >
                      {formatClock(message.createdAt)}
                    </Text>
                  </View>
                  {receipt ? (
                    <Text color="textSubtle" style={styles.receipt} testID="message-receipt" variant="caption">
                      {receipt}
                    </Text>
                  ) : null}
                </View>
              );
            }}
          />
        )}

        <View style={styles.composer}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={MAX_LENGTH}
            multiline
            onChangeText={setDraft}
            placeholder={`Écrire à ${other.firstName}…`}
            placeholderTextColor={theme.colors.textSubtle}
            ref={inputRef}
            style={styles.input}
            testID="chat-input"
            value={draft}
          />
          <IconButton
            background={draft.trim() ? "primary" : "surfaceAlt"}
            color={draft.trim() ? "onPrimary" : "textSubtle"}
            disabled={!draft.trim()}
            icon="arrow-up"
            label="Envoyer"
            onPress={send}
            testID="chat-send"
          />
        </View>
      </KeyboardAvoidingView>

      <Dialog
        cancelLabel="Fermer"
        confirmLabel="Voir le profil"
        onCancel={() => setMenu(false)}
        onConfirm={() => {
          setMenu(false);
          navigation.navigate("ProfileDetail", { userId: other.userId, matchId });
        }}
        title={other.firstName}
        visible={menu}
      >
        <View style={styles.menu}>
          <Button
            icon="heart-dislike-outline"
            label="Retirer le match"
            onPress={() => {
              setMenu(false);
              setConfirmUnmatch(true);
            }}
            testID="chat-unmatch"
            variant="secondary"
          />
          <Button
            icon="flag-outline"
            label="Signaler"
            onPress={() => {
              setMenu(false);
              setSafety("report");
            }}
            variant="secondary"
          />
          <Button
            icon="ban-outline"
            label="Bloquer"
            onPress={() => {
              setMenu(false);
              setSafety("block");
            }}
            variant="danger"
          />
        </View>
      </Dialog>
      <Dialog
        confirmLabel="Retirer"
        destructive
        message="La conversation sera supprimée pour vous deux et vous ne vous reverrez plus dans Découvrir."
        onCancel={() => setConfirmUnmatch(false)}
        onConfirm={async () => {
          setConfirmUnmatch(false);
          await doUnmatch();
        }}
        testID="unmatch-dialog"
        title={`Retirer le match avec ${other.firstName} ?`}
        visible={confirmUnmatch}
      />
      <SafetyDialogs
        firstName={other.firstName}
        mode={safety}
        onClose={() => setSafety(null)}
        onDone={() => {
          setSafety(null);
          navigation.goBack();
        }}
        userId={other.userId}
      />
    </SafeAreaView>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    safe: { flex: 1, backgroundColor: t.colors.background },
    flex: { flex: 1 },
    backAlone: { margin: t.spacing.md },
    header: {
      flexDirection: "row",
      alignItems: "center",
      paddingHorizontal: t.spacing.xs,
      paddingVertical: t.spacing.xs,
      borderBottomWidth: StyleSheet.hairlineWidth,
      borderBottomColor: t.colors.border
    },
    headerUser: { flex: 1, flexDirection: "row", alignItems: "center", gap: t.spacing.sm },
    list: { padding: t.spacing.md, gap: 6, flexGrow: 1, width: "100%", maxWidth: 720, alignSelf: "center" },
    emptyChat: {
      flex: 1,
      alignItems: "center",
      justifyContent: "center",
      gap: t.spacing.sm,
      padding: t.spacing.xl,
      transform: [{ scaleY: -1 }]
    },
    day: { marginVertical: t.spacing.sm },
    messageWrap: { gap: 2 },
    bubble: {
      maxWidth: "80%",
      paddingHorizontal: t.spacing.md,
      paddingVertical: t.spacing.xs + 2,
      borderRadius: t.radius.lg
    },
    mine: { alignSelf: "flex-end", backgroundColor: t.colors.primary, borderBottomRightRadius: 6 },
    theirs: {
      alignSelf: "flex-start",
      backgroundColor: t.colors.surface,
      borderWidth: 1,
      borderColor: t.colors.border,
      borderBottomLeftRadius: 6
    },
    pending: { opacity: 0.7 },
    meta: { opacity: 0.75, alignSelf: "flex-end", marginTop: 2, fontSize: 11 },
    receipt: { alignSelf: "flex-end", marginRight: 4 },
    composer: {
      flexDirection: "row",
      alignItems: "flex-end",
      gap: t.spacing.xs,
      padding: t.spacing.sm,
      borderTopWidth: StyleSheet.hairlineWidth,
      borderTopColor: t.colors.border,
      backgroundColor: t.colors.surface
    },
    input: {
      flex: 1,
      minHeight: 44,
      maxHeight: 140,
      borderRadius: t.radius.lg,
      paddingHorizontal: t.spacing.md,
      paddingTop: 11,
      paddingBottom: 11,
      backgroundColor: t.colors.surfaceAlt,
      color: t.colors.text,
      fontSize: 16
    },
    menu: { gap: t.spacing.xs }
  });
