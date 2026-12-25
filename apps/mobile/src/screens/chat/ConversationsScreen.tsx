import { useNavigation } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import type { Conversation } from "../../api/types";
import { keys } from "../../hooks/queryClient";
import { useConversations } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import { useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, LoadingState, Screen, Text, TopBar, confirm, showToast } from "../../ui";
import { formatListTime } from "../../utils/format";

export default function ConversationsScreen() {
  const navigation = useNavigation();
  const client = useQueryClient();
  const { me } = useAuth();
  const { colors, spacing } = useTheme();
  const query = useConversations();
  const all = query.data?.pages.flatMap((p) => p.items) ?? [];
  const newMatches = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);

  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

  const hide = async (c: Conversation) => {
    if (
      !(await confirm(
        "Supprimer la conversation ?",
        `L'historique sera effacé pour vous uniquement. ${c.peer.firstName} n'est pas prévenu·e.`,
        "Supprimer",
        true
      ))
    ) {
      return;
    }
    try {
      await chatApi.hide(c.id);
      // The deleted history stays gone for this user: drop the cached thread.
      client.removeQueries({ queryKey: keys.messages(c.id) });
      void client.invalidateQueries({ queryKey: keys.conversations });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const renderThread = ({ item }: { item: Conversation }) => {
    const mine = item.lastMessage?.senderId === me?.id;
    const unread = item.unreadCount > 0;
    return (
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
        accessibilityHint="Appui long pour supprimer"
        onPress={() => open(item)}
        onLongPress={() => hide(item)}
        style={({ pressed }) => [styles.thread, { backgroundColor: pressed ? colors.surfaceAlt : "transparent" }]}
        testID={`conversation-${item.id}`}
      >
        <Avatar uri={item.peer.photoUrl} name={item.peer.firstName} size={56} />
        <View style={styles.threadText}>
          <View style={styles.threadTop}>
            <Text weight={unread ? "bold" : "semibold"} numberOfLines={1} style={styles.flex}>
              {item.peer.firstName}
            </Text>
            {item.lastMessage ? (
              <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                {formatListTime(item.lastMessage.createdAt)}
              </Text>
            ) : null}
          </View>
          <View style={styles.threadTop}>
            <Text
              variant="label"
              tone={unread ? "default" : "muted"}
              weight={unread ? "semibold" : "regular"}
              numberOfLines={1}
              style={styles.flex}
            >
              {mine ? "Vous : " : ""}
              {item.lastMessage?.body}
            </Text>
            {unread ? (
              <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                <Text variant="caption" weight="bold" tone="onPrimary">
                  {item.unreadCount > 99 ? "99+" : item.unreadCount}
                </Text>
              </View>
            ) : null}
          </View>
        </View>
      </Pressable>
    );
  };

  return (
    <Screen testID="conversations-screen">
      <TopBar title="Messages" large />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError && !query.data ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : (
        <FlatList
          data={threads}
          keyExtractor={(c) => c.id}
          renderItem={renderThread}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
          onEndReachedThreshold={0.5}
          refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => query.refetch()} tintColor={colors.primary} />}
          contentContainerStyle={all.length === 0 ? styles.flexGrow : { paddingBottom: spacing.xl }}
          ListHeaderComponent={
            newMatches.length ? (
              <View style={{ gap: spacing.sm, marginBottom: spacing.md }}>
                <Text variant="heading">Nouveaux matchs</Text>
                <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: spacing.md }}>
                  {newMatches.map((c) => (
                    <Pressable
                      key={c.id}
                      onPress={() => open(c)}
                      accessibilityRole="button"
                      accessibilityLabel={`Nouveau match avec ${c.peer.firstName}`}
                      style={styles.newMatch}
                      testID={`new-match-${c.id}`}
                    >
                      <Avatar uri={c.peer.photoUrl} name={c.peer.firstName} size={72} ring />
                      <Text variant="label" weight="medium" numberOfLines={1}>
                        {c.peer.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
                {threads.length ? <Text variant="heading">Conversations</Text> : null}
              </View>
            ) : null
          }
          ListEmptyComponent={
            all.length === 0 ? (
              <EmptyState
                icon="chatbubbles-outline"
                title="Aucun match pour l'instant"
                message="Likez des profils dans Découvrir : quand c'est réciproque, la conversation apparaît ici."
                actionLabel="Découvrir des profils"
                onAction={() => navigation.navigate("Tabs", { screen: "Discover" })}
              />
            ) : (
              <Text tone="muted" align="center" style={{ marginTop: spacing.lg }}>
                Brisez la glace avec vos nouveaux matchs !
              </Text>
            )
          }
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  flexGrow: { flexGrow: 1 },
  thread: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 10, paddingHorizontal: 4, borderRadius: 14 },
  threadText: { flex: 1, gap: 2 },
  threadTop: { flexDirection: "row", alignItems: "center", gap: 8 },
  badge: { minWidth: 22, height: 22, borderRadius: 11, alignItems: "center", justifyContent: "center", paddingHorizontal: 6 },
  newMatch: { alignItems: "center", gap: 6, width: 80 }
});
