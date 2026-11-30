import React, { useEffect, useMemo, useState } from "react";
import { FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet, TextInput, View } from "react-native";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { chatApi, safetyApi } from "../../api/endpoints";
import type { Message, MessagesPage } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { dayLabel, messageTime } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import type { RootStackParamList } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme";
import { Avatar, ErrorState, IconButton, Loading, Screen, Text, useFeedback } from "../../ui";

type Row = { kind: "message"; message: Message; showDay: boolean } | { kind: "pending"; id: string; body: string };

export function ChatScreen({ navigation, route }: NativeStackScreenProps<RootStackParamList, "Chat">) {
  const { matchId } = route.params;
  const { user } = useAuth();
  const { colors, radii, type } = useTheme();
  const { connected } = useRealtime();
  const { toast, confirm, choose } = useFeedback();
  const client = useQueryClient();
  const [draft, setDraft] = useState("");

  const conversation = useQuery({
    queryKey: queryKeys.conversation(matchId),
    queryFn: () => chatApi.conversation(matchId),
    refetchInterval: connected ? false : 15_000
  });
  const messages = useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => chatApi.messages(matchId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: connected ? false : 10_000
  });

  // Mark as read when opening the thread and whenever new messages arrive.
  const newestId = messages.data?.pages[0]?.messages[0]?.id;
  useEffect(() => {
    if (!newestId) return;
    chatApi
      .markRead(matchId)
      .then(() => client.invalidateQueries({ queryKey: queryKeys.conversations }))
      .catch(() => undefined);
  }, [newestId, matchId, client]);

  const send = useMutation({
    mutationFn: (body: string) => chatApi.send(matchId, body),
    onSuccess: (msg) => {
      client.setQueryData<InfiniteData<MessagesPage, string | null>>(queryKeys.messages(matchId), (data) => {
        if (!data || data.pages.length === 0) return data;
        if (data.pages.some((p) => p.messages.some((m) => m.id === msg.id))) return data;
        const [first, ...rest] = data.pages;
        return { ...data, pages: [{ ...first, messages: [msg, ...first.messages] }, ...rest] };
      });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
    },
    onError: (err, body) => {
      setDraft(body);
      toast(errorMessage(err, "Message non envoyé."), "danger");
    }
  });

  const rows = useMemo<Row[]>(() => {
    const list = messages.data?.pages.flatMap((p) => p.messages) ?? [];
    const out: Row[] = [];
    if (send.isPending && send.variables) {
      out.push({ kind: "pending", id: "pending", body: send.variables });
    }
    list.forEach((m, i) => {
      const older = list[i + 1];
      out.push({ kind: "message", message: m, showDay: !older || dayLabel(older.createdAt) !== dayLabel(m.createdAt) });
    });
    return out;
  }, [messages.data, send.isPending, send.variables]);

  const other = conversation.data?.profile;
  const otherReadAt = conversation.data?.otherLastReadAt ? new Date(conversation.data.otherLastReadAt).getTime() : 0;
  const lastMineId = messages.data?.pages[0]?.messages.find((m) => m.senderId === user?.id)?.id;

  const submit = () => {
    const body = draft.trim();
    if (!body || send.isPending) return;
    setDraft("");
    send.mutate(body);
  };

  const menu = async () => {
    if (!other) return;
    const action = await choose(other.firstName, [
      { label: "Voir le profil", value: "profile" },
      { label: "Effacer l'historique (pour moi)", value: "clear" },
      { label: "Annuler le match", value: "unmatch", destructive: true },
      { label: "Signaler", value: "report", destructive: true },
      { label: "Bloquer", value: "block", destructive: true }
    ]);
    if (action === "profile") navigation.navigate("Profile", { userId: other.userId });
    if (action === "report") navigation.navigate("Report", { userId: other.userId, firstName: other.firstName });
    if (action === "clear") {
      if (
        await confirm({
          title: "Effacer l'historique ?",
          message: "Les messages seront masqués pour vous uniquement.",
          confirmLabel: "Effacer"
        })
      ) {
        await chatApi.clear(matchId).catch((err) => toast(errorMessage(err), "danger"));
        await client.invalidateQueries({ queryKey: queryKeys.messages(matchId) });
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
      }
    }
    if (action === "unmatch" || action === "block") {
      const isBlock = action === "block";
      const ok = await confirm({
        title: isBlock ? `Bloquer ${other.firstName} ?` : `Annuler le match avec ${other.firstName} ?`,
        message: "La conversation sera supprimée pour vous deux. Cette action est définitive.",
        confirmLabel: isBlock ? "Bloquer" : "Annuler le match",
        destructive: true
      });
      if (!ok) return;
      try {
        if (isBlock) {
          await safetyApi.block(other.userId);
        } else {
          await chatApi.unmatch(matchId);
        }
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        toast(isBlock ? "Membre bloqué." : "Match annulé.", "success");
        navigation.goBack();
      } catch (err) {
        toast(errorMessage(err), "danger");
      }
    }
  };

  if (conversation.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(conversation.error)} onRetry={() => navigation.goBack()} />
      </Screen>
    );
  }

  return (
    <Screen edges={["top", "left", "right", "bottom"]} testID="chat-screen">
      <View style={[styles.header, { borderColor: colors.border }]}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="chat-back" />
        <Pressable
          accessibilityRole="button"
          disabled={!other}
          onPress={() => other && navigation.navigate("Profile", { userId: other.userId })}
          style={styles.headerProfile}
        >
          <Avatar photo={other?.photos[0]} size={38} />
          <Text numberOfLines={1} variant="heading">
            {other?.firstName ?? "…"}
          </Text>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={menu} testID="chat-menu" />
      </View>

      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} keyboardVerticalOffset={8} style={styles.flex}>
        {messages.isPending ? (
          <Loading />
        ) : (
          <FlatList
            ListEmptyComponent={
              <View style={styles.empty}>
                <Text center tone="muted">
                  Vous avez matché avec {other?.firstName}. Brisez la glace : posez une question sur son profil !
                </Text>
              </View>
            }
            contentContainerStyle={styles.messages}
            data={rows}
            inverted={rows.length > 0}
            keyExtractor={(r) => (r.kind === "message" ? r.message.id : r.id)}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && messages.fetchNextPage()}
            onEndReachedThreshold={0.3}
            renderItem={({ item }) => {
              if (item.kind === "pending") {
                return (
                  <View style={[styles.bubble, styles.mine, { backgroundColor: colors.bubbleMine, borderRadius: radii.lg, opacity: 0.6 }]}>
                    <Text style={{ color: colors.bubbleMineText }}>{item.body}</Text>
                  </View>
                );
              }
              const m = item.message;
              const mine = m.senderId === user?.id;
              const seen = mine && m.id === lastMineId && otherReadAt >= new Date(m.createdAt).getTime();
              return (
                <View>
                  {item.showDay ? (
                    <Text center style={styles.day} tone="subtle" variant="caption">
                      {dayLabel(m.createdAt)}
                    </Text>
                  ) : null}
                  <View
                    accessibilityLabel={`${mine ? "Vous" : other?.firstName} à ${messageTime(m.createdAt)} : ${m.body}`}
                    style={[
                      styles.bubble,
                      mine ? styles.mine : styles.theirs,
                      { backgroundColor: mine ? colors.bubbleMine : colors.bubbleTheirs, borderRadius: radii.lg }
                    ]}
                    testID="chat-message"
                  >
                    <Text style={{ color: mine ? colors.bubbleMineText : colors.bubbleTheirsText }}>{m.body}</Text>
                    <Text style={[styles.time, { color: mine ? colors.bubbleMineText : colors.textSubtle }]} variant="caption">
                      {messageTime(m.createdAt)}
                    </Text>
                  </View>
                  {mine && m.id === lastMineId ? (
                    <Text style={styles.receipt} tone="subtle" variant="caption">
                      {seen ? "Lu" : "Envoyé"}
                    </Text>
                  ) : null}
                </View>
              );
            }}
          />
        )}

        <View style={[styles.composer, { borderColor: colors.border, backgroundColor: colors.background }]}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={2000}
            multiline
            onChangeText={setDraft}
            placeholder="Écrire un message…"
            placeholderTextColor={colors.textSubtle}
            style={[
              type.body,
              styles.input,
              { color: colors.text, backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg }
            ]}
            testID="chat-input"
            value={draft}
          />
          <IconButton
            disabled={!draft.trim() || send.isPending}
            icon="send"
            label="Envoyer"
            onPress={submit}
            testID="chat-send"
            tone="primary"
          />
        </View>
      </KeyboardAvoidingView>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: {
    flex: 1
  },
  header: {
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: 6,
    paddingVertical: 6,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  headerProfile: {
    flex: 1,
    flexDirection: "row",
    alignItems: "center",
    gap: 10
  },
  messages: {
    padding: 14,
    gap: 6,
    flexGrow: 1
  },
  empty: {
    flex: 1,
    justifyContent: "center",
    padding: 24
  },
  day: {
    marginVertical: 10
  },
  bubble: {
    maxWidth: "80%",
    paddingHorizontal: 14,
    paddingVertical: 9,
    gap: 2
  },
  mine: {
    alignSelf: "flex-end",
    borderBottomRightRadius: 6
  },
  theirs: {
    alignSelf: "flex-start",
    borderBottomLeftRadius: 6
  },
  time: {
    alignSelf: "flex-end",
    opacity: 0.75,
    fontSize: 11
  },
  receipt: {
    alignSelf: "flex-end",
    marginTop: 2
  },
  composer: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 8,
    padding: 10,
    borderTopWidth: StyleSheet.hairlineWidth
  },
  input: {
    flex: 1,
    maxHeight: 120,
    minHeight: 44,
    paddingHorizontal: 14,
    paddingVertical: 10,
    borderWidth: 1
  }
});
