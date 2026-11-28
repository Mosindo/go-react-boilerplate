import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { MatchSummary } from "../../api/types";
import type { AppStackParamList, TabParamList } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { useMatches } from "../../state/queries";
import { Avatar, EmptyState, ErrorState, LoadingState, Screen, Text, colors, radii, spacing } from "../../ui";
import { formatRelative, truncate } from "../../utils/format";

type Props = CompositeScreenProps<BottomTabScreenProps<TabParamList, "Matches">, NativeStackScreenProps<AppStackParamList>>;

export default function MatchesScreen({ navigation }: Props) {
  const { user } = useAuth();
  const query = useMatches();
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.matches) ?? [], [query.data]);
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);

  const open = (m: MatchSummary) =>
    navigation.navigate("Chat", {
      conversationId: m.conversationId,
      matchId: m.matchId,
      userId: m.user.id,
      firstName: m.user.firstName,
      photoUrl: m.user.photoUrl
    });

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
    <Screen edges={["top"]} padded={false} testID="matches-screen">
      <FlatList
        data={conversations}
        keyExtractor={(m) => m.matchId}
        refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
        }}
        onEndReachedThreshold={0.4}
        contentContainerStyle={styles.list}
        ListHeaderComponent={
          <View style={styles.headerBlock}>
            <Text variant="title" style={styles.padded}>
              Matchs
            </Text>
            {fresh.length > 0 ? (
              <View style={styles.freshBlock}>
                <Text variant="overline" tone="subtle" style={styles.padded}>
                  Nouveaux matchs
                </Text>
                <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.freshRow}>
                  {fresh.map((m) => (
                    <Pressable
                      key={m.matchId}
                      onPress={() => open(m)}
                      accessibilityRole="button"
                      accessibilityLabel={`Écrire à ${m.user.firstName}`}
                      style={styles.freshItem}
                      testID={`new-match-${m.user.firstName}`}
                    >
                      <Avatar name={m.user.firstName} photoUrl={m.user.photoUrl} size={68} ring />
                      <Text variant="caption" numberOfLines={1}>
                        {m.user.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
              </View>
            ) : null}
            {conversations.length > 0 ? (
              <Text variant="overline" tone="subtle" style={styles.padded}>
                Conversations
              </Text>
            ) : null}
          </View>
        }
        ListEmptyComponent={
          fresh.length === 0 ? (
            <EmptyState
              icon="heart-circle-outline"
              title="Pas encore de match"
              message="Quand une personne que vous aimez vous aime aussi, elle apparaîtra ici."
              actionLabel="Découvrir des profils"
              onAction={() => navigation.navigate("Discover")}
            />
          ) : (
            <Text tone="muted" style={styles.padded}>
              Lancez la conversation avec vos nouveaux matchs !
            </Text>
          )
        }
        renderItem={({ item }) => {
          const mine = item.lastMessage?.senderId === user?.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              onPress={() => open(item)}
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
              testID={`conversation-${item.user.firstName}`}
            >
              <Avatar name={item.user.firstName} photoUrl={item.user.photoUrl} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text variant="bodyStrong">{item.user.firstName}</Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone="subtle">
                      {formatRelative(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <Text tone={unread ? "default" : "muted"} numberOfLines={1} style={unread ? styles.unreadText : null}>
                  {mine ? "Vous : " : ""}
                  {truncate(item.lastMessage?.body ?? "", 80)}
                </Text>
              </View>
              {unread ? (
                <View style={styles.badge}>
                  <Text variant="caption" tone="onPrimary" style={styles.badgeText}>
                    {item.unreadCount > 99 ? "99+" : item.unreadCount}
                  </Text>
                </View>
              ) : null}
            </Pressable>
          );
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: spacing.xxl, flexGrow: 1 },
  padded: { paddingHorizontal: spacing.lg },
  headerBlock: { gap: spacing.sm, paddingTop: spacing.sm, paddingBottom: spacing.xs },
  freshBlock: { gap: spacing.sm, marginBottom: spacing.sm },
  freshRow: { paddingHorizontal: spacing.lg, gap: spacing.md },
  freshItem: { alignItems: "center", gap: 6, width: 72 },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.md, paddingHorizontal: spacing.lg, paddingVertical: spacing.sm },
  pressed: { backgroundColor: colors.surface },
  rowText: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", justifyContent: "space-between", alignItems: "center" },
  unreadText: { fontWeight: "600" },
  badge: {
    minWidth: 22,
    height: 22,
    borderRadius: radii.pill,
    backgroundColor: colors.primary,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 6
  },
  badgeText: { fontWeight: "700" }
});
