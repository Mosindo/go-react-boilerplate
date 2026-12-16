import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useInfiniteQuery } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { relativeLabel } from "../../lib/format";
import type { RootStackParamList } from "../../navigation/types";
import { queryClient, queryKeys } from "../../state/queryClient";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Loading, Screen, Text } from "../../ui";

const PAGE = 20;

export function useNotificationsFeed() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam, PAGE),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.notifications.length === PAGE ? pages.length * PAGE : undefined)
  });
}

export function NotificationsScreen() {
  const navigation = useNavigation<NativeStackNavigationProp<RootStackParamList>>();
  const { colors, spacing } = useTheme();
  const query = useNotificationsFeed();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      await notificationsApi.markRead(n.id).catch(() => undefined);
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
    }
    if (n.data.matchId) {
      navigation.navigate("Chat", { matchId: n.data.matchId });
    }
  };

  const readAll = async () => {
    await notificationsApi.markAllRead().catch(() => undefined);
    void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
  };

  if (query.isLoading) {
    return <Loading />;
  }
  if (query.isError) {
    return <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  }

  return (
    <Screen padded={false}>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingHorizontal: spacing.lg, paddingVertical: spacing.sm }}>
        <Text accessibilityRole="header" serif variant="title">
          Notifications
        </Text>
        {unread > 0 ? <Button label="Tout marquer comme lu" onPress={readAll} size="md" variant="ghost" /> : null}
      </View>
      <FlatList
        contentContainerStyle={{ paddingBottom: 110, flexGrow: 1 }}
        data={items}
        keyExtractor={(n) => n.id}
        ListEmptyComponent={<EmptyState icon="notifications-outline" message="Vos nouveaux matchs et messages apparaîtront ici." title="Rien de neuf" />}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) {
            void query.fetchNextPage();
          }
        }}
        refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            onPress={() => void open(item)}
            style={({ pressed }) => ({
              flexDirection: "row",
              gap: spacing.sm,
              paddingHorizontal: spacing.lg,
              paddingVertical: spacing.md,
              backgroundColor: pressed ? colors.surfaceMuted : item.isRead ? "transparent" : colors.primarySoft
            })}
          >
            <View style={{ width: 40, height: 40, borderRadius: 20, backgroundColor: colors.surface, alignItems: "center", justifyContent: "center" }}>
              <Ionicons color={colors.primary} name={item.type === "match" ? "heart" : "chatbubble"} size={18} />
            </View>
            <View style={{ flex: 1, gap: 2 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between", gap: spacing.xs }}>
                <Text style={{ flex: 1, fontWeight: item.isRead ? "500" : "700" }}>{item.title}</Text>
                <Text tone="subtle" variant="caption">
                  {relativeLabel(item.createdAt)}
                </Text>
              </View>
              <Text numberOfLines={2} tone="muted">
                {item.body}
              </Text>
            </View>
          </Pressable>
        )}
      />
    </Screen>
  );
}
