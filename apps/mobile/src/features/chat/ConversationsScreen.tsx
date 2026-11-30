import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { useNavigation } from "@react-navigation/native";
import { chatApi } from "../../api/endpoints";
import type { Conversation } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { shortTime } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

export function ConversationsScreen() {
  const navigation = useNavigation();
  const { user } = useAuth();
  const { colors } = useTheme();
  const { connected } = useRealtime();
  const query = useQuery({
    queryKey: queryKeys.conversations,
    queryFn: chatApi.conversations,
    // Realtime keeps this fresh; slow polling is only a fallback.
    refetchInterval: connected ? false : 20_000
  });

  const newMatches = (query.data ?? []).filter((c) => !c.lastMessage);
  const threads = (query.data ?? []).filter((c) => c.lastMessage);

  const open = (c: Conversation) => navigation.navigate("Chat", { matchId: c.matchId });

  return (
    <Screen testID="matches-screen">
      <Header large title="Matchs" />
      {query.isPending ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : query.data.length === 0 ? (
        <EmptyState
          icon="chatbubbles-outline"
          message="Vos matchs apparaîtront ici. Likez des profils qui vous plaisent pour commencer."
          title="Aucun match pour l'instant"
        />
      ) : (
        <FlatList
          ListHeaderComponent={
            newMatches.length > 0 ? (
              <View style={styles.newSection}>
                <Text tone="muted" variant="label">
                  Nouveaux matchs
                </Text>
                <ScrollView contentContainerStyle={styles.newRow} horizontal showsHorizontalScrollIndicator={false}>
                  {newMatches.map((c) => (
                    <Pressable
                      accessibilityLabel={`Nouveau match avec ${c.profile.firstName}. Écrire`}
                      accessibilityRole="button"
                      key={c.matchId}
                      onPress={() => open(c)}
                      style={styles.newItem}
                      testID={`new-match-${c.profile.firstName}`}
                    >
                      <View style={[styles.ring, { borderColor: colors.primary }]}>
                        <Avatar photo={c.profile.photos[0]} size={64} />
                      </View>
                      <Text numberOfLines={1} variant="caption">
                        {c.profile.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
                {threads.length > 0 ? (
                  <Text tone="muted" variant="label">
                    Messages
                  </Text>
                ) : null}
              </View>
            ) : null
          }
          contentContainerStyle={styles.list}
          data={threads}
          keyExtractor={(c) => c.matchId}
          refreshControl={<RefreshControl onRefresh={() => query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => {
            const mine = item.lastMessage?.senderId === user?.id;
            const unread = item.unreadCount > 0;
            return (
              <Pressable
                accessibilityLabel={`Conversation avec ${item.profile.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
                accessibilityRole="button"
                onPress={() => open(item)}
                style={({ pressed }) => [styles.thread, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
                testID={`conversation-${item.profile.firstName}`}
              >
                <Avatar photo={item.profile.photos[0]} size={56} />
                <View style={styles.threadText}>
                  <View style={styles.threadTop}>
                    <Text numberOfLines={1} style={styles.flex} variant="label">
                      {item.profile.firstName}
                    </Text>
                    {item.lastMessage ? (
                      <Text tone={unread ? "primary" : "subtle"} variant="caption">
                        {shortTime(item.lastMessage.createdAt)}
                      </Text>
                    ) : null}
                  </View>
                  <View style={styles.threadTop}>
                    <Text
                      numberOfLines={1}
                      style={[styles.flex, unread ? { fontWeight: "700" } : null]}
                      tone={unread ? "default" : "muted"}
                    >
                      {mine ? "Vous : " : ""}
                      {item.lastMessage?.body}
                    </Text>
                    {unread ? (
                      <View style={[styles.unread, { backgroundColor: colors.primary }]}>
                        <Text style={{ color: colors.onPrimary, fontSize: 11, lineHeight: 14 }} variant="label">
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
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: {
    paddingHorizontal: 12,
    paddingBottom: 24
  },
  newSection: {
    gap: 12,
    paddingHorizontal: 8,
    paddingBottom: 8
  },
  newRow: {
    gap: 14
  },
  newItem: {
    alignItems: "center",
    gap: 6,
    width: 76
  },
  ring: {
    borderWidth: 2,
    borderRadius: 999,
    padding: 2
  },
  thread: {
    flexDirection: "row",
    alignItems: "center",
    gap: 14,
    padding: 10,
    borderRadius: 16
  },
  threadText: {
    flex: 1,
    gap: 4
  },
  threadTop: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8
  },
  flex: {
    flex: 1
  },
  unread: {
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 5
  }
});
