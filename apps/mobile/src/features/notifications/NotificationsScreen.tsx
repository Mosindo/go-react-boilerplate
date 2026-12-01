import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { markAllNotificationsRead, markNotificationRead } from "../../api/notifications";
import { queryKeys } from "../../api/queryKeys";
import type { AppNotification } from "../../api/types";
import { formatRelative } from "../../lib/format";
import type { TabScreenProps } from "../../navigation/types";
import { useNotifications } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

export function NotificationsScreen({ navigation }: TabScreenProps<"Activity">) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const query = useNotifications();

  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.notifications });

  const open = async (n: AppNotification) => {
    if (!n.isRead) {
      await markNotificationRead(n.id).catch(() => undefined);
      void refresh();
    }
    if (n.type === "match" && n.data.matchId) {
      navigation.navigate("Chat", { matchId: n.data.matchId });
    }
  };

  if (query.isLoading) return <LoadingState />;
  if (query.error) return <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  const items = query.data?.notifications ?? [];
  const unread = query.data?.unreadCount ?? 0;

  return (
    <Screen testID="notifications-screen">
      <Header
        right={
          unread > 0 ? (
            <Button
              compact
              label="Tout lire"
              onPress={() => void markAllNotificationsRead().then(refresh)}
              testID="notifications-read-all"
              variant="ghost"
            />
          ) : null
        }
        title="Activité"
      />
      {items.length === 0 ? (
        <EmptyState
          icon="notifications-outline"
          message="Vos nouveaux matchs apparaîtront ici."
          title="Rien de neuf pour l'instant"
        />
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={items}
          keyExtractor={(n) => n.id}
          refreshControl={
            <RefreshControl
              onRefresh={() => void query.refetch()}
              refreshing={query.isRefetching}
              tintColor={theme.colors.primary}
            />
          }
          renderItem={({ item }) => (
            <Pressable
              accessibilityRole="button"
              onPress={() => void open(item)}
              style={({ pressed }) => [
                styles.row,
                !item.isRead ? styles.unread : null,
                pressed ? styles.pressed : null
              ]}
              testID={`notification-${item.type}`}
            >
              <View style={styles.icon}>
                <Ionicons
                  color={theme.colors.primary}
                  name={item.type === "match" ? "heart" : "notifications"}
                  size={20}
                />
              </View>
              <View style={styles.flex}>
                <Text variant="label">{item.title}</Text>
                <Text color="textMuted">{item.body}</Text>
                <Text color="textSubtle" variant="caption">
                  {formatRelative(item.createdAt)}
                </Text>
              </View>
              {!item.isRead ? <View accessibilityLabel="Non lu" style={styles.dot} /> : null}
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    list: { paddingBottom: t.spacing.xxl, width: "100%", maxWidth: 640, alignSelf: "center" },
    row: {
      flexDirection: "row",
      gap: t.spacing.sm,
      paddingHorizontal: t.spacing.lg,
      paddingVertical: t.spacing.sm,
      alignItems: "center"
    },
    unread: { backgroundColor: t.colors.primarySoft },
    pressed: { opacity: 0.7 },
    icon: {
      width: 40,
      height: 40,
      borderRadius: 20,
      backgroundColor: t.colors.surface,
      alignItems: "center",
      justifyContent: "center",
      borderWidth: 1,
      borderColor: t.colors.border
    },
    flex: { flex: 1, gap: 2 },
    dot: { width: 10, height: 10, borderRadius: 5, backgroundColor: t.colors.primary }
  });
