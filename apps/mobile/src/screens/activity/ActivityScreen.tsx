import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { markAllNotificationsRead, markNotificationRead } from "../../api/notifications";
import { queryKeys } from "../../api/queryKeys";
import type { Notification, NotificationsPage } from "../../api/types";
import { useNotifications } from "../../hooks/useNotifications";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Loading, Screen, Text } from "../../shared/ui";
import { formatListTime } from "../../utils/format";

export default function ActivityScreen({ navigation }: TabScreenProps<"Activity">) {
  const { colors, spacing, radii } = useTheme();
  const queryClient = useQueryClient();
  const notificationsQuery = useNotifications();

  const markOne = useMutation({
    mutationFn: (id: string) => markNotificationRead(id),
    onSuccess: (updated) => {
      queryClient.setQueryData<NotificationsPage>(queryKeys.notifications, (page) =>
        page
          ? {
              unreadCount: Math.max(0, page.unreadCount - 1),
              notifications: page.notifications.map((item) => (item.id === updated.id ? updated : item))
            }
          : page
      );
    }
  });

  const markAll = useMutation({
    mutationFn: markAllNotificationsRead,
    onSuccess: () => {
      queryClient.setQueryData<NotificationsPage>(queryKeys.notifications, (page) =>
        page ? { unreadCount: 0, notifications: page.notifications.map((item) => ({ ...item, isRead: true })) } : page
      );
    }
  });

  function open(notification: Notification) {
    if (!notification.isRead) {
      markOne.mutate(notification.id);
    }
    if (notification.data.matchId) {
      navigation.navigate("Conversation", { matchId: notification.data.matchId });
    }
  }

  if (notificationsQuery.isPending) {
    return (
      <Screen testID="notifications-screen">
        <Loading />
      </Screen>
    );
  }
  if (notificationsQuery.isError) {
    return (
      <Screen testID="notifications-screen">
        <ErrorState message={errorMessage(notificationsQuery.error)} onRetry={() => void notificationsQuery.refetch()} />
      </Screen>
    );
  }

  const { notifications, unreadCount } = notificationsQuery.data;

  return (
    <Screen testID="notifications-screen" contentStyle={{ paddingHorizontal: 0, paddingBottom: 0 }}>
      <View style={[styles.header, { paddingHorizontal: spacing.xl, paddingVertical: spacing.sm }]}>
        <Text variant="title">Activity</Text>
        {unreadCount > 0 ? (
          <Button label="Mark all read" variant="ghost" compact loading={markAll.isPending} onPress={() => markAll.mutate()} testID="notifications-read-all" />
        ) : null}
      </View>
      <FlatList
        data={notifications}
        keyExtractor={(item) => item.id}
        refreshControl={<RefreshControl refreshing={notificationsQuery.isRefetching} onRefresh={() => void notificationsQuery.refetch()} tintColor={colors.accent} />}
        contentContainerStyle={{ paddingHorizontal: spacing.xl, paddingBottom: spacing.xxl, flexGrow: 1, gap: spacing.sm }}
        ListEmptyComponent={
          <EmptyState glyph="☆" title="All quiet for now" message="New matches and messages will show up here." />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Unread"}`}
            onPress={() => open(item)}
            testID={`notification-${item.id}`}
            style={({ pressed }) => [
              styles.item,
              {
                backgroundColor: item.isRead ? colors.surface : colors.accentSoft,
                borderColor: colors.border,
                borderRadius: radii.md,
                padding: spacing.md
              },
              pressed ? { opacity: 0.75 } : null
            ]}
          >
            <Text style={styles.glyph} tone="accent">
              {item.type === "match" ? "♥" : "✉"}
            </Text>
            <View style={styles.flex}>
              <Text variant="label">{item.title}</Text>
              <Text tone="muted" numberOfLines={2}>
                {item.body}
              </Text>
            </View>
            <Text variant="caption" tone="subtle">
              {formatListTime(item.createdAt)}
            </Text>
          </Pressable>
        )}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  item: { flexDirection: "row", alignItems: "center", gap: 12, borderWidth: 1 },
  glyph: { fontSize: 20, width: 24, textAlign: "center" },
  flex: { flex: 1 }
});
