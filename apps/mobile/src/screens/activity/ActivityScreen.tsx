import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useNotifications } from "../../api/hooks";
import { queryKeys } from "../../api/queryKeys";
import { notificationsApi } from "../../api/social";
import type { AppNotification } from "../../api/types";
import { relativeTime } from "../../lib/format";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { ErrorState, LoadingState, MessageState, Screen, Text, toast } from "../../ui";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function ActivityScreen() {
  const t = useTheme();
  const navigation = useNavigation<Nav>();
  const queryClient = useQueryClient();
  const query = useNotifications();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const hasUnread = items.some((n) => !n.isRead);

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
  };

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      notificationsApi.markRead(n.id).then(refresh, () => undefined);
    }
    if (n.data.matchId) {
      navigation.navigate("Chat", { matchId: n.data.matchId });
    }
  };

  const markAll = async () => {
    try {
      await notificationsApi.markAllRead();
      refresh();
    } catch (e) {
      toast(errorMessage(e), "error");
    }
  };

  return (
    <Screen>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: t.spacing.sm }}>
        <Text variant="title">Activity</Text>
        {hasUnread ? (
          <Text tone="primary" variant="label" accessibilityRole="button" onPress={markAll} style={{ padding: 8 }}>
            Mark all as read
          </Text>
        ) : null}
      </View>
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          contentContainerStyle={{ flexGrow: 1, paddingBottom: t.spacing.xl }}
          refreshControl={
            <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={t.colors.primary} />
          }
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
          ListEmptyComponent={
            <MessageState icon="notifications-outline" title="Nothing yet" message="New matches and messages will show up here." />
          }
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Unread"}`}
              onPress={() => void open(item)}
              style={({ pressed }) => ({
                flexDirection: "row",
                gap: t.spacing.md,
                padding: t.spacing.md,
                marginBottom: t.spacing.xs,
                borderRadius: t.radii.lg,
                backgroundColor: item.isRead ? "transparent" : t.colors.primarySoft,
                opacity: pressed ? 0.75 : 1
              })}
            >
              <View
                style={{
                  width: 40,
                  height: 40,
                  borderRadius: 20,
                  backgroundColor: item.isRead ? t.colors.surfaceMuted : t.colors.primary,
                  alignItems: "center",
                  justifyContent: "center"
                }}
              >
                <Ionicons
                  name={item.type === "match" ? "heart" : "chatbubble"}
                  size={18}
                  color={item.isRead ? t.colors.textMuted : t.colors.onPrimary}
                />
              </View>
              <View style={{ flex: 1, gap: 2 }}>
                <Text variant="label" style={{ fontSize: 15 }}>
                  {item.title}
                </Text>
                <Text tone="muted" numberOfLines={2}>
                  {item.body}
                </Text>
                <Text variant="caption" tone="subtle">
                  {relativeTime(item.createdAt)}
                </Text>
              </View>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}
