import React, { memo, useCallback, useState } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { hideConversation } from "../../api/chat";
import type { ConversationSummary } from "../../api/types";
import { queryKeys } from "../../hooks/queryClient";
import { useConversations } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Dialog, EmptyState, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { shortTimestamp } from "../../utils/format";

type RowProps = {
  conversation: ConversationSummary;
  index: number;
  myUserId: string;
  onOpen: (conversation: ConversationSummary) => void;
  onLongPress: (conversation: ConversationSummary) => void;
};

const ConversationRow = memo(function ConversationRow({ conversation, index, myUserId, onOpen, onLongPress }: RowProps) {
  const theme = useTheme();
  const unread = conversation.unreadCount > 0;
  const last = conversation.lastMessage;
  const preview = last ? `${last.senderId === myUserId ? "Vous : " : ""}${last.body}` : "Nouveau match, dites bonjour !";
  return (
    <Pressable
      accessibilityHint="Appui long pour plus d'options"
      accessibilityLabel={`Conversation avec ${conversation.user.firstName}${unread ? `, ${conversation.unreadCount} non lus` : ""}`}
      accessibilityRole="button"
      delayLongPress={350}
      onLongPress={() => onLongPress(conversation)}
      onPress={() => onOpen(conversation)}
      style={({ pressed }) => [styles.row, { backgroundColor: pressed ? theme.colors.surfaceMuted : "transparent", borderRadius: theme.radii.md }]}
      testID={`chats-item-${index}`}
    >
      <Avatar name={conversation.user.firstName} ring={unread} size={56} uri={conversation.user.photoUrl} />
      <View style={styles.rowBody}>
        <View style={styles.rowTop}>
          <Text numberOfLines={1} style={styles.flex} variant="bodyStrong">
            {conversation.user.firstName}
          </Text>
          <Text color="textSubtle" variant="caption">
            {shortTimestamp(last?.createdAt ?? conversation.matchedAt)}
          </Text>
        </View>
        <View style={styles.rowTop}>
          <Text color={unread ? "text" : "textMuted"} numberOfLines={1} style={styles.flex} variant={unread ? "label" : "caption"}>
            {preview}
          </Text>
          {unread ? (
            <View style={[styles.badge, { backgroundColor: theme.colors.accent }]}>
              <Text style={{ color: theme.colors.onAccent }} variant="caption">
                {conversation.unreadCount > 99 ? "99+" : conversation.unreadCount}
              </Text>
            </View>
          ) : null}
        </View>
      </View>
    </Pressable>
  );
});

export default function ChatsScreen({ navigation }: TabScreenProps<"Chats">) {
  const theme = useTheme();
  const { me } = useAuth();
  const client = useQueryClient();
  const query = useConversations();
  const [selected, setSelected] = useState<ConversationSummary | null>(null);
  const all = query.data?.pages.flatMap((page) => page.items) ?? [];
  const newMatches = all.filter((conversation) => !conversation.lastMessage);
  const conversations = all.filter((conversation) => conversation.lastMessage);

  const open = useCallback(
    (conversation: ConversationSummary) =>
      navigation.navigate("Conversation", {
        conversationId: conversation.id,
        matchId: conversation.matchId,
        user: conversation.user
      }),
    [navigation]
  );

  const hide = useMutation({
    mutationFn: (conversationId: string) => hideConversation(conversationId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      showToast("Conversation masquée", "success");
      setSelected(null);
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const header =
    newMatches.length > 0 ? (
      <View style={styles.matches}>
        <Text color="accent" variant="eyebrow">
          Nouveaux matchs
        </Text>
        <ScrollView contentContainerStyle={styles.matchRow} horizontal showsHorizontalScrollIndicator={false}>
          {newMatches.map((conversation, index) => (
            <Pressable
              accessibilityLabel={`Écrire à ${conversation.user.firstName}`}
              accessibilityRole="button"
              key={conversation.id}
              onPress={() => open(conversation)}
              style={styles.match}
              testID={`new-match-${index}`}
            >
              <Avatar name={conversation.user.firstName} ring size={68} uri={conversation.user.photoUrl} />
              <Text numberOfLines={1} variant="caption">
                {conversation.user.firstName}
              </Text>
            </Pressable>
          ))}
        </ScrollView>
        {conversations.length > 0 ? (
          <Text color="accent" variant="eyebrow">
            Messages
          </Text>
        ) : null}
      </View>
    ) : null;

  return (
    <Screen testID="chats-screen">
      <Text variant="title">Messages</Text>
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          contentContainerStyle={all.length === 0 ? styles.emptyContainer : styles.list}
          data={conversations}
          keyExtractor={(item) => item.id}
          ListEmptyComponent={
            newMatches.length === 0 ? (
              <EmptyState
                icon="chatbubbles-outline"
                message="Quand un like sera réciproque, vous pourrez discuter ici."
                title="Aucune conversation"
              />
            ) : (
              <Text color="textMuted" style={{ marginTop: theme.spacing.md }}>
                Touchez un match pour envoyer le premier message.
              </Text>
            )
          }
          ListFooterComponent={query.isFetchingNextPage ? <LoadingState /> : null}
          ListHeaderComponent={header}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
          }}
          onEndReachedThreshold={0.5}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} />}
          renderItem={({ item, index }) => (
            <ConversationRow
              conversation={item}
              index={index}
              myUserId={me?.id ?? ""}
              onLongPress={setSelected}
              onOpen={open}
            />
          )}
        />
      )}
      <Dialog onClose={() => setSelected(null)} title={selected ? selected.user.firstName : ""} visible={selected !== null}>
        {selected ? (
          <View style={styles.menu}>
            <Button
              icon="person-outline"
              label="Voir le profil"
              onPress={() => {
                const target = selected;
                setSelected(null);
                navigation.navigate("ProfileDetail", { userId: target.user.userId, source: "chat" });
              }}
              variant="secondary"
            />
            <Button
              icon="eye-off-outline"
              label="Masquer la conversation"
              loading={hide.isPending}
              onPress={() => hide.mutate(selected.id)}
              variant="secondary"
            />
            <Text color="textMuted" variant="caption">
              Masquer ne concerne que vous : la conversation réapparaîtra si un nouveau message arrive.
            </Text>
          </View>
        ) : null}
      </Dialog>
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: 24 },
  emptyContainer: { flexGrow: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 10, paddingHorizontal: 6 },
  rowBody: { flex: 1, gap: 4 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: 8 },
  flex: { flex: 1 },
  badge: { minWidth: 22, height: 22, borderRadius: 11, alignItems: "center", justifyContent: "center", paddingHorizontal: 6 },
  matches: { gap: 12, marginBottom: 8 },
  matchRow: { gap: 14, paddingVertical: 4 },
  match: { alignItems: "center", gap: 6, width: 76 },
  menu: { gap: 10 }
});
