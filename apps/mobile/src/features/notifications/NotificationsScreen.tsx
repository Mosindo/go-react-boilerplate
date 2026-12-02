import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import React, { useEffect } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { notificationsApi } from "../../api/lueur";
import type { AppNotification } from "../../api/types";
import { relativeTime } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { keys } from "../../state/queryClient";
import { useNotifications } from "../../state/queries";
import { radii, spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

export function NotificationsScreen({ navigation }: AppScreenProps<"Notifications">) {
  const { colors } = useTheme();
  const qc = useQueryClient();
  const query = useNotifications();
  const items = query.data?.pages.flatMap((p) => p.notifications) ?? [];
  const hasUnread = items.some((n) => !n.readAt);

  // Opening the screen acknowledges everything (the list keeps showing what was new).
  useEffect(() => {
    if (!hasUnread) return;
    notificationsApi
      .markAllRead()
      .then(() => qc.invalidateQueries({ queryKey: keys.badges }))
      .catch(() => undefined);
  }, [hasUnread, qc]);

  const open = (n: AppNotification) => {
    if (n.data.conversationId) navigation.navigate("Chat", { conversationId: n.data.conversationId });
  };

  return (
    <Screen testID="notifications-screen">
      <Header title="Notifications" onBack={navigation.goBack} />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState onAction={() => void query.refetch()} />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          contentContainerStyle={items.length === 0 ? styles.grow : styles.list}
          refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
          ListEmptyComponent={<EmptyState icon="notifications-outline" title="Rien de neuf" message="Vos nouveaux matchs apparaîtront ici." />}
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`${item.title}. ${item.body}`}
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, { backgroundColor: item.readAt ? "transparent" : colors.primarySoft }, pressed ? { opacity: 0.8 } : null]}
            >
              <View style={[styles.icon, { backgroundColor: colors.surface }]}>
                <Ionicons name={item.type === "match" ? "heart" : "notifications"} size={20} color={colors.primary} />
              </View>
              <View style={styles.copy}>
                <Text weight="600">{item.title}</Text>
                <Text tone="muted">{item.body}</Text>
                <Text variant="caption" tone="subtle">
                  {relativeTime(item.createdAt)}
                </Text>
              </View>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  grow: { flexGrow: 1 },
  list: { gap: spacing.xs, paddingBottom: spacing.xl },
  row: { flexDirection: "row", gap: spacing.sm, padding: spacing.sm, borderRadius: radii.md, alignItems: "flex-start" },
  icon: { width: 40, height: 40, borderRadius: 20, alignItems: "center", justifyContent: "center" },
  copy: { flex: 1, gap: 2 }
});
