import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, View } from "react-native";
import { errorMessage } from "../../api/client";
import { notificationsApi } from "../../api/endpoints";
import type { AppNotification } from "../../api/types";
import { keys, useNotifications } from "../../hooks/queries";
import { useRealtime } from "../../hooks/useRealtime";
import { formatRelative } from "../../lib/format";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

const icons: Record<AppNotification["type"], keyof typeof Ionicons.glyphMap> = {
  match: "heart",
  message: "chatbubble",
  like: "sparkles"
};

export function NotificationsScreen({ navigation }: TabScreenProps<"Notifications">) {
  const { colors, radii, spacing } = useTheme();
  const queryClient = useQueryClient();
  const { connected } = useRealtime();
  const query = useNotifications(!connected);
  const items = useMemo(() => query.data?.pages.flatMap((p) => p.notifications) ?? [], [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const refresh = () => void queryClient.invalidateQueries({ queryKey: keys.notifications });

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      notificationsApi
        .markRead(n.id)
        .then(refresh)
        .catch(() => undefined);
    }
    if ((n.type === "match" || n.type === "message") && n.data.conversationId) {
      navigation.navigate("Conversation", { conversationId: n.data.conversationId });
    } else if (n.type === "like") {
      navigation.navigate("Discover");
    }
  };

  return (
    <Screen>
      <Header
        title="Activité"
        large
        right={
          unread > 0 ? (
            <Button
              label="Tout lire"
              variant="ghost"
              size="md"
              onPress={() =>
                notificationsApi
                  .markAllRead()
                  .then(refresh)
                  .catch(() => undefined)
              }
            />
          ) : undefined
        }
      />
      {query.isPending ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon="notifications-outline" title="Rien de neuf pour l'instant" message="Tes nouveaux matchs, messages et likes apparaîtront ici." />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(n) => n.id}
          contentContainerStyle={{ gap: spacing.xs, paddingBottom: spacing.xl }}
          refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
          onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
          renderItem={({ item }) => (
            <Pressable
              testID="notification-row"
              accessibilityRole="button"
              accessibilityLabel={`${item.title}. ${item.body}${item.isRead ? "" : ". Non lue"}`}
              onPress={() => void open(item)}
              style={({ pressed }) => ({
                flexDirection: "row",
                gap: spacing.md,
                alignItems: "center",
                padding: spacing.md,
                borderRadius: radii.lg,
                backgroundColor: item.isRead ? colors.surface : colors.primarySoft,
                opacity: pressed ? 0.75 : 1
              })}
            >
              <View
                style={{
                  width: 44,
                  height: 44,
                  borderRadius: 22,
                  backgroundColor: item.isRead ? colors.surfaceAlt : colors.primary,
                  alignItems: "center",
                  justifyContent: "center"
                }}
              >
                <Ionicons name={icons[item.type]} size={20} color={item.isRead ? colors.textMuted : colors.onPrimary} />
              </View>
              <View style={{ flex: 1, gap: 2 }}>
                <Text variant="bodyStrong">{item.title}</Text>
                <Text tone="muted" variant="caption">
                  {item.body}
                </Text>
              </View>
              <Text variant="caption" tone="subtle">
                {formatRelative(item.createdAt)}
              </Text>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}
