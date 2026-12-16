import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, KeyboardAvoidingView, Platform, Pressable, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useFocusEffect } from "@react-navigation/native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage, isApiError } from "../../api/client";
import { matchesApi } from "../../api/endpoints";
import type { Message } from "../../api/types";
import { dayLabel, randomId, timeLabel } from "../../lib/format";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { queryClient, queryKeys } from "../../state/queryClient";
import { useRealtimeStatus } from "../../state/RealtimeProvider";
import { useTheme } from "../../theme";
import { Avatar, Dialog, EmptyState, IconButton, Loading, Text, showToast } from "../../ui";
import { BlockDialog, ReportDialog } from "../safety/SafetyDialogs";
import { applyReadReceipt, clearUnread, markMessageFailed, removeMessage, touchMatchList, upsertMessage } from "./cache";
import { useMatch, useMessages } from "./hooks";

const MAX_LENGTH = 1000;

export function ChatScreen({ navigation, route }: RootScreenProps<"Chat">) {
  const { matchId } = route.params;
  const { me } = useAuth();
  const { colors, spacing, radii } = useTheme();
  const realtime = useRealtimeStatus();
  const match = useMatch(matchId);
  const messages = useMessages(matchId);
  const [draft, setDraft] = useState("");
  const [menu, setMenu] = useState(false);
  const [dialog, setDialog] = useState<"unmatch" | "block" | "report" | null>(null);
  const [unmatching, setUnmatching] = useState(false);
  const focused = useRef(false);

  const items = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const partner = match.data?.partner;
  const gone = (match.isError && isApiError(match.error, "not_found")) || (messages.isError && isApiError(messages.error, "not_found"));

  // Mark incoming messages as read while the conversation is on screen.
  const hasUnread = items.some((m) => m.senderId !== me?.id && !m.readAt && !m.pending);
  const markRead = useCallback(async () => {
    try {
      const receipt = await matchesApi.markRead(matchId);
      applyReadReceipt(receipt);
      clearUnread(matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
    } catch {
      // Not critical: retried on next message or focus.
    }
  }, [matchId]);

  useFocusEffect(
    useCallback(() => {
      focused.current = true;
      return () => {
        focused.current = false;
      };
    }, [])
  );

  useEffect(() => {
    if (hasUnread && focused.current) {
      void markRead();
    }
  }, [hasUnread, markRead]);

  const send = async (body: string, clientId = randomId()) => {
    if (!me) {
      return;
    }
    upsertMessage({ id: clientId, clientId, matchId, senderId: me.id, recipientId: partner?.userId ?? "", body, createdAt: new Date().toISOString(), readAt: null, pending: true });
    try {
      const saved = await matchesApi.send(matchId, body, clientId);
      upsertMessage({ ...saved, clientId });
      touchMatchList(saved, me.id);
    } catch (e) {
      markMessageFailed(matchId, clientId);
      showToast(errorMessage(e), "error");
    }
  };

  const submit = () => {
    const body = draft.trim();
    if (!body) {
      return;
    }
    setDraft("");
    void send(body);
  };

  const retry = (m: Message) => {
    if (m.clientId) {
      removeMessage(matchId, m.clientId);
      void send(m.body);
    }
  };

  const unmatch = async () => {
    setUnmatching(true);
    try {
      await matchesApi.unmatch(matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      showToast("Match supprimé.", "info");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setUnmatching(false);
    }
  };

  if (gone) {
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: colors.background }}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <EmptyState icon="chatbubble-ellipses-outline" message="Ce match n'existe plus." title="Conversation terminée" />
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView edges={["top", "bottom"]} style={{ flex: 1, backgroundColor: colors.background }}>
      <View style={{ flexDirection: "row", alignItems: "center", gap: spacing.xs, paddingHorizontal: spacing.xs, paddingVertical: 6, borderBottomWidth: 1, borderBottomColor: colors.border }}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <Pressable
          accessibilityLabel={partner ? `Voir le profil de ${partner.firstName}` : "Profil"}
          accessibilityRole="button"
          disabled={!partner}
          onPress={() => partner && navigation.navigate("ProfileDetail", { userId: partner.userId })}
          style={{ flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm }}
        >
          <Avatar photo={partner?.photo} size={40} />
          <View>
            <Text variant="heading">{partner?.firstName ?? " "}</Text>
            <Text tone="subtle" variant="caption">
              {realtime === "online" ? "Messagerie en temps réel" : "Reconnexion…"}
            </Text>
          </View>
        </Pressable>
        <IconButton icon="ellipsis-horizontal" label="Options de la conversation" onPress={() => setMenu(true)} />
      </View>

      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={{ flex: 1 }}>
        {messages.isLoading ? (
          <Loading />
        ) : (
          <FlatList
            contentContainerStyle={{ padding: spacing.md, gap: 4, flexGrow: 1 }}
            data={items}
            inverted
            keyExtractor={(m) => m.clientId ?? m.id}
            ListEmptyComponent={
              <View style={{ flex: 1, alignItems: "center", justifyContent: "center", padding: spacing.xl, transform: [{ scaleY: -1 }] }}>
                <Avatar photo={partner?.photo} size={96} />
                <Text align="center" serif style={{ marginTop: spacing.md }} variant="title">
                  Vous avez matché avec {partner?.firstName}
                </Text>
                <Text align="center" tone="muted">
                  Un simple bonjour suffit souvent. Pourquoi pas une question sur ses passions ?
                </Text>
              </View>
            }
            ListFooterComponent={messages.isFetchingNextPage ? <ActivityIndicator color={colors.primary} /> : null}
            onEndReached={() => {
              if (messages.hasNextPage && !messages.isFetchingNextPage) {
                void messages.fetchNextPage();
              }
            }}
            onEndReachedThreshold={0.3}
            renderItem={({ item, index }) => {
              const mine = item.senderId === me?.id;
              const older = items[index + 1];
              const showDay = !older || new Date(older.createdAt).toDateString() !== new Date(item.createdAt).toDateString();
              const lastMine = mine && index === items.findIndex((m) => m.senderId === me?.id);
              return (
                <View>
                  {showDay ? (
                    <Text align="center" style={{ marginVertical: spacing.sm }} tone="subtle" variant="caption">
                      {dayLabel(item.createdAt)}
                    </Text>
                  ) : null}
                  <Pressable
                    accessibilityHint={item.failed ? "Touchez pour réessayer" : undefined}
                    disabled={!item.failed}
                    onPress={() => retry(item)}
                    style={{
                      alignSelf: mine ? "flex-end" : "flex-start",
                      maxWidth: "80%",
                      backgroundColor: mine ? colors.primary : colors.surface,
                      borderColor: mine ? colors.primary : colors.border,
                      borderWidth: 1,
                      borderRadius: radii.lg,
                      borderBottomRightRadius: mine ? 6 : radii.lg,
                      borderBottomLeftRadius: mine ? radii.lg : 6,
                      paddingHorizontal: 14,
                      paddingVertical: 9,
                      opacity: item.pending ? 0.7 : 1
                    }}
                    testID="chat-bubble"
                  >
                    <Text tone={mine ? "onPrimary" : "default"}>{item.body}</Text>
                    <Text style={{ alignSelf: "flex-end", marginTop: 2, opacity: 0.75 }} tone={mine ? "onPrimary" : "subtle"} variant="caption">
                      {timeLabel(item.createdAt)}
                    </Text>
                  </Pressable>
                  {item.failed ? (
                    <Text style={{ alignSelf: "flex-end" }} tone="danger" variant="caption">
                      Échec de l’envoi · toucher pour réessayer
                    </Text>
                  ) : lastMine ? (
                    <Text style={{ alignSelf: "flex-end", marginTop: 2 }} tone="subtle" variant="caption">
                      {item.pending ? "Envoi…" : item.readAt ? `Vu à ${timeLabel(item.readAt)}` : "Envoyé"}
                    </Text>
                  ) : null}
                </View>
              );
            }}
          />
        )}
        <View style={{ flexDirection: "row", alignItems: "flex-end", gap: spacing.xs, padding: spacing.sm, borderTopWidth: 1, borderTopColor: colors.border, backgroundColor: colors.background }}>
          <TextInput
            accessibilityLabel="Votre message"
            maxLength={MAX_LENGTH}
            multiline
            onChangeText={setDraft}
            placeholder="Écrire un message…"
            placeholderTextColor={colors.textSubtle}
            style={{ flex: 1, maxHeight: 130, minHeight: 44, borderRadius: 22, borderWidth: 1, borderColor: colors.border, backgroundColor: colors.surface, color: colors.text, paddingHorizontal: 16, paddingTop: 11, paddingBottom: 11, fontSize: 16 }}
            testID="chat-input"
            value={draft}
          />
          <IconButton background={draft.trim() ? colors.primary : colors.surfaceMuted} color={draft.trim() ? colors.onPrimary : colors.textSubtle} disabled={!draft.trim()} icon="arrow-up" label="Envoyer" onPress={submit} size={22} testID="chat-send" />
        </View>
      </KeyboardAvoidingView>

      <Dialog cancelLabel="Fermer" confirmLabel="Voir le profil" onCancel={() => setMenu(false)} onConfirm={() => { setMenu(false); if (partner) { navigation.navigate("ProfileDetail", { userId: partner.userId }); } }} title={partner?.firstName ?? "Options"} visible={menu}>
        <View style={{ gap: 2 }}>
          {[
            { key: "unmatch" as const, icon: "heart-dislike-outline" as const, label: "Supprimer le match" },
            { key: "block" as const, icon: "ban-outline" as const, label: "Bloquer" },
            { key: "report" as const, icon: "flag-outline" as const, label: "Signaler" }
          ].map((o) => (
            <Pressable accessibilityRole="button" key={o.key} onPress={() => { setMenu(false); setDialog(o.key); }} style={{ flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingVertical: 10 }}>
              <Ionicons color={colors.danger} name={o.icon} size={20} />
              <Text tone="danger" variant="label">
                {o.label}
              </Text>
            </Pressable>
          ))}
        </View>
      </Dialog>
      <Dialog
        confirmLabel="Supprimer le match"
        destructive
        loading={unmatching}
        message="La conversation sera effacée pour vous deux et ce profil ne vous sera plus proposé."
        onCancel={() => setDialog(null)}
        onConfirm={unmatch}
        title={`Ne plus matcher avec ${partner?.firstName ?? ""} ?`}
        visible={dialog === "unmatch"}
      />
      {partner ? (
        <>
          <BlockDialog firstName={partner.firstName} onClose={() => setDialog(null)} onDone={() => navigation.goBack()} userId={partner.userId} visible={dialog === "block"} />
          <ReportDialog firstName={partner.firstName} onClose={() => setDialog(null)} onDone={() => navigation.goBack()} userId={partner.userId} visible={dialog === "report"} />
        </>
      ) : null}
    </SafeAreaView>
  );
}
