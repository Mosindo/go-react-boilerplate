import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useAuth } from "../../hooks/useAuth";
import { useConversations } from "../../hooks/queries";
import type { Conversation } from "../../api/types";
import { errorMessage } from "../../api/client";
import type { TabScreenProps } from "../../navigation/types";
import { colors, radii, spacing } from "../../theme/tokens";
import { Avatar, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../ui";
import { formatRelative } from "../../utils/format";

export default function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const { user } = useAuth();
  const query = useConversations();
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.conversations) ?? [], [query.data]);
  const fresh = all.filter((c) => !c.lastMessage);
  const ongoing = all.filter((c) => c.lastMessage);
  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

  if (query.isLoading) {
    return (
      <Screen title="Matchs">
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError && all.length === 0) {
    return (
      <Screen title="Matchs">
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      </Screen>
    );
  }
  if (all.length === 0) {
    return (
      <Screen title="Matchs" testID="matches-screen">
        <EmptyState
          icon="heart-half-outline"
          title="Pas encore de match"
          message="Quand l'intérêt est réciproque, la conversation s'ouvre ici."
          actionLabel="Découvrir des profils"
          onAction={() => navigation.navigate("Discover")}
          testID="matches-empty"
        />
      </Screen>
    );
  }

  return (
    <Screen title="Matchs" testID="matches-screen">
      <FlatList
        data={ongoing}
        keyExtractor={(c) => c.id}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => query.refetch()} tintColor={colors.accent} />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
        onEndReachedThreshold={0.4}
        contentContainerStyle={styles.list}
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View style={styles.freshWrap}>
              <Text variant="micro" tone="subtle">
                NOUVEAUX MATCHS
              </Text>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.fresh}>
                {fresh.map((c) => (
                  <Pressable
                    key={c.id}
                    onPress={() => open(c)}
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${c.user.firstName}`}
                    style={styles.freshItem}
                    testID={`new-match-${c.user.userId}`}
                  >
                    <Avatar url={c.user.photoUrl} name={c.user.firstName} size={68} ring />
                    <Text variant="caption" numberOfLines={1}>
                      {c.user.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
              {ongoing.length > 0 ? (
                <Text variant="micro" tone="subtle">
                  MESSAGES
                </Text>
              ) : null}
            </View>
          ) : null
        }
        renderItem={({ item }) => {
          const unread = item.unreadCount > 0;
          const mine = item.lastMessage?.senderId === user?.id;
          return (
            <Pressable
              onPress={() => open(item)}
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
              testID={`conversation-${item.user.userId}`}
            >
              <Avatar url={item.user.photoUrl} name={item.user.firstName} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text variant="label" style={styles.flex} numberOfLines={1}>
                    {item.user.firstName}
                  </Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone={unread ? "accent" : "subtle"}>
                      {formatRelative(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text
                    tone={unread ? "default" : "muted"}
                    numberOfLines={1}
                    style={[styles.flex, unread ? styles.bold : null]}
                  >
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.body}
                  </Text>
                  {unread ? (
                    <View style={styles.badge}>
                      <Text variant="micro" tone="inverse">
                        {item.unreadCount > 9 ? "9+" : item.unreadCount}
                      </Text>
                    </View>
                  ) : null}
                </View>
              </View>
            </Pressable>
          );
        }}
        ListEmptyComponent={
          <Text tone="muted" center style={styles.hint}>
            Touchez un nouveau match pour lancer la conversation.
          </Text>
        }
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: spacing.xxl },
  freshWrap: { gap: spacing.sm, paddingHorizontal: spacing.lg, paddingBottom: spacing.sm },
  fresh: { gap: spacing.md, paddingVertical: spacing.xs },
  freshItem: { alignItems: "center", gap: 6, width: 72 },
  row: {
    flexDirection: "row",
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    alignItems: "center"
  },
  pressed: { backgroundColor: colors.surface },
  rowText: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  flex: { flex: 1 },
  bold: { fontWeight: "600" },
  badge: {
    minWidth: 20,
    height: 20,
    borderRadius: radii.pill,
    backgroundColor: colors.accent,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5
  },
  hint: { padding: spacing.xl }
});
