import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import { markAllNotificationsRead, markNotificationRead } from "../../api/notifications";
import type { AppNotification } from "../../api/types";
import { useNotifications } from "../../hooks/queries";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import type { TabScreenProps } from "../../navigation/types";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, colors, spacing } from "../../shared/ui";
import { formatListDate } from "../../utils/format";

export default function NotificationsScreen({ navigation }: TabScreenProps<"Notifications">) {
  const query = useNotifications();
  const items = query.data?.pages.flatMap((p) => p.notifications) ?? [];
  const unread = query.data?.pages[0]?.unreadCount ?? 0;
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
  const readAll = useMutation({ mutationFn: markAllNotificationsRead, onSuccess: refresh });

  function open(n: AppNotification) {
    if (!n.isRead) {
      void markNotificationRead(n.id)
        .then(refresh)
        .catch(() => undefined);
    }
    if (n.type === "match" && n.data.userId) {
      navigation.navigate("Chats");
    }
  }

  let body: React.ReactNode;
  if (query.isLoading) {
    body = <LoadingState />;
  } else if (query.isError) {
    body = <ErrorState message="Impossible de charger les notifications." onRetry={() => void query.refetch()} />;
  } else if (items.length === 0) {
    body = <EmptyState icon="notifications-outline" message="Vos nouveaux matchs apparaîtront ici." title="Rien de neuf" />;
  } else {
    body = (
      <FlatList
        contentContainerStyle={styles.list}
        data={items}
        keyExtractor={(n) => n.id}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
        }}
        refreshControl={
          <RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
            accessibilityRole="button"
            onPress={() => open(item)}
            style={({ pressed }) => [styles.row, !item.isRead ? styles.unread : null, pressed ? styles.pressed : null]}
            testID={`notification-${item.type}`}
          >
            <View style={styles.icon}>
              <Ionicons color={colors.primary} name={item.type === "match" ? "heart" : "notifications"} size={18} />
            </View>
            <View style={styles.text}>
              <Text variant="label">{item.title}</Text>
              <Text tone="muted" variant="caption">
                {item.body}
              </Text>
            </View>
            <Text tone="subtle" variant="caption">
              {formatListDate(item.createdAt)}
            </Text>
          </Pressable>
        )}
      />
    );
  }

  return (
    <Screen testID="notifications-screen">
      <View style={styles.header}>
        <Text variant="title">Notifications</Text>
        {unread > 0 ? (
          <Button
            compact
            label="Tout marquer comme lu"
            loading={readAll.isPending}
            onPress={() => readAll.mutate()}
            testID="notifications-read-all"
            variant="ghost"
          />
        ) : null}
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    paddingHorizontal: spacing.xl,
    paddingTop: spacing.md,
    paddingBottom: spacing.sm,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between"
  },
  list: {
    paddingHorizontal: spacing.lg,
    paddingBottom: spacing.xxxl,
    gap: spacing.xs,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.md, padding: spacing.md, borderRadius: 16 },
  unread: { backgroundColor: colors.surface },
  pressed: { opacity: 0.7 },
  icon: {
    width: 38,
    height: 38,
    borderRadius: 19,
    backgroundColor: colors.primarySoft,
    alignItems: "center",
    justifyContent: "center"
  },
  text: { flex: 1, gap: 2 }
});
