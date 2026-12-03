import React, { useEffect } from "react";
import { FlatList, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { AppNotification } from "../../api/types";
import { shortRelative } from "../../lib/format";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, EmptyState, ErrorState, Header, LoadingState, Screen } from "../../ui";

type Props = NativeStackScreenProps<MainStackParamList, "Notifications">;

export default function NotificationsScreen({ navigation }: Props) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const list = useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor ?? undefined
  });
  const items = list.data?.pages.flatMap((p) => p.items) ?? [];
  const hasUnread = items.some((n) => !n.isRead);

  // Opening the screen marks everything as read (after it has been displayed).
  useEffect(() => {
    if (!hasUnread) {
      return;
    }
    const timer = setTimeout(() => {
      notificationsApi
        .markAllRead()
        .then(() => queryClient.invalidateQueries({ queryKey: queryKeys.unreadNotifications }))
        .catch(() => undefined);
    }, 800);
    return () => clearTimeout(timer);
  }, [hasUnread, queryClient]);

  const open = (n: AppNotification) => {
    if (n.type === "match" && n.data.matchId) {
      navigation.navigate("Chat", { matchId: n.data.matchId });
    } else if (n.type === "like") {
      navigation.navigate("Tabs", { screen: "Likes" });
    }
  };

  return (
    <Screen edges={["top", "bottom"]} padded={false} testID="notifications-screen">
      <Header onBack={navigation.goBack} title="Notifications" />
      {list.isPending ? (
        <LoadingState />
      ) : list.isError ? (
        <ErrorState message={errorMessage(list.error)} onRetry={() => list.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          body="Likes et nouveaux matchs s'afficheront ici."
          icon="notifications-outline"
          title="Rien de neuf"
        />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          onEndReached={() => list.hasNextPage && !list.isFetchingNextPage && list.fetchNextPage()}
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              onPress={() => open(item)}
              style={({ pressed }) => [
                styles.row,
                { backgroundColor: pressed ? t.colors.surfaceAlt : "transparent", borderBottomColor: t.colors.border }
              ]}
              testID={`notification-${item.type}`}
            >
              <View style={[styles.icon, { backgroundColor: t.colors.primarySoft }]}>
                <Ionicons color={t.colors.primary} name={item.type === "match" ? "sparkles" : "heart"} size={20} />
              </View>
              <View style={styles.text}>
                <AppText style={!item.isRead && { fontWeight: "800" }} variant="body">
                  {item.title}
                </AppText>
                <AppText tone="muted" variant="label">
                  {item.body}
                </AppText>
              </View>
              <AppText tone="subtle" variant="caption">
                {shortRelative(item.createdAt)}
              </AppText>
              {!item.isRead ? <View style={[styles.dot, { backgroundColor: t.colors.primary }]} /> : null}
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    paddingHorizontal: 20,
    paddingVertical: 14,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  icon: { width: 40, height: 40, borderRadius: 20, alignItems: "center", justifyContent: "center" },
  text: { flex: 1, gap: 2 },
  dot: { width: 8, height: 8, borderRadius: 4 }
});
