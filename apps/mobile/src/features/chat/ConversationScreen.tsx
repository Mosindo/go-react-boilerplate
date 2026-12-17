import { useFocusEffect } from "@react-navigation/native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ActivityIndicator, FlatList, KeyboardAvoidingView, Platform, Pressable, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { errorMessage } from "../../api/client";
import { chatApi, discoveryApi } from "../../api/endpoints";
import type { Message, MessagesPage } from "../../api/types";
import { useAuth } from "../../hooks/useAuth";
import { keys, upsertMessage, useConversation, useMessages } from "../../hooks/queries";
import { useRealtime } from "../../hooks/useRealtime";
import { useSafety } from "../../hooks/useSafety";
import { formatClock, formatDay, isSameDay } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { ActionSheet, Avatar, Chip, ErrorState, IconButton, LoadingState, Text, toast, useConfirm } from "../../ui";

const ICEBREAKERS = ["Salut ! Ton profil m'a fait sourire 🙂", "Quel est ton endroit préféré dans ta ville ?", "Plutôt café en terrasse ou balade ?"];

let clientSeq = 0;
const newClientId = () => `c${Date.now().toString(36)}${(clientSeq++).toString(36)}`;

export function ConversationScreen({ navigation, route }: AppScreenProps<"Conversation">) {
  const { conversationId } = route.params;
  const { colors, radii, spacing, type } = useTheme();
  const { user } = useAuth();
  const { connected } = useRealtime();
  const queryClient = useQueryClient();
  const conversation = useConversation(conversationId);
  const messages = useMessages(conversationId, !connected);
  const [draft, setDraft] = useState("");
  const [menu, setMenu] = useState(false);
  const [dialog, confirm] = useConfirm();
  const safety = useSafety(() => navigation.goBack());
  const focused = useRef(false);

  const items = useMemo(() => messages.data?.pages.flatMap((p) => p.messages) ?? [], [messages.data]);
  const otherLastReadAt = messages.data?.pages[0]?.otherLastReadAt ?? null;
  const other = conversation.data?.user;
  const newestIncoming = items.find((m) => m.senderId !== user?.id)?.id;

  const markRead = useCallback(() => {
    chatApi
      .markRead(conversationId)
      .then(() => {
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
        void queryClient.invalidateQueries({ queryKey: keys.notifications });
      })
      .catch(() => undefined);
  }, [conversationId, queryClient]);

  useFocusEffect(
    useCallback(() => {
      focused.current = true;
      markRead();
      return () => {
        focused.current = false;
      };
    }, [markRead])
  );

  // Mark incoming messages as read while the screen is open.
  useEffect(() => {
    if (newestIncoming && focused.current) markRead();
  }, [markRead, newestIncoming]);

  const setPages = (updater: (old: InfiniteData<MessagesPage> | undefined) => InfiniteData<MessagesPage> | undefined) =>
    queryClient.setQueryData<InfiniteData<MessagesPage>>(keys.messages(conversationId), updater);

  const send = async (body: string, retryOf?: Message) => {
    const text = body.trim();
    if (!text || !user) return;
    const clientId = retryOf?.clientId ?? newClientId();
    const optimistic: Message = {
      id: retryOf?.id ?? clientId,
      clientId,
      conversationId,
      senderId: user.id,
      body: text,
      createdAt: new Date().toISOString(),
      status: "sending"
    };
    setPages((old) => upsertMessage(old, optimistic));
    if (!retryOf) setDraft("");
    try {
      const saved = await chatApi.send(conversationId, text, clientId);
      setPages((old) => upsertMessage(old, { ...saved, clientId }));
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
    } catch (error) {
      setPages((old) =>
        old
          ? {
              ...old,
              pages: old.pages.map((p) => ({ ...p, messages: p.messages.map((m) => (m.clientId === clientId ? { ...m, status: "failed" as const } : m)) }))
            }
          : old
      );
      toast(errorMessage(error, "Message non envoyé."), "error");
    }
  };

  const clear = async () => {
    const ok = await confirm({
      title: "Supprimer la conversation ?",
      message: "L'historique sera effacé uniquement de ton côté. Le match est conservé.",
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (!ok) return;
    try {
      await chatApi.clear(conversationId);
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
      queryClient.removeQueries({ queryKey: keys.messages(conversationId) });
      navigation.goBack();
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  const unmatch = async () => {
    if (!conversation.data) return;
    const ok = await confirm({
      title: `Annuler le match avec ${other?.firstName ?? "cette personne"} ?`,
      message: "La conversation sera supprimée pour vous deux et vous ne vous reverrez plus dans Découvrir.",
      confirmLabel: "Annuler le match",
      destructive: true
    });
    if (!ok) return;
    try {
      await discoveryApi.unmatch(conversation.data.matchId);
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
      navigation.goBack();
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  if (conversation.isError || messages.isError) {
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: colors.background }}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <ErrorState
          message={errorMessage(conversation.error ?? messages.error)}
          onRetry={() => void Promise.all([conversation.refetch(), messages.refetch()])}
        />
      </SafeAreaView>
    );
  }

  // The newest of my messages that the other person has read.
  const lastMineIndex = items.findIndex((m) => m.senderId === user?.id && !m.status);

  return (
    <SafeAreaView edges={["top", "left", "right", "bottom"]} style={{ flex: 1, backgroundColor: colors.background }}>
      <View
        style={{
          flexDirection: "row",
          alignItems: "center",
          gap: spacing.xs,
          paddingHorizontal: spacing.sm,
          paddingVertical: spacing.xs,
          borderBottomWidth: 1,
          borderBottomColor: colors.border
        }}
      >
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Voir le profil de ${other?.firstName ?? ""}`}
          disabled={!other}
          onPress={() => other && navigation.navigate("ProfileDetail", { userId: other.id, source: "match" })}
          style={{ flex: 1, flexDirection: "row", alignItems: "center", gap: spacing.sm }}
        >
          <Avatar uri={other?.photo?.url} name={other?.firstName ?? "?"} size={40} />
          <View>
            <Text variant="bodyStrong">{other?.firstName ?? " "}</Text>
            {other ? (
              <Text variant="caption" tone="subtle">
                {other.age} ans{other.isDemo ? " · profil démo" : ""}
              </Text>
            ) : null}
          </View>
        </Pressable>
        <IconButton icon="ellipsis-vertical" label="Options de la conversation" onPress={() => setMenu(true)} />
      </View>

      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {messages.isPending ? (
          <LoadingState />
        ) : (
          <FlatList
            data={items}
            inverted={items.length > 0}
            keyExtractor={(m) => m.clientId ?? m.id}
            contentContainerStyle={{ padding: spacing.md, gap: 4, flexGrow: 1 }}
            onEndReached={() => messages.hasNextPage && !messages.isFetchingNextPage && void messages.fetchNextPage()}
            onEndReachedThreshold={0.3}
            ListFooterComponent={messages.isFetchingNextPage ? <ActivityIndicator color={colors.primary} style={{ margin: spacing.md }} /> : null}
            ListEmptyComponent={
              <View style={{ flex: 1, alignItems: "center", justifyContent: "center", gap: spacing.md, padding: spacing.lg }}>
                <Avatar uri={other?.photo?.url} name={other?.firstName ?? "?"} size={96} ring />
                <Text variant="heading" center>
                  Vous avez matché !
                </Text>
                <Text tone="muted" center>
                  Lance la conversation avec {other?.firstName ?? "ton match"}. Une question simple suffit.
                </Text>
                <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8, justifyContent: "center" }}>
                  {ICEBREAKERS.map((text) => (
                    <Chip key={text} label={text} onPress={() => setDraft(text)} />
                  ))}
                </View>
              </View>
            }
            renderItem={({ item, index }) => {
              const mine = item.senderId === user?.id;
              const older = items[index + 1];
              const showDay = !older || !isSameDay(older.createdAt, item.createdAt);
              const read =
                mine && index === lastMineIndex && otherLastReadAt !== null && new Date(otherLastReadAt).getTime() >= new Date(item.createdAt).getTime();
              return (
                <View>
                  {showDay ? (
                    <Text variant="caption" tone="subtle" center style={{ marginVertical: spacing.sm }}>
                      {formatDay(item.createdAt)}
                    </Text>
                  ) : null}
                  <Pressable
                    disabled={item.status !== "failed"}
                    onPress={() => void send(item.body, item)}
                    accessibilityLabel={`${mine ? "Toi" : (other?.firstName ?? "")} à ${formatClock(item.createdAt)} : ${item.body}${item.status === "failed" ? ". Échec, touche pour réessayer" : ""}`}
                    style={{
                      alignSelf: mine ? "flex-end" : "flex-start",
                      maxWidth: "80%",
                      backgroundColor: mine ? colors.primary : colors.surface,
                      borderWidth: mine ? 0 : 1,
                      borderColor: colors.border,
                      borderRadius: radii.lg,
                      borderBottomRightRadius: mine ? 6 : radii.lg,
                      borderBottomLeftRadius: mine ? radii.lg : 6,
                      paddingHorizontal: spacing.md,
                      paddingVertical: spacing.xs + 2,
                      opacity: item.status === "sending" ? 0.7 : 1
                    }}
                  >
                    <Text style={{ color: mine ? colors.onPrimary : colors.text }}>{item.body}</Text>
                    <Text variant="caption" style={{ color: mine ? colors.onPrimary : colors.textSubtle, opacity: 0.8, alignSelf: "flex-end", marginTop: 2 }}>
                      {item.status === "failed" ? "Échec · réessayer" : item.status === "sending" ? "Envoi…" : formatClock(item.createdAt)}
                    </Text>
                  </Pressable>
                  {mine && index === lastMineIndex ? (
                    <Text variant="caption" tone="subtle" style={{ alignSelf: "flex-end", marginTop: 2, marginRight: 4 }}>
                      {read ? "Lu" : "Envoyé"}
                    </Text>
                  ) : null}
                </View>
              );
            }}
          />
        )}

        <View
          style={{
            flexDirection: "row",
            alignItems: "flex-end",
            gap: spacing.xs,
            padding: spacing.sm,
            borderTopWidth: 1,
            borderTopColor: colors.border,
            backgroundColor: colors.background
          }}
        >
          <TextInput
            testID="chat-input"
            accessibilityLabel="Écrire un message"
            value={draft}
            onChangeText={setDraft}
            placeholder="Écris un message…"
            placeholderTextColor={colors.textSubtle}
            multiline
            maxLength={2000}
            style={[
              type.body,
              {
                flex: 1,
                maxHeight: 120,
                minHeight: 44,
                color: colors.text,
                backgroundColor: colors.surface,
                borderRadius: radii.lg,
                borderWidth: 1,
                borderColor: colors.border,
                paddingHorizontal: spacing.md,
                paddingTop: 11,
                paddingBottom: 11
              }
            ]}
          />
          <IconButton
            testID="chat-send"
            icon="arrow-up"
            label="Envoyer"
            size={44}
            color={colors.onPrimary}
            background={colors.primary}
            disabled={!draft.trim()}
            onPress={() => void send(draft)}
          />
        </View>
      </KeyboardAvoidingView>

      <ActionSheet
        visible={menu}
        title={other?.firstName}
        onClose={() => setMenu(false)}
        actions={[
          ...(other
            ? [
                {
                  label: "Voir le profil",
                  icon: "person-outline" as const,
                  onPress: () => navigation.navigate("ProfileDetail", { userId: other.id, source: "match" })
                }
              ]
            : []),
          { label: "Supprimer la conversation", icon: "trash-outline", onPress: () => void clear() },
          { label: "Annuler le match", icon: "heart-dislike-outline", destructive: true, onPress: () => void unmatch() },
          ...(other
            ? [
                {
                  label: `Bloquer ${other.firstName}`,
                  icon: "hand-left-outline" as const,
                  destructive: true,
                  onPress: () => void safety.block(other.id, other.firstName)
                },
                {
                  label: `Signaler ${other.firstName}`,
                  icon: "flag-outline" as const,
                  destructive: true,
                  onPress: () => safety.report(other.id, other.firstName)
                }
              ]
            : [])
        ]}
      />
      {dialog}
      {safety.element}
    </SafeAreaView>
  );
}
