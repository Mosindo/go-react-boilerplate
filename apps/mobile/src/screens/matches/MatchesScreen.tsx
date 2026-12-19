import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/errors";
import type { MatchSummary } from "../../api/types";
import { useMatches } from "../../hooks/queries";
import { formatListTime } from "../../lib/format";
import type { MainStackParamList, TabParamList } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useSession } from "../../session/SessionProvider";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

type Props = CompositeScreenProps<
  BottomTabScreenProps<TabParamList, "Matches">,
  NativeStackScreenProps<MainStackParamList>
>;

export default function MatchesScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const { user } = useSession();
  const { connected } = useRealtime();
  const query = useMatches(connected ? false : 15_000);
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.matches) ?? [], [query.data]);
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);
  const open = (m: MatchSummary) => navigation.navigate("Chat", { matchId: m.id });

  if (query.isPending) {
    return (
      <Screen header={<Header large title="Messages" />}>
        <Loading />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen header={<Header large title="Messages" />}>
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      </Screen>
    );
  }
  if (all.length === 0) {
    return (
      <Screen header={<Header large title="Messages" />}>
        <EmptyState
          testID="matches-empty"
          icon="heart-half-outline"
          title="Pas encore de match"
          body="Quand une personne que vous aimez vous aime aussi, vous pourrez discuter ici."
          actionLabel="Découvrir des profils"
          onAction={() => navigation.navigate("Tabs", { screen: "Discover" })}
        />
      </Screen>
    );
  }

  return (
    <Screen padded={false} header={<Header large title="Messages" />} testID="matches-screen">
      <FlatList
        data={conversations}
        keyExtractor={(m) => m.id}
        refreshControl={
          <RefreshControl
            refreshing={query.isRefetching}
            onRefresh={() => query.refetch()}
            tintColor={colors.primary}
          />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && query.fetchNextPage()}
        onEndReachedThreshold={0.4}
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View style={styles.freshWrap}>
              <Text variant="overline" tone="subtle" style={styles.sectionTitle}>
                Nouveaux matchs
              </Text>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.freshRow}>
                {fresh.map((m) => (
                  <Pressable
                    key={m.id}
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${m.peer.firstName}`}
                    testID={`new-match-${m.peer.firstName}`}
                    onPress={() => open(m)}
                    style={styles.freshItem}
                  >
                    <View style={[styles.ring, { borderColor: colors.primary }]}>
                      <Avatar uri={m.peer.photoUrl} name={m.peer.firstName} size={68} />
                    </View>
                    <Text variant="label" numberOfLines={1}>
                      {m.peer.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
              {conversations.length > 0 ? (
                <Text variant="overline" tone="subtle" style={styles.sectionTitle}>
                  Conversations
                </Text>
              ) : null}
            </View>
          ) : null
        }
        renderItem={({ item }) => {
          const unread = item.unreadCount > 0;
          const mine = item.lastMessage?.senderId === user?.id;
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              testID={`conversation-${item.peer.firstName}`}
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
            >
              <Avatar uri={item.peer.photoUrl} name={item.peer.firstName} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text variant="label" style={styles.flex} numberOfLines={1}>
                    {item.peer.firstName}
                  </Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {formatListTime(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text
                    tone={unread ? "default" : "muted"}
                    numberOfLines={1}
                    style={[styles.flex, unread ? styles.bold : null]}
                  >
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.body}
                  </Text>
                  {unread ? (
                    <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                      <Text variant="caption" style={{ color: colors.onPrimary, fontWeight: "700" }}>
                        {item.unreadCount > 9 ? "9+" : item.unreadCount}
                      </Text>
                    </View>
                  ) : null}
                </View>
              </View>
            </Pressable>
          );
        }}
        ListEmptyComponent={
          <Text tone="muted" center style={styles.hint}>
            Dites bonjour à vos nouveaux matchs !
          </Text>
        }
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  bold: { fontWeight: "600" },
  freshWrap: { gap: spacing.sm, paddingTop: spacing.xs },
  sectionTitle: { paddingHorizontal: spacing.lg },
  freshRow: { paddingHorizontal: spacing.lg, gap: spacing.md, paddingBottom: spacing.sm },
  freshItem: { alignItems: "center", gap: 6, width: 78 },
  ring: { borderWidth: 2.5, borderRadius: 40, padding: 2 },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm
  },
  rowText: { flex: 1, gap: 3 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  badge: {
    minWidth: 22,
    height: 22,
    borderRadius: radii.pill,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 6
  },
  hint: { padding: spacing.xl }
});
