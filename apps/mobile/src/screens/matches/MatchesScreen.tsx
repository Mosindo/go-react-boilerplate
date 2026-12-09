import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import type { Conversation } from "../../api/types";
import { formatConversationTime } from "../../lib/format";
import { useAppNavigation } from "../../navigation/hooks";
import { useAuth } from "../../state/AuthProvider";
import { useConversations } from "../../state/hooks";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, Badge, EmptyState, ErrorState, LoadingState, Screen, Text } from "../../ui";

export default function MatchesScreen() {
  const navigation = useAppNavigation();
  const { colors } = useTheme();
  const { user } = useAuth();
  const { data, isLoading, isError, refetch, isRefetching } = useConversations();

  if (isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (isError || !data) {
    return (
      <Screen>
        <ErrorState onRetry={refetch} />
      </Screen>
    );
  }

  const fresh = data.filter((c) => !c.lastMessage);
  const threads = data.filter((c) => c.lastMessage);
  const open = (c: Conversation) => navigation.navigate("Chat", { conversationId: c.id });

  return (
    <Screen contentStyle={styles.noPad} testID="matches-screen">
      <View style={styles.header}>
        <Text variant="title">Matchs</Text>
      </View>
      {data.length === 0 ? (
        <EmptyState
          icon="heart-half-outline"
          message="Quand un like est réciproque, la conversation apparaît ici."
          testID="matches-empty"
          title="Pas encore de match"
        />
      ) : (
        <FlatList
          ListHeaderComponent={
            fresh.length > 0 ? (
              <View style={styles.section}>
                <Text tone="muted" variant="label">
                  Nouveaux matchs
                </Text>
                <ScrollView contentContainerStyle={styles.freshRow} horizontal showsHorizontalScrollIndicator={false}>
                  {fresh.map((c) => (
                    <Pressable
                      accessibilityLabel={`Écrire à ${c.other.firstName}`}
                      accessibilityRole="button"
                      key={c.id}
                      onPress={() => open(c)}
                      style={styles.freshItem}
                      testID={`new-match-${c.other.userId}`}
                    >
                      <View style={[styles.ring, { borderColor: colors.primary }]}>
                        <Avatar size={68} uri={c.other.photoUrl} />
                      </View>
                      <Text numberOfLines={1} variant="label">
                        {c.other.firstName}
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
          keyExtractor={(c) => c.id}
          refreshControl={<RefreshControl onRefresh={refetch} refreshing={isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => {
            const mine = item.lastMessage?.senderId === user?.id;
            const unread = item.unreadCount > 0;
            return (
              <Pressable
                accessibilityRole="button"
                onPress={() => open(item)}
                style={({ pressed }) => [styles.row, { backgroundColor: pressed ? colors.surfaceAlt : "transparent" }]}
                testID={`conversation-${item.other.userId}`}
              >
                <Avatar label={item.other.firstName} size={56} uri={item.other.photoUrl} />
                <View style={styles.flex}>
                  <View style={styles.rowTop}>
                    <Text numberOfLines={1} style={styles.flex} variant="heading">
                      {item.other.firstName}
                    </Text>
                    {item.lastMessage ? (
                      <Text tone="subtle" variant="caption">
                        {formatConversationTime(item.lastMessage.createdAt)}
                      </Text>
                    ) : null}
                  </View>
                  <View style={styles.rowTop}>
                    <Text
                      numberOfLines={1}
                      style={styles.flex}
                      tone={unread ? "default" : "muted"}
                      variant={unread ? "label" : "body"}
                    >
                      {mine ? "Vous : " : ""}
                      {item.lastMessage?.body}
                    </Text>
                    <Badge count={item.unreadCount} />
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
  noPad: { paddingHorizontal: 0 },
  header: { paddingHorizontal: spacing.lg },
  section: { gap: spacing.sm, paddingHorizontal: spacing.lg, paddingBottom: spacing.sm },
  freshRow: { gap: spacing.md, paddingVertical: spacing.xs },
  freshItem: { alignItems: "center", gap: 6, width: 78 },
  ring: { borderWidth: 2, borderRadius: 40, padding: 3 },
  list: { paddingBottom: spacing.xl },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    borderRadius: radii.md
  },
  rowTop: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  flex: { flex: 1 }
});
