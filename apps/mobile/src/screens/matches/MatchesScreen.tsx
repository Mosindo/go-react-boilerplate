import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { useMatches, useMyProfile } from "../../api/hooks";
import type { MatchSummary } from "../../api/types";
import { listTime } from "../../lib/format";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, ErrorState, LoadingState, MessageState, Screen, Text } from "../../ui";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function MatchesScreen() {
  const t = useTheme();
  const navigation = useNavigation<Nav>();
  const me = useMyProfile();
  const query = useMatches();
  const all = useMemo(() => query.data?.pages.flatMap((p) => p.matches) ?? [], [query.data]);
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);
  const open = (m: MatchSummary) => navigation.navigate("Chat", { matchId: m.id });

  if (query.isLoading) {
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
    <View style={{ gap: t.spacing.md, paddingBottom: t.spacing.sm }}>
      <Text variant="title" style={{ paddingTop: t.spacing.sm }}>
        Matches
      </Text>
      {fresh.length > 0 ? (
        <View style={{ gap: t.spacing.sm }}>
          <Text variant="overline" tone="subtle">
            New matches
          </Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: t.spacing.md }}>
            {fresh.map((m) => (
              <Pressable
                key={m.id}
                accessibilityRole="button"
                accessibilityLabel={`Start a conversation with ${m.user.firstName}`}
                onPress={() => open(m)}
                style={{ alignItems: "center", gap: 6, width: 76 }}
                testID={`new-match-${m.user.firstName}`}
              >
                <View style={{ padding: 2, borderRadius: 40, borderWidth: 2, borderColor: t.colors.primary }}>
                  <Avatar path={m.user.photoUrl} size={66} />
                </View>
                <Text variant="caption" numberOfLines={1}>
                  {m.user.firstName}
                </Text>
              </Pressable>
            ))}
          </ScrollView>
        </View>
      ) : null}
      {conversations.length > 0 ? (
        <Text variant="overline" tone="subtle">
          Conversations
        </Text>
      ) : null}
    </View>
  );

  return (
    <Screen>
      <FlatList
        data={conversations}
        keyExtractor={(m) => m.id}
        ListHeaderComponent={header}
        ListEmptyComponent={
          fresh.length === 0 ? (
            <MessageState
              icon="heart-outline"
              title="No matches yet"
              message="When someone you like likes you back, they'll appear here."
              actionLabel={me.data?.isComplete ? undefined : "Complete my profile"}
              onAction={() => navigation.navigate("EditProfile")}
            />
          ) : (
            <Text tone="muted" style={{ paddingVertical: t.spacing.lg }}>
              Say hello to your new matches — the first message is often the hardest.
            </Text>
          )
        }
        refreshControl={
          <RefreshControl refreshing={query.isRefetching} onRefresh={() => void query.refetch()} tintColor={t.colors.primary} />
        }
        onEndReached={() => query.hasNextPage && !query.isFetchingNextPage && void query.fetchNextPage()}
        onEndReachedThreshold={0.4}
        contentContainerStyle={{ flexGrow: 1, paddingBottom: t.spacing.xl }}
        renderItem={({ item }) => {
          const fromMe = item.lastMessage?.senderId !== item.user.userId;
          const unread = item.unreadCount > 0;
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`Conversation with ${item.user.firstName}${unread ? `, ${item.unreadCount} unread` : ""}`}
              onPress={() => open(item)}
              style={({ pressed }) => ({
                flexDirection: "row",
                alignItems: "center",
                gap: t.spacing.md,
                paddingVertical: t.spacing.sm,
                opacity: pressed ? 0.7 : 1
              })}
              testID={`conversation-${item.user.firstName}`}
            >
              <Avatar path={item.user.photoUrl} size={56} />
              <View style={{ flex: 1, gap: 2 }}>
                <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
                  <Text variant="label" style={{ fontSize: 16 }}>
                    {item.user.firstName}
                  </Text>
                  {item.lastMessage ? (
                    <Text variant="caption" tone={unread ? "primary" : "subtle"}>
                      {listTime(item.lastMessage.createdAt)}
                    </Text>
                  ) : null}
                </View>
                <View style={{ flexDirection: "row", alignItems: "center", gap: t.spacing.xs }}>
                  <Text tone={unread ? "default" : "muted"} numberOfLines={1} style={{ flex: 1, fontWeight: unread ? "600" : "400" }}>
                    {fromMe ? "You: " : ""}
                    {item.lastMessage?.body}
                  </Text>
                  {unread ? (
                    <View
                      style={{
                        minWidth: 22,
                        height: 22,
                        borderRadius: 11,
                        paddingHorizontal: 6,
                        backgroundColor: t.colors.primary,
                        alignItems: "center",
                        justifyContent: "center"
                      }}
                    >
                      <Text variant="caption" style={{ color: t.colors.onPrimary, fontWeight: "700" }}>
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
