import { Ionicons } from "@expo/vector-icons";
import { useNavigation } from "@react-navigation/native";
import { useMutation } from "@tanstack/react-query";
import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { relativeTime } from "../../lib/format";
import { queryClient } from "../../state/AuthProvider";
import { keys, useNotifications } from "../../state/queries";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

export function ActivityScreen() {
  const navigation = useNavigation();
  const { colors, spacing } = useTheme();
  const query = useNotifications();

  const readAll = useMutation({
    mutationFn: notificationsApi.markAllRead,
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: keys.notifications })
  });

  const open = (n: AppNotification) => {
    if (!n.isRead) {
      void notificationsApi.markRead(n.id).then(() => queryClient.invalidateQueries({ queryKey: keys.notifications }));
    }
    if (n.data.conversationId) {
      navigation.navigate("Chat", {
        conversationId: n.data.conversationId,
        peerName: n.type === "message" ? n.title : "Votre match",
        peerUserId: n.data.userId,
        matchId: n.data.matchId
      });
    }
  };

  const unread = query.data?.unreadCount ?? 0;
  const header = (
    <Header
      title="Activité"
      right={
        unread > 0 ? (
          <Button label="Tout lire" variant="ghost" size="md" loading={readAll.isPending} onPress={() => readAll.mutate()} />
        ) : undefined
      }
    />
  );

  if (query.isLoading) {
    return (
      <Screen>
        {header}
        <Loading />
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
    <Screen padded={false} testID="activity-screen">
      <View style={{ paddingHorizontal: spacing.lg }}>{header}</View>
      <FlatList
        data={query.data?.notifications ?? []}
        keyExtractor={(n) => n.id}
        contentContainerStyle={{ flexGrow: 1 }}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
        }
        ListEmptyComponent={
          <EmptyState icon="notifications-outline" title="Rien de neuf" body="Vos matchs et nouveaux messages apparaîtront ici." />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            onPress={() => open(item)}
            style={({ pressed }) => [
              styles.row,
              {
                paddingHorizontal: spacing.lg,
                backgroundColor: item.isRead ? "transparent" : colors.primarySoft,
                opacity: pressed ? 0.7 : 1
              }
            ]}
          >
            <View style={[styles.icon, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Ionicons name={item.type === "match" ? "heart" : "chatbubble-ellipses"} size={20} color={colors.primary} />
            </View>
            <View style={styles.flex}>
              <Text weight={item.isRead ? "500" : "700"}>{item.title}</Text>
              <Text variant="label" tone="muted" numberOfLines={2}>
                {item.body}
              </Text>
              <Text variant="caption" tone="subtle">
                {relativeTime(item.createdAt)}
              </Text>
            </View>
            {!item.isRead ? <View style={[styles.dot, { backgroundColor: colors.primary }]} accessibilityLabel="Non lu" /> : null}
          </Pressable>
        )}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, gap: 2 },
  row: { flexDirection: "row", gap: 14, paddingVertical: 14, alignItems: "center" },
  icon: { width: 42, height: 42, borderRadius: 21, alignItems: "center", justifyContent: "center", borderWidth: 1 },
  dot: { width: 10, height: 10, borderRadius: 5 }
});
