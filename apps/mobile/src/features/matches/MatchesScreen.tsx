import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useInfiniteQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { matchingApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { Match } from "../../api/types";
import { Avatar, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../components";
import { conversationTime } from "../../domain/format";
import type { MainStackParamList } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme/ThemeProvider";

const PAGE = 30;

export function useMatches() {
  return useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => matchingApi.matches(pageParam, PAGE),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.hasMore ? pages.length * PAGE : undefined)
  });
}

export function MatchesScreen() {
  const { colors, spacing } = useTheme();
  const { user } = useSession();
  const navigation = useNavigation<NavigationProp<MainStackParamList>>();
  const query = useMatches();
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.matches) ?? [], [query.data]);
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);

  const open = (m: Match) =>
    navigation.navigate("Chat", { matchId: m.id, userId: m.user.userId, firstName: m.user.firstName, photoUrl: m.user.photoUrl });

  if (query.isLoading) {
    return (
      <Screen>
        <Title />
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen>
        <Title />
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }
  if (all.length === 0) {
    return (
      <Screen testID="matches-screen">
        <Title />
        <EmptyState
          icon="heart-half-outline"
          title="Pas encore de match"
          message="Quand vous vous plaisez mutuellement avec quelqu'un, la conversation s'ouvre ici."
          actionLabel="Découvrir des profils"
          onAction={() => navigation.navigate("Tabs")}
        />
      </Screen>
    );
  }

  return (
    <Screen testID="matches-screen" padded={false}>
      <View style={{ paddingHorizontal: spacing.lg }}>
        <Title />
      </View>
      <FlatList
        data={conversations}
        keyExtractor={(m) => m.id}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        onEndReachedThreshold={0.4}
        ListHeaderComponent={
          fresh.length ? (
            <View style={{ marginBottom: spacing.md }}>
              <Text variant="micro" color="textMuted" style={{ paddingHorizontal: spacing.lg, marginBottom: spacing.sm }}>
                Nouveaux matchs
              </Text>
              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                contentContainerStyle={{ paddingHorizontal: spacing.lg }}
              >
                {fresh.map((m) => (
                  <Pressable
                    key={m.id}
                    onPress={() => open(m)}
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${m.user.firstName}`}
                    style={[styles.fresh, { marginRight: spacing.md }]}
                    testID={`new-match-${m.user.firstName}`}
                  >
                    <View style={[styles.freshRing, { borderColor: colors.primary }]}>
                      <Avatar name={m.user.firstName} photoUrl={m.user.photoUrl} size={64} />
                    </View>
                    <Text variant="caption" numberOfLines={1} style={{ marginTop: 6 }}>
                      {m.user.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
            </View>
          ) : null
        }
        ListEmptyComponent={
          <Text color="textMuted" align="center" style={{ marginTop: spacing.lg, paddingHorizontal: spacing.xl }}>
            Lancez la conversation avec l’un de vos nouveaux matchs !
          </Text>
        }
        renderItem={({ item }) => <ConversationRow match={item} myId={user?.id} onPress={() => open(item)} />}
      />
    </Screen>
  );
}

function Title() {
  const { spacing } = useTheme();
  return (
    <Text variant="title" style={{ paddingVertical: spacing.sm }}>
      Matchs
    </Text>
  );
}

function ConversationRow({ match, myId, onPress }: { match: Match; myId?: string; onPress: () => void }) {
  const { colors, spacing } = useTheme();
  const unread = match.unreadCount > 0;
  const fromMe = match.lastMessage?.senderId === myId;
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={`Conversation avec ${match.user.firstName}${unread ? `, ${match.unreadCount} non lus` : ""}`}
      testID={`conversation-${match.user.firstName}`}
      style={({ pressed }) => [
        styles.row,
        {
          paddingHorizontal: spacing.lg,
          paddingVertical: spacing.sm,
          backgroundColor: pressed ? colors.surfaceMuted : "transparent"
        }
      ]}
    >
      <Avatar name={match.user.firstName} photoUrl={match.user.photoUrl} size={56} />
      <View style={[styles.flex, { marginLeft: spacing.md }]}>
        <View style={styles.rowBetween}>
          <Text variant="bodyStrong" numberOfLines={1} style={styles.flex}>
            {match.user.firstName}
          </Text>
          {match.lastMessage ? (
            <Text variant="caption" color={unread ? "primary" : "textSubtle"}>
              {conversationTime(match.lastMessage.createdAt)}
            </Text>
          ) : null}
        </View>
        <View style={styles.rowBetween}>
          <Text
            variant="caption"
            color={unread ? "text" : "textMuted"}
            numberOfLines={1}
            style={[styles.flex, unread ? styles.bold : null]}
          >
            {fromMe ? "Vous : " : ""}
            {match.lastMessage?.body}
          </Text>
          {unread ? (
            <View style={[styles.badge, { backgroundColor: colors.primary }]}>
              <Text variant="micro" style={{ color: colors.onPrimary }}>
                {match.unreadCount > 9 ? "9+" : match.unreadCount}
              </Text>
            </View>
          ) : null}
        </View>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  row: { flexDirection: "row", alignItems: "center" },
  rowBetween: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  bold: { fontWeight: "700" },
  fresh: { alignItems: "center", width: 72 },
  freshRing: { borderWidth: 2, borderRadius: 36, padding: 2 },
  badge: {
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5,
    marginLeft: 8
  }
});
