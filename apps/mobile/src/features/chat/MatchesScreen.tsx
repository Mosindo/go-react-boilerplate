import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Conversation } from "../../api/types";
import { useAuth } from "../../hooks/useAuth";
import { useConversations } from "../../hooks/queries";
import { useRealtime } from "../../hooks/useRealtime";
import { formatRelative } from "../../lib/format";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, CountBadge, EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

export function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const { colors, spacing } = useTheme();
  const { user } = useAuth();
  const { connected } = useRealtime();
  const query = useConversations(!connected);
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.conversations) ?? [], [query.data]);
  const fresh = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);
  const open = (c: Conversation) => navigation.navigate("Conversation", { conversationId: c.id });

  if (query.isPending) {
    return (
      <Screen>
        <Header title="Matchs" large />
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen>
        <Header title="Matchs" large />
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen>
      <Header title="Matchs" large />
      {all.length === 0 ? (
        <EmptyState
          icon="heart-outline"
          title="Pas encore de match"
          message="Quand un like est réciproque, la conversation apparaît ici."
          actionLabel="Découvrir des profils"
          onAction={() => navigation.navigate("Discover")}
        />
      ) : (
        <FlatList
          data={threads}
          keyExtractor={(c) => c.id}
          refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
          onEndReachedThreshold={0.4}
          ListHeaderComponent={
            fresh.length > 0 ? (
              <View style={{ gap: spacing.sm, marginBottom: spacing.lg }}>
                <Text variant="overline" tone="subtle">
                  Nouveaux matchs
                </Text>
                <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: spacing.md }}>
                  {fresh.map((c) => (
                    <Pressable
                      key={c.id}
                      testID="new-match"
                      accessibilityRole="button"
                      accessibilityLabel={`Écrire à ${c.user.firstName}`}
                      onPress={() => open(c)}
                      style={{ alignItems: "center", gap: 6, width: 76 }}
                    >
                      <Avatar uri={c.user.photo?.url} name={c.user.firstName} size={72} ring />
                      <Text variant="label" numberOfLines={1}>
                        {c.user.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
                {threads.length > 0 ? (
                  <Text variant="overline" tone="subtle" style={{ marginTop: spacing.sm }}>
                    Messages
                  </Text>
                ) : null}
              </View>
            ) : (
              <Text variant="overline" tone="subtle" style={{ marginBottom: spacing.sm }}>
                Messages
              </Text>
            )
          }
          ListEmptyComponent={
            <Text tone="muted" style={{ marginTop: spacing.md }}>
              Lance la conversation avec tes nouveaux matchs !
            </Text>
          }
          renderItem={({ item }) => {
            const mine = item.lastMessage?.senderId === user?.id;
            const unread = item.unreadCount > 0;
            return (
              <Pressable
                testID="conversation-row"
                accessibilityRole="button"
                accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
                onPress={() => open(item)}
                style={({ pressed }) => ({
                  flexDirection: "row",
                  alignItems: "center",
                  gap: spacing.md,
                  paddingVertical: spacing.sm,
                  opacity: pressed ? 0.7 : 1
                })}
              >
                <Avatar uri={item.user.photo?.url} name={item.user.firstName} size={58} />
                <View style={{ flex: 1, gap: 2 }}>
                  <View style={{ flexDirection: "row", justifyContent: "space-between", gap: spacing.xs }}>
                    <Text variant="bodyStrong" numberOfLines={1} style={{ flex: 1 }}>
                      {item.user.firstName}
                    </Text>
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {item.lastMessage ? formatRelative(item.lastMessage.createdAt) : ""}
                    </Text>
                  </View>
                  <View style={{ flexDirection: "row", alignItems: "center", gap: spacing.xs }}>
                    <Text tone={unread ? "default" : "muted"} numberOfLines={1} style={{ flex: 1, fontWeight: unread ? "600" : "400" }}>
                      {mine ? "Toi : " : ""}
                      {item.lastMessage?.body}
                    </Text>
                    <CountBadge count={item.unreadCount} />
                  </View>
                </View>
              </Pressable>
            );
          }}
        />
      )}
    </Screen>
  );
}
