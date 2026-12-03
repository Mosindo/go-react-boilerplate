import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { useInfiniteQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { matchesApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { Match } from "../../api/types";
import { useMe } from "../../auth/AuthProvider";
import { shortRelative } from "../../lib/format";
import { useRealtimeConnected } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Avatar, EmptyState, ErrorState, Header, LoadingState, Screen } from "../../ui";

export default function MatchesScreen() {
  const t = useTheme();
  const navigation = useNavigation();
  const connected = useRealtimeConnected();
  const myId = useMe().data?.user.id;
  const matches = useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => matchesApi.list(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor ?? undefined,
    refetchInterval: connected ? false : 20_000
  });
  const items = matches.data?.pages.flatMap((p) => p.items) ?? [];
  const fresh = items.filter((m) => !m.lastMessage);
  const conversations = items.filter((m) => m.lastMessage);
  const open = (m: Match) => navigation.navigate("Chat", { matchId: m.id });

  let body: React.ReactNode;
  if (matches.isPending) {
    body = <LoadingState />;
  } else if (matches.isError) {
    body = <ErrorState message={errorMessage(matches.error)} onRetry={() => matches.refetch()} />;
  } else if (items.length === 0) {
    body = (
      <EmptyState
        actionLabel="Découvrir des profils"
        body="Quand l'intérêt est réciproque, vous pourrez discuter ici."
        icon="chatbubbles-outline"
        onAction={() => navigation.navigate("Tabs", { screen: "Discover" })}
        testID="matches-empty"
        title="Pas encore de match"
      />
    );
  } else {
    body = (
      <FlatList
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View style={styles.freshWrap}>
              <AppText tone="subtle" variant="caption">
                NOUVEAUX MATCHS
              </AppText>
              <ScrollView contentContainerStyle={styles.fresh} horizontal showsHorizontalScrollIndicator={false}>
                {fresh.map((m) => (
                  <Pressable
                    accessibilityLabel={`Nouveau match avec ${m.user.firstName}. Envoyer un message`}
                    accessibilityRole="button"
                    key={m.id}
                    onPress={() => open(m)}
                    style={styles.freshItem}
                    testID={`match-${m.id}`}
                  >
                    <View style={[styles.ring, { borderColor: t.colors.primary }]}>
                      <Avatar name={m.user.firstName} size={64} url={m.user.photos[0]?.url} />
                    </View>
                    <AppText numberOfLines={1} variant="label">
                      {m.user.firstName}
                    </AppText>
                  </Pressable>
                ))}
              </ScrollView>
              {conversations.length > 0 ? (
                <AppText tone="subtle" variant="caption">
                  MESSAGES
                </AppText>
              ) : null}
            </View>
          ) : null
        }
        contentContainerStyle={styles.list}
        data={conversations}
        keyExtractor={(m) => m.id}
        onEndReached={() => matches.hasNextPage && !matches.isFetchingNextPage && matches.fetchNextPage()}
        onEndReachedThreshold={0.4}
        refreshControl={
          <RefreshControl
            onRefresh={() => matches.refetch()}
            refreshing={matches.isRefetching}
            tintColor={t.colors.primary}
          />
        }
        renderItem={({ item }) => <ConversationRow match={item} myId={myId} onPress={() => open(item)} />}
      />
    );
  }

  return (
    <Screen padded={false} testID="matches-screen">
      <Header title="Messages" />
      <View style={styles.fill}>{body}</View>
    </Screen>
  );
}

function ConversationRow({ match, myId, onPress }: { match: Match; myId?: string; onPress: () => void }) {
  const t = useTheme();
  const last = match.lastMessage;
  const unread = match.unreadCount > 0;
  const preview = last ? `${last.senderId === myId ? "Vous : " : ""}${last.body}` : "";
  return (
    <Pressable
      accessibilityLabel={`Conversation avec ${match.user.firstName}${unread ? `, ${match.unreadCount} non lus` : ""}`}
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [styles.row, { backgroundColor: pressed ? t.colors.surfaceAlt : "transparent" }]}
      testID={`match-${match.id}`}
    >
      <Avatar name={match.user.firstName} size={56} url={match.user.photos[0]?.url} />
      <View style={styles.rowText}>
        <View style={styles.rowTop}>
          <AppText numberOfLines={1} style={styles.flexShrink} variant="heading">
            {match.user.firstName}
          </AppText>
          {last ? (
            <AppText tone={unread ? "primary" : "subtle"} variant="caption">
              {shortRelative(last.createdAt)}
            </AppText>
          ) : null}
        </View>
        <View style={styles.rowTop}>
          <AppText
            numberOfLines={1}
            style={[styles.flexShrink, unread && { fontWeight: "700" }]}
            tone={unread ? "default" : "muted"}
          >
            {preview}
          </AppText>
          {unread ? (
            <View style={[styles.unread, { backgroundColor: t.colors.primary }]}>
              <AppText style={{ color: t.colors.onPrimary, fontSize: 11, fontWeight: "800" }}>
                {match.unreadCount}
              </AppText>
            </View>
          ) : null}
        </View>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  list: { paddingBottom: 32 },
  freshWrap: { gap: 10, paddingHorizontal: 20, paddingTop: 4, paddingBottom: 8 },
  fresh: { gap: 14, paddingVertical: 4 },
  freshItem: { alignItems: "center", width: 74, gap: 6 },
  ring: { borderWidth: 2, borderRadius: 36, padding: 2 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingHorizontal: 20, paddingVertical: 12 },
  rowText: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 },
  flexShrink: { flexShrink: 1 },
  unread: {
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5
  }
});
