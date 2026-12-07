import { useNavigation } from "@react-navigation/native";
import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import type { Conversation } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { formatListTime } from "../../lib/format";
import { useAuth } from "../../state/AuthProvider";
import { useConversations } from "../../state/queries";
import { useRealtime } from "../../state/RealtimeProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

export function ConversationsScreen() {
  const navigation = useNavigation();
  const { user } = useAuth();
  const { status } = useRealtime();
  const { colors, spacing } = useTheme();
  const query = useConversations(status === "online");

  const open = (c: Conversation) =>
    navigation.navigate("Chat", {
      conversationId: c.id,
      peerName: c.peer.firstName,
      peerUserId: c.peer.userId,
      matchId: c.matchId,
      peerPhotoUrl: c.peer.photoUrl
    });

  if (query.isLoading) {
    return (
      <Screen>
        <Header title="Messages" />
        <Loading />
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

  const all = query.data ?? [];
  const fresh = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);

  if (all.length === 0) {
    return (
      <Screen testID="conversations-screen">
        <Header title="Messages" />
        <EmptyState
          icon="chatbubbles-outline"
          title="Pas encore de match"
          body="Quand une personne que vous aimez vous aime aussi, vous pourrez discuter ici."
          actionLabel="Découvrir des profils"
          onAction={() => navigation.navigate("Tabs", { screen: "Discover" })}
        />
      </Screen>
    );
  }

  return (
    <Screen padded={false} testID="conversations-screen">
      <View style={{ paddingHorizontal: spacing.lg }}>
        <Header title="Messages" subtitle={status === "online" ? undefined : "Reconnexion…"} />
      </View>
      <FlatList
        data={threads}
        keyExtractor={(c) => c.id}
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={colors.primary} />
        }
        ListHeaderComponent={
          fresh.length > 0 ? (
            <View style={{ gap: spacing.sm, paddingBottom: spacing.md }}>
              <Text variant="label" tone="muted" style={{ paddingHorizontal: spacing.lg }}>
                Nouveaux matchs
              </Text>
              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                contentContainerStyle={{ gap: spacing.md, paddingHorizontal: spacing.lg }}
              >
                {fresh.map((c) => (
                  <Pressable
                    key={c.id}
                    testID={`new-match-${c.peer.firstName}`}
                    accessibilityRole="button"
                    accessibilityLabel={`Écrire à ${c.peer.firstName}`}
                    onPress={() => open(c)}
                    style={styles.fresh}
                  >
                    <Avatar uri={c.peer.photoUrl} name={c.peer.firstName} size={68} ring />
                    <Text variant="caption" numberOfLines={1}>
                      {c.peer.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
            </View>
          ) : null
        }
        ListEmptyComponent={
          <Text tone="muted" center style={{ padding: spacing.xl }}>
            Envoyez le premier message à vos nouveaux matchs !
          </Text>
        }
        renderItem={({ item }) => {
          const mine = item.lastMessage?.senderUserId === user?.id;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              testID={`conversation-${item.peer.firstName}`}
              accessibilityRole="button"
              accessibilityLabel={`Conversation avec ${item.peer.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, { paddingHorizontal: spacing.lg, opacity: pressed ? 0.7 : 1 }]}
            >
              <Avatar uri={item.peer.photoUrl} name={item.peer.firstName} size={56} />
              <View style={styles.flex}>
                <View style={styles.line}>
                  <Text weight={unread ? "700" : "600"} numberOfLines={1} style={styles.flex}>
                    {item.peer.firstName}
                  </Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {formatListTime(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.line}>
                  <Text
                    variant="label"
                    tone={unread ? "default" : "muted"}
                    numberOfLines={1}
                    style={styles.flex}
                    weight={unread ? "600" : "400"}
                  >
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.content}
                  </Text>
                  {unread ? (
                    <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                      <Text variant="caption" weight="700" style={{ color: colors.onPrimary }}>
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
  fresh: { alignItems: "center", gap: 6, width: 72 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 10 },
  line: { flexDirection: "row", alignItems: "center", gap: 8 },
  badge: { minWidth: 22, height: 22, borderRadius: 11, paddingHorizontal: 6, alignItems: "center", justifyContent: "center" }
});
