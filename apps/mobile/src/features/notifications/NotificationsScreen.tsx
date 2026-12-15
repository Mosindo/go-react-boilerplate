import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { AppNotification } from "../../api/types";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../components";
import { relativeTime } from "../../domain/format";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";

const PAGE = 20;

export function NotificationsScreen() {
  const { colors, spacing } = useTheme();
  const navigation = useNavigation<NavigationProp<MainStackParamList>>();
  const queryClient = useQueryClient();
  const query = useInfiniteQuery({
    queryKey: [...queryKeys.notifications, "list"],
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam, PAGE),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.hasMore ? pages.length * PAGE : undefined)
  });
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const refreshAll = () => void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      await notificationsApi.markRead(n.id).catch(() => undefined);
      refreshAll();
    }
    if (n.data.matchId && n.data.userId) {
      navigation.navigate("Chat", {
        matchId: n.data.matchId,
        userId: n.data.userId,
        firstName: n.data.firstName ?? "Votre match"
      });
    }
  };

  const markAll = async () => {
    await notificationsApi.markAllRead().catch(() => undefined);
    refreshAll();
  };

  return (
    <Screen padded={false} testID="notifications-screen">
      <View style={[styles.header, { paddingHorizontal: spacing.lg, paddingVertical: spacing.sm }]}>
        <Text variant="title" style={styles.flex}>
          Activité
        </Text>
        {unread > 0 ? (
          <Button label="Tout marquer lu" variant="ghost" compact onPress={markAll} testID="notifications-read-all" />
        ) : null}
      </View>
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          icon="notifications-outline"
          title="Rien de neuf pour l'instant"
          message="Vos nouveaux matchs et messages apparaîtront ici."
        />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          refreshControl={
            <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
          }
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
          renderItem={({ item }) => (
            <Pressable
              onPress={() => void open(item)}
              accessibilityRole="button"
              accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
              testID={`notification-${item.type}`}
              style={({ pressed }) => [
                styles.row,
                {
                  paddingHorizontal: spacing.lg,
                  paddingVertical: spacing.md,
                  backgroundColor: pressed ? colors.surfaceMuted : item.isRead ? "transparent" : colors.primarySoft
                }
              ]}
            >
              <View style={[styles.icon, { backgroundColor: item.type === "match" ? colors.primary : colors.accent }]}>
                <Ionicons name={item.type === "match" ? "heart" : "chatbubble"} size={18} color="#FFFFFF" />
              </View>
              <View style={[styles.flex, { marginLeft: spacing.md }]}>
                <Text variant="bodyStrong">{item.title}</Text>
                <Text variant="caption" color="textMuted" numberOfLines={2}>
                  {item.body}
                </Text>
                <Text variant="caption" color="textSubtle" style={{ marginTop: 2 }}>
                  {relativeTime(item.createdAt)}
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
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center" },
  row: { flexDirection: "row", alignItems: "center" },
  icon: { width: 40, height: 40, borderRadius: 20, alignItems: "center", justifyContent: "center" },
  dot: { width: 10, height: 10, borderRadius: 5, marginLeft: 8 }
});
