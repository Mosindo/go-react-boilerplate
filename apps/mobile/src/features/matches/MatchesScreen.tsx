import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Match } from "../../api/types";
import { formatListTime } from "../../lib/format";
import type { TabScreenProps } from "../../navigation/types";
import { useMatches } from "../../state/matching";
import { useSession } from "../../state/session";
import { useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, Header, LoadingState, Screen, SectionTitle, Text } from "../../ui";

export default function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const matches = useMatches();
  const session = useSession();
  const { colors, spacing } = useTheme();
  const all = (matches.data?.pages ?? []).flat();
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);

  const open = (m: Match) =>
    navigation.navigate("Chat", { conversationId: m.conversationId, matchId: m.id, name: m.peer.firstName });

  let body: React.ReactNode;
  if (matches.isPending) body = <LoadingState />;
  else if (matches.isError) body = <ErrorState message={errorMessage(matches.error)} onRetry={() => void matches.refetch()} />;
  else if (all.length === 0)
    body = (
      <EmptyState
        icon="chatbubbles-outline"
        title="Pas encore de match"
        body="Quand l'intérêt est réciproque, vous pourrez discuter ici."
        actionLabel="Découvrir des profils"
        onAction={() => navigation.navigate("Discover")}
        testID="matches-empty"
      />
    );
  else
    body = (
      <FlatList
        data={conversations}
        keyExtractor={(m) => m.id}
        onEndReached={() => {
          if (matches.hasNextPage && !matches.isFetchingNextPage) void matches.fetchNextPage();
        }}
        onEndReachedThreshold={0.4}
        refreshControl={<RefreshControl refreshing={matches.isRefetching} onRefresh={() => void matches.refetch()} tintColor={colors.accent} />}
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View>
              <SectionTitle>Nouveaux matchs</SectionTitle>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: spacing.md, paddingVertical: 4 }}>
                {fresh.map((m) => (
                  <Pressable
                    key={m.id}
                    accessibilityRole="button"
                    accessibilityLabel={`Nouveau match avec ${m.peer.firstName}. Écrire un message`}
                    onPress={() => open(m)}
                    style={styles.freshItem}
                    testID={`new-match-${m.peer.firstName}`}
                  >
                    <Avatar url={m.peer.photo?.url} name={m.peer.firstName} size={72} ring />
                    <Text variant="label" numberOfLines={1}>
                      {m.peer.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
              {conversations.length > 0 ? <SectionTitle>Messages</SectionTitle> : null}
            </View>
          ) : conversations.length > 0 ? (
            <SectionTitle>Messages</SectionTitle>
          ) : null
        }
        renderItem={({ item }) => {
          const last = item.lastMessage;
          const mine = last?.senderId === session?.user.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, { opacity: pressed ? 0.7 : 1, borderBottomColor: colors.border }]}
              testID={`conversation-${item.peer.firstName}`}
            >
              <Avatar url={item.peer.photo?.url} name={item.peer.firstName} size={56} />
              <View style={styles.flex}>
                <View style={styles.rowTop}>
                  <Text variant="subheading" numberOfLines={1} style={styles.flex}>
                    {item.peer.firstName}
                  </Text>
                  {last ? (
                    <Text variant="caption" tone={unread ? "accent" : "subtle"}>
                      {formatListTime(last.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text variant="body" tone={unread ? "default" : "muted"} weight={unread ? "600" : undefined} numberOfLines={1} style={styles.flex}>
                    {mine ? "Vous : " : ""}
                    {last?.content}
                  </Text>
                  {unread ? (
                    <View style={[styles.badge, { backgroundColor: colors.accent }]}>
                      <Text variant="caption" tone="onAccent" weight="700">
                        {item.unreadCount}
                      </Text>
                    </View>
                  ) : null}
                </View>
              </View>
            </Pressable>
          );
        }}
      />
    );

  return (
    <Screen testID="matches-screen">
      <Header title="Messages" large />
      <View style={styles.flex}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  freshItem: { alignItems: "center", gap: 6, width: 80 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 12, borderBottomWidth: StyleSheet.hairlineWidth },
  rowTop: { flexDirection: "row", alignItems: "center", gap: 8 },
  badge: { minWidth: 22, height: 22, borderRadius: 11, alignItems: "center", justifyContent: "center", paddingHorizontal: 6 }
});
