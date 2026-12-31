import { Ionicons } from "@expo/vector-icons";
import { useNavigation } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { PushCard } from "../../components/PushCard";
import { keys } from "../../hooks/queryClient";
import { useMarkNotificationRead, useNotifications } from "../../hooks/queries";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, TopBar, showToast } from "../../ui";
import { formatRelative } from "../../utils/format";

export default function NotificationsScreen() {
  const navigation = useNavigation();
  const client = useQueryClient();
  const { colors, radii, spacing } = useTheme();
  const query = useNotifications();
  const markRead = useMarkNotificationRead();
  const items = query.data?.pages.flatMap((p) => p.items) ?? [];

  const open = (n: AppNotification) => {
    if (!n.isRead) markRead.mutate(n.id);
    if (n.type === "match.new" && n.data.conversationId) {
      navigation.navigate("Chat", { conversationId: n.data.conversationId });
    } else if (n.type === "like.received") {
      navigation.navigate("Tabs", { screen: "Likes" });
    }
  };

  const readAll = async () => {
    try {
      await notificationsApi.markAllRead();
      void client.invalidateQueries({ queryKey: keys.notifications });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen testID="notifications-screen">
      <TopBar
        back
        title="Notifications"
        right={
          items.some((n) => !n.isRead) ? (
            <IconButton icon="checkmark-done-outline" label="Tout marquer comme lu" onPress={readAll} testID="notifications-read-all" />
          ) : null
        }
      />
      <PushCard />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError && !query.data ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          contentContainerStyle={items.length ? { gap: spacing.xs, paddingBottom: spacing.xl } : styles.grow}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
          refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => query.refetch()} tintColor={colors.primary} />}
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
              onPress={() => open(item)}
              style={({ pressed }) => [
                styles.row,
                { borderRadius: radii.md, backgroundColor: pressed ? colors.surfaceAlt : item.isRead ? "transparent" : colors.primarySoft }
              ]}
              testID={`notification-${item.id}`}
            >
              <View style={[styles.icon, { backgroundColor: item.type === "match.new" ? colors.primary : colors.accent }]}>
                <Ionicons name={item.type === "match.new" ? "heart" : "sparkles"} size={18} color={colors.onPrimary} />
              </View>
              <View style={styles.text}>
                <Text weight={item.isRead ? "medium" : "bold"}>{item.title}</Text>
                <Text variant="label" tone="muted">
                  {item.body}
                </Text>
                <Text variant="caption" tone="subtle">
                  {formatRelative(item.createdAt)}
                </Text>
              </View>
            </Pressable>
          )}
          ListEmptyComponent={
            <EmptyState icon="notifications-outline" title="Rien de neuf" message="Vos matchs et likes apparaîtront ici." />
          }
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  grow: { flexGrow: 1 },
  row: { flexDirection: "row", gap: 12, padding: 12, alignItems: "flex-start" },
  icon: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
  text: { flex: 1, gap: 2 }
});
