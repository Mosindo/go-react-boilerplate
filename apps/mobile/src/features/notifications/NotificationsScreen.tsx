import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { keys, useNotifications } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text, showToast } from "../../ui";
import { formatRelative } from "../../utils/format";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function NotificationsScreen() {
  const { colors } = useTheme();
  const navigation = useNavigation<Nav>();
  const client = useQueryClient();
  const query = useNotifications();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      try {
        await notificationsApi.markRead(n.id);
        void client.invalidateQueries({ queryKey: keys.notifications });
      } catch {
        // Non-blocking.
      }
    }
    if (n.data.conversationId) {
      navigation.navigate("Chat", { conversationId: n.data.conversationId });
    }
  };

  const markAll = async () => {
    try {
      await notificationsApi.markAllRead();
      void client.invalidateQueries({ queryKey: keys.notifications });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const header = (
    <Header
      title="Activité"
      right={unread > 0 ? <Button label="Tout lire" variant="ghost" compact onPress={markAll} /> : undefined}
    />
  );

  if (query.isLoading) {
    return (
      <Screen>
        {header}
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen>
        {header}
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen>
      {header}
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        contentContainerStyle={items.length === 0 ? styles.grow : styles.list}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
        }
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) {
            void query.fetchNextPage();
          }
        }}
        ListEmptyComponent={
          <EmptyState icon="notifications-outline" title="Rien de neuf" message="Vos nouveaux matchs apparaîtront ici." />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lu"}`}
            onPress={() => void open(item)}
            style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceAlt } : null]}
          >
            <View style={[styles.icon, { backgroundColor: colors.primarySoft }]}>
              <Ionicons name={item.type === "match" ? "heart" : "notifications"} size={20} color={colors.primary} />
            </View>
            <View style={styles.texts}>
              <Text weight={item.isRead ? "500" : "700"}>{item.title}</Text>
              <Text tone="muted" variant="label" weight="400">
                {item.body}
              </Text>
              <Text variant="caption" tone="subtle">
                {formatRelative(item.createdAt)}
              </Text>
            </View>
            {!item.isRead ? <View style={[styles.dot, { backgroundColor: colors.primary }]} /> : null}
          </Pressable>
        )}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  grow: { flexGrow: 1 },
  list: { paddingBottom: spacing.xxl },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm
  },
  icon: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" },
  texts: { flex: 1, gap: 2 },
  dot: { width: 10, height: 10, borderRadius: 5 }
});
