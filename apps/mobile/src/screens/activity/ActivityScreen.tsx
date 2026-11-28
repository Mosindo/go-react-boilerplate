import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { notificationsApi } from "../../api/notifications";
import type { AppNotification } from "../../api/types";
import type { AppStackParamList, TabParamList } from "../../navigation/types";
import { queryKeys } from "../../state/queryClient";
import { useMatches, useNotifications } from "../../state/queries";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, colors, radii, spacing } from "../../ui";
import { formatRelative } from "../../utils/format";

type Props = CompositeScreenProps<BottomTabScreenProps<TabParamList, "Activity">, NativeStackScreenProps<AppStackParamList>>;

export default function ActivityScreen({ navigation }: Props) {
  const client = useQueryClient();
  const query = useNotifications();
  const matches = useMatches();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const refresh = () => {
    void client.invalidateQueries({ queryKey: queryKeys.notifications });
    void client.invalidateQueries({ queryKey: queryKeys.unread });
  };

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      await notificationsApi.markRead(n.id).catch(() => undefined);
      refresh();
    }
    if (!n.conversationId) return;
    const match = matches.data?.pages.flatMap((p) => p.matches).find((m) => m.conversationId === n.conversationId);
    if (match) {
      navigation.navigate("Chat", {
        conversationId: match.conversationId,
        matchId: match.matchId,
        userId: match.user.id,
        firstName: match.user.firstName,
        photoUrl: match.user.photoUrl
      });
    } else {
      navigation.navigate("Matches");
    }
  };

  if (query.isLoading) {
    return (
      <Screen edges={["top"]}>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen edges={["top"]}>
        <ErrorState onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen edges={["top"]} padded={false} testID="activity-screen">
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        contentContainerStyle={styles.list}
        refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
        }}
        ListHeaderComponent={
          <View style={styles.header}>
            <Text variant="title">Activité</Text>
            {unread > 0 ? (
              <Button
                label="Tout marquer comme lu"
                variant="ghost"
                compact
                onPress={() => void notificationsApi.markAllRead().then(refresh)}
                testID="activity-read-all"
              />
            ) : null}
          </View>
        }
        ListEmptyComponent={
          <EmptyState icon="notifications-outline" title="Rien de neuf" message="Vos nouveaux matchs et messages apparaîtront ici." />
        }
        renderItem={({ item }) => (
          <Pressable
            onPress={() => void open(item)}
            accessibilityRole="button"
            style={({ pressed }) => [styles.row, !item.isRead ? styles.unread : null, pressed ? styles.pressed : null]}
            testID={`notification-${item.type}`}
          >
            <View style={styles.icon}>
              <Ionicons name={item.type === "match" ? "heart" : "chatbubble"} size={18} color={colors.primary} />
            </View>
            <View style={styles.texts}>
              <Text variant="bodyStrong">{item.title}</Text>
              <Text tone="muted" numberOfLines={2}>
                {item.body}
              </Text>
              <Text variant="caption" tone="subtle">
                {formatRelative(item.createdAt)}
              </Text>
            </View>
            {!item.isRead ? <View style={styles.dot} /> : null}
          </Pressable>
        )}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: spacing.xxl, flexGrow: 1 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingHorizontal: spacing.lg, paddingVertical: spacing.sm },
  row: { flexDirection: "row", gap: spacing.md, paddingHorizontal: spacing.lg, paddingVertical: spacing.md, alignItems: "flex-start" },
  unread: { backgroundColor: colors.surface },
  pressed: { opacity: 0.8 },
  icon: { width: 36, height: 36, borderRadius: radii.pill, backgroundColor: colors.primarySoft, alignItems: "center", justifyContent: "center" },
  texts: { flex: 1, gap: 2 },
  dot: { width: 10, height: 10, borderRadius: 5, backgroundColor: colors.primary, marginTop: 6 }
});
