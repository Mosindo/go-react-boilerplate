import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { listMatches } from "../../api/matches";
import { queryKeys } from "../../api/queryKeys";
import type { MatchSummary } from "../../api/types";
import type { TabScreenProps } from "../../navigation/types";
import { useRealtimeConnected } from "../../realtime/state";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Avatar, Badge, EmptyState, ErrorState, Loading, Screen, Text } from "../../shared/ui";
import { formatListTime, truncate } from "../../utils/format";

export default function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const { colors, spacing, radii } = useTheme();
  const { me } = useSession();
  const connected = useRealtimeConnected();
  const matchesQuery = useQuery({
    queryKey: queryKeys.matches,
    queryFn: () => listMatches(),
    refetchInterval: connected ? false : 15_000
  });

  const open = (match: MatchSummary) => navigation.navigate("Conversation", { matchId: match.id, name: match.user.firstName });

  if (matchesQuery.isPending) {
    return (
      <Screen testID="matches-screen">
        <Loading label="Loading your matches…" />
      </Screen>
    );
  }
  if (matchesQuery.isError) {
    return (
      <Screen testID="matches-screen">
        <ErrorState message={errorMessage(matchesQuery.error)} onRetry={() => void matchesQuery.refetch()} />
      </Screen>
    );
  }

  const matches = matchesQuery.data;
  const fresh = matches.filter((match) => !match.lastMessage);
  const conversations = matches.filter((match) => match.lastMessage);

  return (
    <Screen testID="matches-screen" contentStyle={{ paddingHorizontal: 0, paddingBottom: 0 }}>
      <FlatList
        data={conversations}
        keyExtractor={(item) => item.id}
        refreshControl={<RefreshControl refreshing={matchesQuery.isRefetching} onRefresh={() => void matchesQuery.refetch()} tintColor={colors.accent} />}
        contentContainerStyle={{ paddingBottom: spacing.xxl, flexGrow: 1 }}
        ListHeaderComponent={
          <View>
            <Text variant="title" style={{ paddingHorizontal: spacing.xl, paddingVertical: spacing.sm }}>
              Matches
            </Text>
            {fresh.length > 0 ? (
              <>
                <Text variant="label" tone="muted" style={{ paddingHorizontal: spacing.xl, marginBottom: spacing.sm }}>
                  New matches
                </Text>
                <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ paddingHorizontal: spacing.xl, gap: spacing.md }}>
                  {fresh.map((match) => (
                    <Pressable
                      key={match.id}
                      accessibilityRole="button"
                      accessibilityLabel={`Say hello to ${match.user.firstName}`}
                      onPress={() => open(match)}
                      style={styles.freshItem}
                      testID={`match-row-${match.id}`}
                    >
                      <View style={[styles.freshRing, { borderColor: colors.accent, borderRadius: radii.pill }]}>
                        <Avatar photo={match.user.photo} name={match.user.firstName} size={68} />
                      </View>
                      <Text variant="caption" numberOfLines={1} style={{ marginTop: spacing.xxs }}>
                        {match.user.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
              </>
            ) : null}
            {conversations.length > 0 ? (
              <Text variant="label" tone="muted" style={{ paddingHorizontal: spacing.xl, marginTop: spacing.lg, marginBottom: spacing.xs }}>
                Conversations
              </Text>
            ) : null}
          </View>
        }
        ListEmptyComponent={
          fresh.length === 0 ? (
            <EmptyState
              glyph="♡"
              title="No matches yet"
              message="When you and someone like each other, you'll find them here."
              actionLabel="Start discovering"
              onAction={() => navigation.navigate("Discover")}
            />
          ) : (
            <Text tone="muted" align="center" style={{ marginTop: spacing.xxl, paddingHorizontal: spacing.xl }}>
              Tap a new match above to start the conversation.
            </Text>
          )
        }
        renderItem={({ item }) => {
          const last = item.lastMessage;
          const mine = last?.senderUserId === me?.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`Conversation with ${item.user.firstName}${unread ? `, ${item.unreadCount} unread` : ""}`}
              onPress={() => open(item)}
              testID={`match-row-${item.id}`}
              style={({ pressed }) => [styles.row, { paddingHorizontal: spacing.xl, paddingVertical: spacing.sm }, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
            >
              <Avatar photo={item.user.photo} name={item.user.firstName} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text variant="label" style={styles.flex} numberOfLines={1}>
                    {item.user.firstName}
                  </Text>
                  {last ? (
                    <Text variant="caption" tone={unread ? "accent" : "subtle"}>
                      {formatListTime(last.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text tone={unread ? "default" : "muted"} numberOfLines={1} style={[styles.flex, unread ? styles.bold : null]}>
                    {last ? `${mine ? "You: " : ""}${truncate(last.body, 80)}` : ""}
                  </Text>
                  {unread ? <Badge label={String(item.unreadCount)} /> : null}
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
  freshItem: { alignItems: "center", width: 76 },
  freshRing: { borderWidth: 2, padding: 2 },
  row: { flexDirection: "row", alignItems: "center", gap: 14 },
  rowText: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: 8 },
  flex: { flex: 1 },
  bold: { fontWeight: "600" }
});
