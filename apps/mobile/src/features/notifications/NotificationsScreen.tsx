import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import { queryClient, queryKeys } from "../../api/queryClient";
import type { AppNotification } from "../../api/types";
import { relativeTime } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useMarkAllNotificationsRead, useNotifications } from "../../state/matching";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, Icon, LoadingState, Screen, Text } from "../../ui";

export default function NotificationsScreen({ navigation }: AppScreenProps<"Notifications">) {
  const notifications = useNotifications();
  const markAll = useMarkAllNotificationsRead();
  const { colors, radii } = useTheme();

  function open(n: AppNotification) {
    if (!n.isRead) {
      void notificationsApi.markRead(n.id).then(() => queryClient.invalidateQueries({ queryKey: queryKeys.notifications }));
    }
    if (n.type === "match.created" && n.data.conversationId && n.data.matchId) {
      navigation.navigate("Chat", { conversationId: n.data.conversationId, matchId: n.data.matchId, name: "" });
    } else if (n.type === "like.received") {
      navigation.navigate("Tabs", { screen: "Likes" });
    }
  }

  let body: React.ReactNode;
  if (notifications.isPending) body = <LoadingState />;
  else if (notifications.isError)
    body = <ErrorState message={errorMessage(notifications.error)} onRetry={() => void notifications.refetch()} />;
  else {
    const items = notifications.data.notifications;
    body = (
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        contentContainerStyle={[{ gap: 8, paddingBottom: 24 }, items.length === 0 && styles.flex]}
        refreshControl={<RefreshControl refreshing={notifications.isRefetching} onRefresh={() => void notifications.refetch()} tintColor={colors.accent} />}
        ListEmptyComponent={<EmptyState icon="notifications-outline" title="Rien de neuf" body="Vos nouveaux likes et matchs s'afficheront ici." />}
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            onPress={() => open(item)}
            style={({ pressed }) => [
              styles.item,
              {
                backgroundColor: item.isRead ? colors.surface : colors.accentSoft,
                borderColor: colors.border,
                borderRadius: radii.md,
                opacity: pressed ? 0.8 : 1
              }
            ]}
            testID={`notification-${item.type}`}
          >
            <Icon name={item.type === "match.created" ? "heart-circle" : "heart-outline"} color={colors.accent} size={26} />
            <View style={styles.flex}>
              <Text variant="bodyStrong">{item.title}</Text>
              <Text variant="caption" tone="muted">
                {item.body}
              </Text>
              <Text variant="caption" tone="subtle">
                {relativeTime(item.createdAt)}
              </Text>
            </View>
            {!item.isRead ? <View style={[styles.dot, { backgroundColor: colors.accent }]} /> : null}
          </Pressable>
        )}
      />
    );
  }

  const unread = notifications.data?.unreadCount ?? 0;
  return (
    <Screen testID="notifications-screen">
      <Header
        back
        title="Notifications"
        right={
          unread > 0 ? (
            <Button label="Tout lire" variant="ghost" size="md" fullWidth={false} onPress={() => markAll.mutate()} loading={markAll.isPending} />
          ) : undefined
        }
      />
      <View style={styles.flex}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  item: { flexDirection: "row", gap: 12, padding: 14, borderWidth: StyleSheet.hairlineWidth, alignItems: "flex-start" },
  dot: { width: 10, height: 10, borderRadius: 5, marginTop: 6 }
});
