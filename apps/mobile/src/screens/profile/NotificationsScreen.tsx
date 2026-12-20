import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { markAllNotificationsRead, markNotificationRead } from "../../api/notifications";
import type { AppNotification } from "../../api/types";
import { ScreenHeader } from "../../components/ScreenHeader";
import { queryKeys } from "../../hooks/queryClient";
import { useNotifications } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { shortTimestamp } from "../../utils/format";

const ICONS: Record<AppNotification["type"], keyof typeof Ionicons.glyphMap> = {
  match: "sparkles",
  like: "heart",
  message: "chatbubble"
};

export default function NotificationsScreen({ navigation }: MainScreenProps<"Notifications">) {
  const theme = useTheme();
  const client = useQueryClient();
  const query = useNotifications();
  const notifications = query.data?.pages.flatMap((page) => page.notifications) ?? [];
  const unreadCount = query.data?.pages[0]?.unreadCount ?? 0;

  const refresh = () => {
    void client.invalidateQueries({ queryKey: queryKeys.notifications });
    void client.invalidateQueries({ queryKey: queryKeys.badges });
  };
  const markOne = useMutation({ mutationFn: (id: string) => markNotificationRead(id), onSuccess: refresh });
  const markAll = useMutation({
    mutationFn: markAllNotificationsRead,
    onSuccess: refresh,
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const open = (notification: AppNotification) => {
    if (!notification.isRead) markOne.mutate(notification.id);
    if (notification.type === "like") {
      navigation.navigate("Tabs", { screen: "Likes" });
    } else if (notification.type === "match" || notification.type === "message") {
      navigation.navigate("Tabs", { screen: "Chats" });
    }
  };

  return (
    <Screen>
      <ScreenHeader
        right={
          unreadCount > 0 ? (
            <Button label="Tout lire" loading={markAll.isPending} onPress={() => markAll.mutate()} size="sm" testID="notifications-read-all" variant="ghost" />
          ) : undefined
        }
        title="Notifications"
      />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          contentContainerStyle={notifications.length === 0 ? styles.empty : styles.list}
          data={notifications}
          keyExtractor={(item) => item.id}
          ListEmptyComponent={<EmptyState icon="notifications-outline" title="Rien de neuf pour le moment" />}
          ListFooterComponent={query.isFetchingNextPage ? <LoadingState /> : null}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
          }}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} />}
          renderItem={({ item, index }) => (
            <Pressable
              accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
              accessibilityRole="button"
              onPress={() => open(item)}
              style={({ pressed }) => [
                styles.row,
                {
                  backgroundColor: pressed ? theme.colors.surfaceMuted : item.isRead ? "transparent" : theme.colors.accentSoft,
                  borderRadius: theme.radii.md
                }
              ]}
              testID={`notification-${index}`}
            >
              <View style={[styles.icon, { backgroundColor: theme.colors.surface }]}>
                <Ionicons color={theme.colors.accent} name={ICONS[item.type] ?? "notifications"} size={18} />
              </View>
              <View style={styles.flex}>
                <Text variant="bodyStrong">{item.title}</Text>
                <Text color="textMuted" variant="caption">
                  {item.body}
                </Text>
              </View>
              <Text color="textSubtle" variant="caption">
                {shortTimestamp(item.createdAt)}
              </Text>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { gap: 6, paddingBottom: 24 },
  empty: { flexGrow: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 12, padding: 12 },
  icon: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
  flex: { flex: 1, gap: 2 }
});
