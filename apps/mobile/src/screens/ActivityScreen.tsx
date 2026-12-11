import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { notificationsApi } from "../api/dating";
import type { AppNotification } from "../api/types";
import { useConversations, useNotifications } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import type { TabScreenProps } from "../navigation/types";
import { EmptyView, ErrorView } from "../shared/feedback";
import { shortDate } from "../shared/format/time";
import { Button, Loader, Text, colors, radii, spacing } from "../shared/ui";

export default function ActivityScreen({ navigation }: TabScreenProps<"Activity">) {
  const queryClient = useQueryClient();
  const query = useNotifications();
  const conversations = useConversations();
  const items = useMemo(() => (query.data?.pages ?? []).flatMap((p) => p.notifications), [query.data]);
  const unread = query.data?.pages[0]?.unreadCount ?? 0;

  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.notifications });

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      await notificationsApi.markRead(n.id).catch(() => undefined);
      void refresh();
    }
    const matchId = n.data.matchId;
    if (!matchId) {
      return;
    }
    const conv = (conversations.data?.pages ?? []).flatMap((p) => p.conversations).find((c) => c.matchId === matchId);
    if (conv) {
      navigation.navigate("Chat", { matchId, userId: conv.user.userId, name: conv.user.firstName, photoUrl: conv.user.photoUrl });
    } else {
      navigation.navigate("Matches");
    }
  };

  return (
    <SafeAreaView edges={["top", "left", "right"]} style={styles.safe} testID="activity-screen">
      <View style={styles.header}>
        <Text variant="title" weight="bold">
          Activité
        </Text>
        {unread > 0 ? (
          <Button
            label="Tout marquer comme lu"
            onPress={() => void notificationsApi.markAllRead().then(refresh)}
            size="sm"
            testID="activity-read-all"
            variant="ghost"
          />
        ) : null}
      </View>
      {query.isLoading ? (
        <Loader fullScreen />
      ) : query.isError ? (
        <View style={styles.padded}>
          <ErrorView message="Impossible de charger vos notifications." onAction={() => void query.refetch()} />
        </View>
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={items}
          keyExtractor={(n) => n.id}
          ListEmptyComponent={<EmptyView message="Vos nouveaux matchs et messages apparaîtront ici." title="Rien de neuf pour le moment" />}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) {
              void query.fetchNextPage();
            }
          }}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => (
            <Pressable
              accessibilityLabel={`${item.title}. ${item.body}`}
              onPress={() => void open(item)}
              style={({ pressed }) => [styles.item, !item.isRead ? styles.unread : null, pressed ? styles.pressed : null]}
              testID={`notification-${item.type}`}
            >
              <View style={styles.icon}>
                <Ionicons color={colors.primary} name={item.type === "match" ? "sparkles" : "chatbubble-ellipses"} size={20} />
              </View>
              <View style={styles.copy}>
                <Text weight={item.isRead ? "medium" : "bold"}>{item.title}</Text>
                <Text tone="muted">{item.body}</Text>
              </View>
              <Text tone="subtle" variant="caption">
                {shortDate(item.createdAt)}
              </Text>
            </Pressable>
          )}
        />
      )}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background
  },
  header: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.lg,
    width: "100%",
    maxWidth: 720,
    alignSelf: "center"
  },
  padded: {
    padding: spacing.lg
  },
  list: {
    padding: spacing.lg,
    gap: spacing.sm,
    width: "100%",
    maxWidth: 720,
    alignSelf: "center"
  },
  item: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    padding: spacing.md,
    borderRadius: radii.lg,
    backgroundColor: colors.backgroundElevated,
    borderWidth: 1,
    borderColor: colors.border
  },
  unread: {
    borderColor: colors.primaryBorder,
    backgroundColor: colors.surfaceAccent
  },
  pressed: {
    opacity: 0.85
  },
  icon: {
    width: 40,
    height: 40,
    borderRadius: 20,
    backgroundColor: colors.primarySoft,
    alignItems: "center",
    justifyContent: "center"
  },
  copy: {
    flex: 1,
    gap: 2
  }
});
