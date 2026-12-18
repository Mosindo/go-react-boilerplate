import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import type { Conversation } from "../../api/types";
import { useConversations } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { TabScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { Avatar, EmptyState, ErrorState, LoadingState, Screen, Text, colors, radii, spacing } from "../../shared/ui";
import { formatListDate } from "../../utils/format";

export default function ChatsScreen({ navigation }: TabScreenProps<"Chats">) {
  const { connected } = useRealtime();
  const { user } = useAuth();
  const { data, isLoading, isError, refetch, isRefetching } = useConversations(!connected);

  const open = (c: Conversation) =>
    navigation.navigate("ChatThread", { userId: c.user.userId, firstName: c.user.firstName, photoUrl: c.user.photoUrl });

  let body: React.ReactNode;
  if (isLoading) {
    body = <LoadingState />;
  } else if (isError || !data) {
    body = <ErrorState message="Impossible de charger vos conversations." onRetry={() => void refetch()} />;
  } else if (data.chats.length === 0) {
    body = (
      <EmptyState
        actionLabel="Découvrir des profils"
        icon="chatbubbles-outline"
        message="Quand un like est réciproque, la conversation apparaît ici."
        onAction={() => navigation.navigate("Discover")}
        title="Pas encore de match"
      />
    );
  } else {
    const fresh = data.chats.filter((c) => !c.lastMessage);
    const conversations = data.chats.filter((c) => c.lastMessage);
    body = (
      <FlatList
        ListEmptyComponent={
          <Text center style={styles.hint} tone="muted">
            Envoyez le premier message à vos nouveaux matchs !
          </Text>
        }
        ListHeaderComponent={
          fresh.length ? (
            <View style={styles.freshWrap}>
              <Text tone="muted" variant="eyebrow">
                Nouveaux matchs
              </Text>
              <ScrollView contentContainerStyle={styles.freshRow} horizontal showsHorizontalScrollIndicator={false}>
                {fresh.map((c) => (
                  <Pressable
                    accessibilityLabel={`Écrire à ${c.user.firstName}`}
                    accessibilityRole="button"
                    key={c.matchId}
                    onPress={() => open(c)}
                    style={styles.fresh}
                    testID={`new-match-${c.user.userId}`}
                  >
                    <Avatar name={c.user.firstName} ring size={68} uri={c.user.photoUrl} />
                    <Text numberOfLines={1} variant="caption">
                      {c.user.firstName}
                    </Text>
                  </Pressable>
                ))}
              </ScrollView>
              {conversations.length ? (
                <Text style={styles.sectionTitle} tone="muted" variant="eyebrow">
                  Messages
                </Text>
              ) : null}
            </View>
          ) : null
        }
        contentContainerStyle={styles.list}
        data={conversations}
        keyExtractor={(c) => c.matchId}
        refreshControl={<RefreshControl onRefresh={() => void refetch()} refreshing={isRefetching} tintColor={colors.primary} />}
        renderItem={({ item }) => {
          const unread = item.unreadCount > 0;
          const mine = item.lastMessage?.senderUserId === user?.id;
          return (
            <Pressable
              accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
              accessibilityRole="button"
              onPress={() => open(item)}
              style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
              testID={`chat-row-${item.user.userId}`}
            >
              <Avatar name={item.user.firstName} size={56} uri={item.user.photoUrl} />
              <View style={styles.rowText}>
                <View style={styles.rowTop}>
                  <Text style={unread ? styles.bold : null}>{item.user.firstName}</Text>
                  {item.lastMessage ? (
                    <Text tone="subtle" variant="caption">
                      {formatListDate(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={styles.rowTop}>
                  <Text numberOfLines={1} style={styles.preview} tone={unread ? "default" : "muted"} variant="caption">
                    {mine ? "Vous : " : ""}
                    {item.lastMessage?.content}
                  </Text>
                  {unread ? (
                    <View style={styles.badge}>
                      <Text style={styles.badgeText} variant="caption">
                        {item.unreadCount > 9 ? "9+" : item.unreadCount}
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
  }

  return (
    <Screen testID="chats-screen">
      <View style={styles.header}>
        <Text variant="title">Messages</Text>
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { paddingHorizontal: spacing.xl, paddingTop: spacing.md, paddingBottom: spacing.sm },
  list: { paddingHorizontal: spacing.lg, paddingBottom: spacing.xxxl, width: "100%", maxWidth: 640, alignSelf: "center" },
  freshWrap: { gap: spacing.md, paddingTop: spacing.sm },
  freshRow: { gap: spacing.lg, paddingVertical: spacing.xs },
  fresh: { alignItems: "center", gap: spacing.xs, width: 76 },
  sectionTitle: { marginTop: spacing.md },
  hint: { marginTop: spacing.xl },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.md, paddingVertical: spacing.md },
  pressed: { opacity: 0.7 },
  rowText: {
    flex: 1,
    gap: 4,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
    paddingBottom: spacing.md
  },
  rowTop: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: spacing.sm },
  preview: { flex: 1 },
  bold: { fontWeight: "700" },
  badge: {
    minWidth: 22,
    height: 22,
    borderRadius: radii.pill,
    backgroundColor: colors.primary,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 6
  },
  badgeText: { color: colors.onPrimary, fontWeight: "700" }
});
