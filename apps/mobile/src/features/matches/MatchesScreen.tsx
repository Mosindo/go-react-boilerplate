import React, { useMemo } from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import type { MatchSummary } from "../../api/types";
import { relativeLabel } from "../../lib/format";
import type { RootStackParamList } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useTheme } from "../../theme";
import { Avatar, EmptyState, ErrorState, Loading, Screen, Text } from "../../ui";
import { useMatches } from "./hooks";

export function MatchesScreen() {
  const navigation = useNavigation<NativeStackNavigationProp<RootStackParamList>>();
  const { me } = useAuth();
  const { colors, spacing, radii } = useTheme();
  const query = useMatches();
  const all = useMemo(() => query.data?.pages.flat() ?? [], [query.data]);
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);
  const open = (m: MatchSummary) => navigation.navigate("Chat", { matchId: m.id });

  if (query.isLoading) {
    return <Loading />;
  }
  if (query.isError) {
    return <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  }

  return (
    <Screen padded={false}>
      <View style={{ paddingHorizontal: spacing.lg, paddingVertical: spacing.sm }}>
        <Text accessibilityRole="header" serif variant="title">
          Vos matchs
        </Text>
      </View>
      {all.length === 0 ? (
        <EmptyState icon="heart-half-outline" message="Quand quelqu'un vous plaît et que c'est réciproque, vous le retrouverez ici." title="Pas encore de match" />
      ) : (
        <FlatList
          contentContainerStyle={{ paddingBottom: 110 }}
          data={conversations}
          keyExtractor={(m) => m.id}
          ListEmptyComponent={
            <Text align="center" style={{ padding: spacing.xl }} tone="muted">
              Lancez la conversation avec vos nouveaux matchs !
            </Text>
          }
          ListHeaderComponent={
            fresh.length > 0 ? (
              <View style={{ gap: spacing.sm, paddingBottom: spacing.md }}>
                <Text style={{ paddingHorizontal: spacing.lg }} tone="muted" variant="overline">
                  Nouveaux matchs
                </Text>
                <ScrollView contentContainerStyle={{ gap: spacing.md, paddingHorizontal: spacing.lg }} horizontal showsHorizontalScrollIndicator={false}>
                  {fresh.map((m) => (
                    <Pressable accessibilityLabel={`Nouveau match avec ${m.partner.firstName}`} accessibilityRole="button" key={m.id} onPress={() => open(m)} style={{ alignItems: "center", gap: 6, width: 76 }}>
                      <View style={{ borderWidth: 2, borderColor: colors.primary, borderRadius: 40, padding: 2 }}>
                        <Avatar photo={m.partner.photo} size={66} />
                      </View>
                      <Text numberOfLines={1} variant="label">
                        {m.partner.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
                {conversations.length > 0 ? (
                  <Text style={{ paddingHorizontal: spacing.lg, paddingTop: spacing.sm }} tone="muted" variant="overline">
                    Messages
                  </Text>
                ) : null}
              </View>
            ) : null
          }
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) {
              void query.fetchNextPage();
            }
          }}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => {
            const unread = item.unreadCount > 0;
            const mine = item.lastMessage?.senderId === me?.id;
            return (
              <Pressable
                accessibilityLabel={`Conversation avec ${item.partner.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
                accessibilityRole="button"
                onPress={() => open(item)}
                style={({ pressed }) => ({ flexDirection: "row", gap: spacing.sm, alignItems: "center", paddingHorizontal: spacing.lg, paddingVertical: spacing.sm, backgroundColor: pressed ? colors.surfaceMuted : "transparent" })}
                testID={`conversation-${item.partner.firstName}`}
              >
                <Avatar photo={item.partner.photo} size={58} />
                <View style={{ flex: 1, gap: 2 }}>
                  <View style={{ flexDirection: "row", justifyContent: "space-between", gap: spacing.xs }}>
                    <Text numberOfLines={1} variant="heading" style={{ fontSize: 17 }}>
                      {item.partner.firstName}
                    </Text>
                    {item.lastMessage ? (
                      <Text tone={unread ? "primary" : "subtle"} variant="caption">
                        {relativeLabel(item.lastMessage.createdAt)}
                      </Text>
                    ) : null}
                  </View>
                  <View style={{ flexDirection: "row", alignItems: "center", gap: spacing.xs }}>
                    <Text numberOfLines={1} style={{ flex: 1, fontWeight: unread ? "600" : "400" }} tone={unread ? "default" : "muted"}>
                      {mine ? "Vous : " : ""}
                      {item.lastMessage?.body}
                    </Text>
                    {unread ? (
                      <View style={{ minWidth: 22, height: 22, borderRadius: radii.pill, backgroundColor: colors.primary, alignItems: "center", justifyContent: "center", paddingHorizontal: 6 }}>
                        <Text tone="onPrimary" variant="caption" style={{ fontWeight: "700" }}>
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
      )}
    </Screen>
  );
}
