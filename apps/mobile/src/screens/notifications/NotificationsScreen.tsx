import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { notificationsApi } from "../../api/social";
import { errorMessage } from "../../api/errors";
import type { AppNotification } from "../../api/types";
import { keys, useNotifications } from "../../hooks/queries";
import { formatRelative } from "../../lib/format";
import type { MainStackParamList, TabParamList } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, Loading, Screen, Text, showToast } from "../../ui";

type Props = CompositeScreenProps<
  BottomTabScreenProps<TabParamList, "Activity">,
  NativeStackScreenProps<MainStackParamList>
>;

export default function NotificationsScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const client = useQueryClient();
  const query = useNotifications();
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = items.some((n) => !n.isRead);

  const refresh = () => {
    void client.invalidateQueries({ queryKey: keys.notifications });
    void client.invalidateQueries({ queryKey: keys.badges });
  };

  const open = async (n: AppNotification) => {
    try {
      if (!n.isRead) {
        await notificationsApi.markRead(n.id);
        refresh();
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
    if (n.matchId) {
      navigation.navigate("Chat", { matchId: n.matchId });
    }
  };

  const readAll = async () => {
    try {
      await notificationsApi.markAllRead();
      refresh();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const header = (
    <Header
      large
      title="Activité"
      right={
        unread ? (
          <Button label="Tout lire" variant="ghost" size="md" testID="notifications-read-all" onPress={readAll} />
        ) : undefined
      }
    />
  );

  if (query.isPending) {
    return (
      <Screen header={header}>
        <Loading />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen header={header}>
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen header={header} padded={false} testID="notifications-screen">
      <FlatList
        data={items}
        keyExtractor={(n) => n.id}
        contentContainerStyle={items.length === 0 ? styles.emptyContainer : undefined}
        refreshControl={
          <RefreshControl
            refreshing={query.isRefetching}
            onRefresh={() => query.refetch()}
            tintColor={colors.primary}
          />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
        ListEmptyComponent={
          <EmptyState
            icon="notifications-outline"
            title="Rien de neuf"
            body="Vos matchs et nouveaux messages apparaîtront ici."
          />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lu"}`}
            onPress={() => open(item)}
            style={({ pressed }) => [
              styles.row,
              { backgroundColor: pressed ? colors.surfaceMuted : item.isRead ? "transparent" : colors.primarySoft }
            ]}
          >
            <View
              style={[
                styles.icon,
                { backgroundColor: item.type === "match" ? colors.accentSoft : colors.surfaceMuted }
              ]}
            >
              <Ionicons
                name={item.type === "match" ? "heart" : "chatbubble-ellipses"}
                size={20}
                color={item.type === "match" ? colors.accent : colors.primary}
              />
            </View>
            <View style={styles.texts}>
              <Text variant="label">{item.title}</Text>
              <Text tone="muted" numberOfLines={2}>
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
  emptyContainer: { flexGrow: 1 },
  row: {
    flexDirection: "row",
    gap: spacing.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    alignItems: "center"
  },
  icon: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" },
  texts: { flex: 1, gap: 2 },
  dot: { width: 10, height: 10, borderRadius: 5 }
});
