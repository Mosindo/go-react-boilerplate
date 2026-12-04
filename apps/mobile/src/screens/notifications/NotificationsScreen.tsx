import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { errorMessage } from "../../api/client";
import { fetchNotifications, markAllNotificationsRead, markNotificationRead } from "../../api/notifications";
import { queryKeys } from "../../api/queryKeys";
import type { AppNotification } from "../../api/types";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../ui";
import { relativeTime } from "../../utils/format";

export default function NotificationsScreen() {
  const { colors, radii } = useTheme();
  const navigation = useNavigation<NavigationProp<AppStackParamList>>();
  const queryClient = useQueryClient();

  const query = useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => fetchNotifications(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last, pages) =>
      last.hasMore ? pages.reduce((n, p) => n + p.notifications.length, 0) : undefined
  });
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = items.some((n) => !n.isRead);

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
    void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
  };

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      try {
        await markNotificationRead(n.id);
        refresh();
      } catch {
        // Non-blocking.
      }
    }
    if (n.data.conversationId) {
      navigation.navigate("Chat", { conversationId: n.data.conversationId });
    }
  };

  const readAll = async () => {
    try {
      await markAllNotificationsRead();
    } finally {
      refresh();
    }
  };

  let body: React.ReactNode;
  if (query.isPending) {
    body = <LoadingState />;
  } else if (query.isError) {
    body = <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  } else {
    body = (
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        contentContainerStyle={styles.list}
        refreshControl={
          <RefreshControl
            refreshing={query.isRefetching}
            onRefresh={() => void query.refetch()}
            tintColor={colors.primary}
          />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        ListEmptyComponent={
          <EmptyState
            icon="notifications-outline"
            title="Rien de neuf"
            message="Vos nouveaux matchs apparaîtront ici."
          />
        }
        renderItem={({ item }) => (
          <Pressable
            onPress={() => void open(item)}
            accessibilityRole="button"
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
            style={({ pressed }) => [
              styles.item,
              {
                borderRadius: radii.lg,
                backgroundColor: item.isRead ? colors.surface : colors.primarySoft,
                borderColor: colors.border,
                opacity: pressed ? 0.85 : 1
              }
            ]}
          >
            <View style={[styles.icon, { backgroundColor: colors.primary }]}>
              <Ionicons name={item.type === "match" ? "heart" : "information"} size={18} color={colors.primaryText} />
            </View>
            <View style={styles.text}>
              <Text weight="600">{item.title}</Text>
              <Text tone="muted">{item.body}</Text>
              <Text variant="caption" tone="subtle">
                {relativeTime(item.createdAt)}
              </Text>
            </View>
          </Pressable>
        )}
      />
    );
  }

  return (
    <Screen contentStyle={styles.noPad}>
      <View style={styles.header}>
        <Text variant="title">Notifications</Text>
        {unread ? <Button label="Tout lire" variant="ghost" compact onPress={() => void readAll()} /> : null}
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  noPad: { paddingHorizontal: 0 },
  header: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: 20,
    paddingVertical: 8
  },
  list: {
    paddingHorizontal: 20,
    paddingBottom: 24,
    gap: 10,
    flexGrow: 1,
    maxWidth: 720,
    width: "100%",
    alignSelf: "center"
  },
  item: { flexDirection: "row", gap: 12, padding: 14, borderWidth: 1 },
  icon: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
  text: { flex: 1, gap: 2 }
});
