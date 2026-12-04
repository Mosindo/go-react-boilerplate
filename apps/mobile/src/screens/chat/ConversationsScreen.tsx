import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { errorMessage } from "../../api/client";
import type { Conversation } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { useConversations } from "../../features/chat/hooks";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, CountBadge, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../ui";
import { shortTimestamp } from "../../utils/format";

export default function ConversationsScreen() {
  const { colors } = useTheme();
  const { user } = useAuth();
  const navigation = useNavigation<NavigationProp<AppStackParamList>>();
  const query = useConversations();

  const all = useMemo(() => query.data?.pages.flatMap((p) => p.conversations) ?? [], [query.data]);
  const newMatches = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);
  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

  if (query.isPending) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  const header = (
    <View style={styles.headerBlock}>
      <Text variant="title" style={styles.title}>
        Matchs
      </Text>
      {newMatches.length ? (
        <View style={styles.newMatches}>
          <Text variant="label" tone="muted" weight="600">
            Nouveaux matchs
          </Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.carousel}>
            {newMatches.map((c) => (
              <Pressable
                key={c.id}
                onPress={() => open(c)}
                style={styles.matchItem}
                accessibilityRole="button"
                accessibilityLabel={`Écrire à ${c.peer.firstName}`}
              >
                <Avatar uri={c.peer.photoUrl} name={c.peer.firstName} size={72} ring />
                <Text variant="label" numberOfLines={1}>
                  {c.peer.firstName}
                </Text>
              </Pressable>
            ))}
          </ScrollView>
        </View>
      ) : null}
      {threads.length ? (
        <Text variant="label" tone="muted" weight="600">
          Messages
        </Text>
      ) : null}
    </View>
  );

  return (
    <Screen contentStyle={styles.noPad}>
      <FlatList
        data={threads}
        keyExtractor={(c) => c.id}
        ListHeaderComponent={header}
        contentContainerStyle={styles.list}
        refreshControl={
          <RefreshControl
            refreshing={query.isRefetching}
            onRefresh={() => void query.refetch()}
            tintColor={colors.primary}
          />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        onEndReachedThreshold={0.4}
        ListEmptyComponent={
          newMatches.length ? null : (
            <EmptyState
              icon="heart-half-outline"
              title="Pas encore de match"
              message="Likez des profils dans Découvrir : quand c'est réciproque, la conversation apparaît ici."
            />
          )
        }
        renderItem={({ item }) => {
          const mine = item.lastMessage?.senderId === user?.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              onPress={() => open(item)}
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
            >
              <Avatar uri={item.peer.photoUrl} name={item.peer.firstName} size={56} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text weight={unread ? "700" : "600"} numberOfLines={1} style={styles.flex}>
                    {item.peer.firstName}
                  </Text>
                  <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                    {item.lastMessage ? shortTimestamp(item.lastMessage.createdAt) : ""}
                  </Text>
                </View>
                <View style={styles.rowTop}>
                  <Text
                    tone={unread ? "default" : "muted"}
                    weight={unread ? "600" : "400"}
                    numberOfLines={1}
                    style={styles.flex}
                  >
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.body}
                  </Text>
                  <CountBadge count={item.unreadCount} />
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
  noPad: { paddingHorizontal: 0 },
  list: { paddingBottom: 24, maxWidth: 720, width: "100%", alignSelf: "center", flexGrow: 1 },
  headerBlock: { paddingHorizontal: 20, gap: 12, paddingBottom: 4 },
  title: { paddingTop: 8 },
  newMatches: { gap: 10 },
  carousel: { gap: 16, paddingVertical: 4 },
  matchItem: { alignItems: "center", gap: 6, width: 80 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingHorizontal: 20, paddingVertical: 12 },
  rowText: { flex: 1, gap: 4 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: 8 },
  flex: { flex: 1 }
});
