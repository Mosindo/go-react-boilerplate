import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { formatRelative } from "../../lib/format";
import { useAppNavigation } from "../../navigation/hooks";
import { useNotifications } from "../../state/hooks";
import { queryClient, queryKeys } from "../../state/queryClient";
import { spacing, useTheme } from "../../theme";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../ui";

export default function NotificationsScreen() {
  const navigation = useAppNavigation();
  const { colors } = useTheme();
  const query = useNotifications();
  const items = query.data?.pages.flatMap((p) => p.notifications) ?? [];
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  async function open(n: AppNotification) {
    if (!n.isRead) {
      void notificationsApi.markRead(n.id).then(() => queryClient.invalidateQueries({ queryKey: queryKeys.notifications }));
    }
    if (n.conversationId) {
      navigation.navigate("Chat", { conversationId: n.conversationId });
    }
  }

  return (
    <Screen contentStyle={styles.noPad} testID="notifications-screen">
      <View style={styles.header}>
        <Text variant="title">Activité</Text>
        {unread > 0 ? (
          <Button
            label="Tout marquer comme lu"
            onPress={async () => {
              await notificationsApi.markAllRead();
              void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
            }}
            size="sm"
            testID="notifications-read-all"
            variant="ghost"
          />
        ) : null}
      </View>
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState onRetry={() => query.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          icon="notifications-outline"
          message="Vos nouveaux matchs et messages apparaîtront ici."
          title="Rien de neuf pour lâinstant"
        />
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={items}
          keyExtractor={(n) => n.id}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) {
              void query.fetchNextPage();
            }
          }}
          refreshControl={
            <RefreshControl onRefresh={() => query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />
          }
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              onPress={() => open(item)}
              style={({ pressed }) => [
                styles.row,
                { backgroundColor: pressed ? colors.surfaceAlt : item.isRead ? "transparent" : colors.primarySoft }
              ]}
              testID={`notification-${item.type}`}
            >
              <Avatar size={48} uri={item.actor?.photoUrl} />
              <View style={styles.flex}>
                <Text variant={item.isRead ? "body" : "label"}>{item.body}</Text>
                <Text tone="subtle" variant="caption">
                  {formatRelative(item.createdAt)}
                </Text>
              </View>
              {!item.isRead ? <View style={[styles.dot, { backgroundColor: colors.primary }]} /> : null}
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  noPad: { paddingHorizontal: 0 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingHorizontal: spacing.lg },
  list: { paddingBottom: spacing.xl },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm
  },
  flex: { flex: 1, gap: 2 },
  dot: { width: 10, height: 10, borderRadius: 5 }
});
