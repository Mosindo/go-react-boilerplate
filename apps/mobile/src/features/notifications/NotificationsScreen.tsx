import React, { useEffect } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigation } from "@react-navigation/native";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { relativeTime } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

export function NotificationsScreen() {
  const navigation = useNavigation();
  const { colors } = useTheme();
  const client = useQueryClient();
  const query = useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });

  const readAll = useMutation({
    mutationFn: notificationsApi.markAllRead,
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.notifications })
  });

  const items = query.data?.pages.flatMap((p) => p.notifications) ?? [];
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  // Leaving the screen marks everything as seen.
  useEffect(() => {
    return () => {
      void notificationsApi.markAllRead().then(() => client.invalidateQueries({ queryKey: queryKeys.notifications }));
    };
  }, [client]);

  const open = (n: AppNotification) => {
    if (!n.readAt) {
      void notificationsApi.markRead(n.id).then(() => client.invalidateQueries({ queryKey: queryKeys.notifications }));
    }
    if (n.type === "match" && n.data.matchId) {
      navigation.navigate("Chat", { matchId: n.data.matchId });
    } else if (n.type === "like") {
      navigation.navigate("Tabs", { screen: "Likes" });
    }
  };

  return (
    <Screen testID="notifications-screen">
      <Header
        back
        right={
          unread > 0 ? (
            <Button compact label="Tout lire" onPress={() => readAll.mutate()} testID="notifications-read-all" variant="ghost" />
          ) : null
        }
        title="Notifications"
      />
      {query.isPending ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : (
        <FlatList
          ListEmptyComponent={
            <EmptyState icon="notifications-outline" message="Vos matchs et likes s'afficheront ici." title="Rien de neuf" />
          }
          contentContainerStyle={styles.list}
          data={items}
          keyExtractor={(n) => n.id}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
          refreshControl={<RefreshControl onRefresh={() => query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              onPress={() => open(item)}
              style={({ pressed }) => [
                styles.row,
                { backgroundColor: pressed ? colors.surfaceMuted : item.readAt ? "transparent" : colors.primarySoft }
              ]}
              testID="notification-item"
            >
              <View style={[styles.icon, { backgroundColor: colors.surface }]}>
                <Ionicons color={colors.primary} name={item.type === "match" ? "sparkles" : "heart"} size={20} />
              </View>
              <View style={styles.text}>
                <Text variant="label">{item.title}</Text>
                <Text tone="muted" variant="caption">
                  {item.body}
                </Text>
              </View>
              <Text tone="subtle" variant="caption">
                {relativeTime(item.createdAt)}
              </Text>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: {
    padding: 12,
    gap: 6,
    flexGrow: 1
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    padding: 12,
    borderRadius: 16
  },
  icon: {
    width: 40,
    height: 40,
    borderRadius: 20,
    alignItems: "center",
    justifyContent: "center"
  },
  text: {
    flex: 1,
    gap: 2
  }
});
