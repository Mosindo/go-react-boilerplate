import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { queryKeys } from "../../hooks/queryClient";
import { useNotifications } from "../../hooks/queries";
import type { TabScreenProps } from "../../navigation/types";
import { colors, spacing } from "../../theme/tokens";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { formatRelative } from "../../utils/format";

export default function NotificationsScreen({ navigation }: TabScreenProps<"Notifications">) {
  const client = useQueryClient();
  const query = useNotifications();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const refresh = () => client.invalidateQueries({ queryKey: queryKeys.notifications });

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      notificationsApi
        .markRead(n.id)
        .then(refresh)
        .catch(() => undefined);
    }
    if (n.data.conversationId) {
      navigation.navigate("Chat", { conversationId: n.data.conversationId });
    }
  };

  const markAll = async () => {
    try {
      await notificationsApi.markAllRead();
      await refresh();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  let body: React.ReactNode;
  if (query.isLoading) {
    body = <LoadingState />;
  } else if (query.isError && items.length === 0) {
    body = <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />;
  } else if (items.length === 0) {
    body = (
      <EmptyState
        icon="notifications-outline"
        title="Tout est calme"
        message="Vos nouveaux matchs et messages apparaîtront ici."
        testID="notifications-empty"
      />
    );
  } else {
    body = (
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => query.refetch()} tintColor={colors.accent} />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
        contentContainerStyle={styles.list}
        renderItem={({ item }) => (
          <Pressable
            onPress={() => open(item)}
            accessibilityRole="button"
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
            style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
            testID={`notification-${item.type}`}
          >
            <View style={[styles.icon, item.type === "match" ? styles.iconMatch : null]}>
              <Ionicons
                name={item.type === "match" ? "heart" : "chatbubble"}
                size={18}
                color={item.type === "match" ? colors.accent : colors.gold}
              />
            </View>
            <View style={styles.texts}>
              <Text variant="label">{item.title}</Text>
              <Text tone="muted">{item.body}</Text>
              <Text variant="caption" tone="subtle">
                {formatRelative(item.createdAt)}
              </Text>
            </View>
            {!item.isRead ? <View style={styles.dot} accessibilityElementsHidden /> : null}
          </Pressable>
        )}
      />
    );
  }

  return (
    <Screen
      title="Activité"
      testID="notifications-screen"
      right={
        unread > 0 ? (
          <Button label="Tout lire" variant="ghost" onPress={markAll} testID="notifications-read-all" />
        ) : undefined
      }
    >
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: spacing.xxl },
  row: {
    flexDirection: "row",
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    alignItems: "center"
  },
  pressed: { backgroundColor: colors.surface },
  icon: {
    width: 40,
    height: 40,
    borderRadius: 20,
    backgroundColor: colors.goldSoft,
    alignItems: "center",
    justifyContent: "center"
  },
  iconMatch: { backgroundColor: colors.accentSoft },
  texts: { flex: 1, gap: 2 },
  dot: { width: 10, height: 10, borderRadius: 5, backgroundColor: colors.accent }
});
