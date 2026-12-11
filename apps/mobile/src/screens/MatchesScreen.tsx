import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { mediaUrl } from "../api/config";
import type { Conversation } from "../api/types";
import { useAuth } from "../hooks/useAuth";
import { useConversations } from "../hooks/queries";
import type { TabScreenProps } from "../navigation/types";
import { EmptyView, ErrorView } from "../shared/feedback";
import { shortDate } from "../shared/format/time";
import { Avatar, Loader, Text, colors, radii, spacing } from "../shared/ui";

export default function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const { user } = useAuth();
  const query = useConversations();
  const all = useMemo(() => (query.data?.pages ?? []).flatMap((p) => p.conversations), [query.data]);
  const fresh = all.filter((c) => !c.lastMessage);
  const threads = all.filter((c) => c.lastMessage);

  const open = (c: Conversation) =>
    navigation.navigate("Chat", { matchId: c.matchId, userId: c.user.userId, name: c.user.firstName, photoUrl: c.user.photoUrl });

  const header = (
    <View style={styles.headerBlock}>
      <Text variant="title" weight="bold">
        Messages
      </Text>
      {fresh.length > 0 ? (
        <View style={styles.freshBlock}>
          <Text tone="muted" variant="eyebrow" weight="bold">
            Nouveaux matchs
          </Text>
          <ScrollView contentContainerStyle={styles.freshRow} horizontal showsHorizontalScrollIndicator={false}>
            {fresh.map((c) => (
              <Pressable accessibilityLabel={`Écrire à ${c.user.firstName}`} key={c.matchId} onPress={() => open(c)} style={styles.freshItem} testID={`new-match-${c.user.firstName}`}>
                <Avatar name={c.user.firstName} size={72} style={styles.freshAvatar} uri={mediaUrl(c.user.photoUrl)} />
                <Text numberOfLines={1} variant="caption" weight="semibold">
                  {c.user.firstName}
                </Text>
              </Pressable>
            ))}
          </ScrollView>
        </View>
      ) : null}
      {threads.length > 0 ? (
        <Text tone="muted" variant="eyebrow" weight="bold">
          Conversations
        </Text>
      ) : null}
    </View>
  );

  return (
    <SafeAreaView edges={["top", "left", "right"]} style={styles.safe} testID="matches-screen">
      {query.isLoading ? (
        <Loader fullScreen />
      ) : query.isError ? (
        <View style={styles.padded}>
          <ErrorView message="Impossible de charger vos conversations." onAction={() => void query.refetch()} />
        </View>
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={threads}
          keyExtractor={(c) => c.matchId}
          ListEmptyComponent={
            fresh.length === 0 ? (
              <EmptyView
                actionLabel="Découvrir des profils"
                message="Quand un intérêt est réciproque, le match apparaît ici et vous pouvez discuter."
                onAction={() => navigation.navigate("Discover")}
                title="Pas encore de match"
              />
            ) : (
              <Text tone="muted">Envoyez le premier message à vos nouveaux matchs !</Text>
            )
          }
          ListHeaderComponent={header}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) {
              void query.fetchNextPage();
            }
          }}
          onEndReachedThreshold={0.4}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => {
            const last = item.lastMessage;
            const mine = last?.senderId === user?.id;
            const unread = item.unreadCount > 0;
            return (
              <Pressable
                accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? ", messages non lus" : ""}`}
                onPress={() => open(item)}
                style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
                testID={`conversation-${item.user.firstName}`}
              >
                <Avatar name={item.user.firstName} size={56} uri={mediaUrl(item.user.photoUrl)} />
                <View style={styles.rowCopy}>
                  <View style={styles.rowTop}>
                    <Text weight="bold">{item.user.firstName}</Text>
                    {last ? (
                      <Text tone={unread ? "primary" : "subtle"} variant="caption">
                        {shortDate(last.createdAt)}
                      </Text>
                    ) : null}
                  </View>
                  <View style={styles.rowTop}>
                    <Text numberOfLines={1} style={styles.preview} tone={unread ? "default" : "muted"} weight={unread ? "semibold" : "regular"}>
                      {mine ? `Vous : ${last?.body ?? ""}` : last?.body}
                    </Text>
                    {unread ? (
                      <View style={styles.unread}>
                        <Text tone="inverse" variant="caption" weight="bold">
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
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background
  },
  padded: {
    padding: spacing.lg
  },
  list: {
    padding: spacing.lg,
    gap: spacing.xs,
    width: "100%",
    maxWidth: 720,
    alignSelf: "center"
  },
  headerBlock: {
    gap: spacing.lg,
    marginBottom: spacing.sm
  },
  freshBlock: {
    gap: spacing.sm
  },
  freshRow: {
    gap: spacing.md
  },
  freshItem: {
    alignItems: "center",
    width: 76,
    gap: spacing.xxs
  },
  freshAvatar: {
    borderWidth: 2,
    borderColor: colors.primary
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingVertical: spacing.sm,
    borderRadius: radii.md
  },
  pressed: {
    backgroundColor: colors.surface
  },
  rowCopy: {
    flex: 1,
    gap: 2
  },
  rowTop: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: spacing.sm
  },
  preview: {
    flex: 1
  },
  unread: {
    minWidth: 22,
    height: 22,
    borderRadius: 11,
    paddingHorizontal: 6,
    backgroundColor: colors.primary,
    alignItems: "center",
    justifyContent: "center"
  }
});
