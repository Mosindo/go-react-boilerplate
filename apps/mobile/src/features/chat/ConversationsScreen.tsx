import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import type { Conversation } from "../../api/types";
import { relativeTime } from "../../lib/format";
import type { AppStackParamList, MainTabParamList } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { flattenConversations, useConversations } from "../../state/queries";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

type Props = CompositeScreenProps<BottomTabScreenProps<MainTabParamList, "Chats">, NativeStackScreenProps<AppStackParamList>>;

export function ConversationsScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const { user } = useAuth();
  const query = useConversations();
  const all = flattenConversations(query.data?.pages);
  const fresh = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);
  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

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
        <ErrorState onAction={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen testID="conversations-screen">
      <Header title="Messages" />
      <FlatList
        data={threads}
        keyExtractor={(c) => c.id}
        refreshControl={<RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />}
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        contentContainerStyle={all.length === 0 ? styles.grow : styles.list}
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
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${c.peer.firstName}`}
                    onPress={() => open(c)}
                    style={styles.freshItem}
                    testID={`new-match-${c.peer.firstName}`}
                  >
                    <Avatar uri={mediaUrl(c.peer.photos[0]?.url)} name={c.peer.firstName} size={68} ring />
                    <Text variant="caption" weight="600" numberOfLines={1}>
                      {c.peer.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
            </View>
          ) : null
        }
        ListEmptyComponent={
          fresh.length === 0 ? (
            <EmptyState
              icon="chatbubbles-outline"
              title="Aucune conversation"
              message="Quand vous matchez avec quelqu'un, la conversation apparaît ici."
              actionLabel="Découvrir des profils"
              onAction={() => navigation.navigate("Discover")}
            />
          ) : (
            <Text tone="muted" align="center" style={styles.hint}>
              Lancez la conversation avec l’un de vos matchs !
            </Text>
          )
        }
        renderItem={({ item }) => {
          const last = item.lastMessage;
          const mine = last?.senderUserId === user?.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceAlt } : null]}
              testID={`conversation-${item.peer.firstName}`}
            >
              <Avatar uri={mediaUrl(item.peer.photos[0]?.url)} name={item.peer.firstName} size={56} />
              <View style={styles.rowCopy}>
                <View style={styles.rowTop}>
                  <Text weight={unread ? "700" : "600"} numberOfLines={1} style={styles.flex}>
                    {item.peer.firstName}
                  </Text>
                  {last ? (
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {relativeTime(last.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text tone={unread ? "default" : "muted"} weight={unread ? "600" : "400"} numberOfLines={1} style={styles.flex}>
                    {mine ? "Vous : " : ""}
                    {last?.body}
                  </Text>
                  {unread ? (
                    <View style={[styles.unread, { backgroundColor: colors.primary }]}>
                      <Text variant="caption" weight="700" tone="onPrimary">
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
    </Screen>
  );
}

const styles = StyleSheet.create({
  grow: { flexGrow: 1 },
  list: { paddingBottom: spacing.xl },
  freshWrap: { gap: spacing.sm, marginBottom: spacing.md },
  fresh: { gap: spacing.md, paddingVertical: spacing.xs },
  freshItem: { alignItems: "center", gap: 6, width: 76 },
  hint: { marginTop: spacing.xl },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingVertical: spacing.sm, paddingHorizontal: spacing.xs, borderRadius: radii.md },
  rowCopy: { flex: 1, gap: 2 },
  rowTop: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  flex: { flex: 1 },
  unread: { minWidth: 22, height: 22, borderRadius: 11, paddingHorizontal: 6, alignItems: "center", justifyContent: "center" }
});
