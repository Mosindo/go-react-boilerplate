import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { chatApi } from "../../api/endpoints";
import type { Conversation } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { keys, useConversations } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, confirm, EmptyState, ErrorState, Header, LoadingState, Photo, Screen, Text, showToast } from "../../ui";
import { formatRelative } from "../../utils/format";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function MatchesScreen() {
  const { colors } = useTheme();
  const navigation = useNavigation<Nav>();
  const client = useQueryClient();
  const { user } = useAuth();
  const query = useConversations();

  const all = useMemo(() => query.data?.pages.flatMap((p) => p.conversations) ?? [], [query.data]);
  const fresh = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);

  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

  const hide = async (c: Conversation) => {
    const ok = await confirm({
      title: "Supprimer la conversation ?",
      message: `L'historique sera masqué de votre côté uniquement. ${c.profile.firstName} reste dans vos matchs si vous lui écrivez à nouveau.`,
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (!ok) {
      return;
    }
    try {
      await chatApi.hide(c.id);
      void client.invalidateQueries({ queryKey: keys.conversations });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  if (query.isLoading) {
    return (
      <Screen>
        <Header title="Messages" />
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen>
        <Header title="Messages" />
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen>
      <Header title="Messages" />
      <FlatList
        data={threads}
        keyExtractor={(c) => c.id}
        contentContainerStyle={threads.length === 0 && fresh.length === 0 ? styles.emptyContainer : styles.list}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
        }
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) {
            void query.fetchNextPage();
          }
        }}
        onEndReachedThreshold={0.4}
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View style={styles.freshWrap}>
              <Text variant="label" tone="muted">
                Nouveaux matchs
              </Text>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.fresh}>
                {fresh.map((c) => (
                  <Pressable
                    key={c.id}
                    testID={`new-match-${c.profile.firstName}`}
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${c.profile.firstName}`}
                    onPress={() => open(c)}
                    style={styles.freshItem}
                  >
                    <Photo url={c.profile.photos[0]?.url} style={[styles.freshPhoto, { borderColor: colors.primary }]} />
                    <Text variant="label" numberOfLines={1}>
                      {c.profile.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
              {threads.length > 0 ? (
                <Text variant="label" tone="muted">
                  Conversations
                </Text>
              ) : null}
            </View>
          ) : null
        }
        ListEmptyComponent={
          fresh.length === 0 ? (
            <EmptyState
              icon="chatbubbles-outline"
              title="Pas encore de match"
              message="Quand l'intérêt est réciproque, vous pourrez discuter ici. Continuez à découvrir !"
              actionLabel="Découvrir des profils"
              onAction={() => navigation.navigate("Tabs", { screen: "Discover" })}
            />
          ) : (
            <Text tone="subtle" center style={styles.hint}>
              Touchez un nouveau match pour lancer la conversation.
            </Text>
          )
        }
        renderItem={({ item }) => {
          const unread = item.unreadCount > 0;
          const mine = item.lastMessage?.senderId === user?.id;
          return (
            <Pressable
              testID={`conversation-${item.profile.firstName}`}
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.profile.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              onPress={() => open(item)}
              onLongPress={() => void hide(item)}
              style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceAlt } : null]}
            >
              <Avatar url={item.profile.photos[0]?.url} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text weight={unread ? "700" : "600"} numberOfLines={1} style={styles.flex}>
                    {item.profile.firstName}
                  </Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {formatRelative(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text tone={unread ? "default" : "muted"} numberOfLines={1} style={styles.flex}>
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.body}
                  </Text>
                  {unread ? (
                    <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                      <Text variant="caption" tone="onPrimary" weight="800">
                        {item.unreadCount > 99 ? "99+" : item.unreadCount}
                      </Text>
                    </View>
                  ) : null}
                </View>
              </View>
            </Pressable>
          );
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  list: { paddingBottom: spacing.xxl },
  emptyContainer: { flexGrow: 1 },
  freshWrap: { paddingHorizontal: spacing.lg, gap: spacing.sm, marginBottom: spacing.sm },
  fresh: { gap: spacing.md, paddingVertical: spacing.xs },
  freshItem: { width: 76, alignItems: "center", gap: 6 },
  freshPhoto: { width: 72, height: 90, borderRadius: radii.md, borderWidth: 2 },
  hint: { padding: spacing.xl },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm
  },
  rowText: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  badge: { minWidth: 22, height: 22, borderRadius: 11, paddingHorizontal: 6, alignItems: "center", justifyContent: "center" }
});
