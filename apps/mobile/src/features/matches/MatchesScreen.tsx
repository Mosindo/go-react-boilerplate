import React from "react";
import { FlatList, Pressable, RefreshControl, ScrollView, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { MatchSummary } from "../../api/types";
import { formatRelative } from "../../lib/format";
import type { TabScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { useMatches } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Avatar, EmptyState, ErrorState, Header, LoadingState, Photo, Screen, Text } from "../../ui";

export function MatchesScreen({ navigation }: TabScreenProps<"Matches">) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const { user } = useAuth();
  const matches = useMatches();

  if (matches.isLoading) {
    return <LoadingState />;
  }
  if (matches.error) {
    return <ErrorState message={errorMessage(matches.error)} onRetry={() => void matches.refetch()} />;
  }
  const all = matches.data ?? [];
  const fresh = all.filter((m) => !m.lastMessage);
  const conversations = all.filter((m) => m.lastMessage);
  const open = (m: MatchSummary) => navigation.navigate("Chat", { matchId: m.id });

  return (
    <Screen testID="matches-screen">
      <Header title="Matchs" />
      {all.length === 0 ? (
        <EmptyState
          actionLabel="Découvrir des profils"
          icon="heart-outline"
          message="Quand un like est réciproque, la conversation apparaît ici."
          onAction={() => navigation.navigate("Discover")}
          title="Pas encore de match"
        />
      ) : (
        <FlatList
          ListHeaderComponent={
            fresh.length > 0 ? (
              <View style={styles.freshWrap}>
                <Text color="textMuted" style={styles.sectionTitle} variant="overline">
                  Nouveaux matchs
                </Text>
                <ScrollView contentContainerStyle={styles.freshRow} horizontal showsHorizontalScrollIndicator={false}>
                  {fresh.map((m) => (
                    <Pressable
                      accessibilityLabel={`Écrire à ${m.user.firstName}`}
                      accessibilityRole="button"
                      key={m.id}
                      onPress={() => open(m)}
                      style={styles.fresh}
                      testID={`new-match-${m.user.userId}`}
                    >
                      <Photo style={styles.freshPhoto} url={m.user.photos[0]?.url} />
                      <Text numberOfLines={1} variant="label">
                        {m.user.firstName}
                      </Text>
                    </Pressable>
                  ))}
                </ScrollView>
                {conversations.length > 0 ? (
                  <Text color="textMuted" style={styles.sectionTitle} variant="overline">
                    Messages
                  </Text>
                ) : null}
              </View>
            ) : (
              <Text color="textMuted" style={styles.sectionTitle} variant="overline">
                Messages
              </Text>
            )
          }
          contentContainerStyle={styles.list}
          data={conversations}
          keyExtractor={(m) => m.id}
          refreshControl={
            <RefreshControl
              onRefresh={() => void matches.refetch()}
              refreshing={matches.isRefetching}
              tintColor={theme.colors.primary}
            />
          }
          renderItem={({ item }) => {
            const unread = item.unreadCount > 0;
            const mineLast = item.lastMessage?.senderUserId === user?.id;
            return (
              <Pressable
                accessibilityLabel={`Conversation avec ${item.user.firstName}${unread ? `, ${item.unreadCount} non lus` : ""}`}
                accessibilityRole="button"
                onPress={() => open(item)}
                style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
                testID={`conversation-${item.user.userId}`}
              >
                <Avatar size={56} url={item.user.photos[0]?.url} />
                <View style={styles.rowText}>
                  <View style={styles.rowTop}>
                    <Text numberOfLines={1} style={styles.flex} variant="heading">
                      {item.user.firstName}
                    </Text>
                    {item.lastMessage ? (
                      <Text color="textSubtle" variant="caption">
                        {formatRelative(item.lastMessage.createdAt)}
                      </Text>
                    ) : null}
                  </View>
                  <View style={styles.rowTop}>
                    <Text
                      color={unread ? "text" : "textMuted"}
                      numberOfLines={1}
                      style={[styles.flex, unread ? styles.bold : null]}
                    >
                      {mineLast ? "Vous : " : ""}
                      {item.lastMessage?.content}
                    </Text>
                    {unread ? (
                      <View style={styles.badge}>
                        <Text style={{ color: theme.colors.onPrimary }} variant="caption">
                          {item.unreadCount > 99 ? "99+" : item.unreadCount}
                        </Text>
                      </View>
                    ) : null}
                  </View>
                </View>
              </Pressable>
            );
          }}
          ListEmptyComponent={
            <Text color="textMuted" style={styles.hint}>
              Lancez la conversation avec un de vos nouveaux matchs !
            </Text>
          }
        />
      )}
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    list: { paddingBottom: t.spacing.xxl, width: "100%", maxWidth: 640, alignSelf: "center" },
    sectionTitle: { paddingHorizontal: t.spacing.lg, marginTop: t.spacing.sm, marginBottom: t.spacing.xs },
    freshWrap: { gap: t.spacing.xxs },
    freshRow: { paddingHorizontal: t.spacing.lg, gap: t.spacing.sm },
    fresh: { width: 84, gap: 6, alignItems: "center" },
    freshPhoto: { width: 84, height: 112, borderRadius: t.radius.md },
    row: {
      flexDirection: "row",
      gap: t.spacing.sm,
      paddingHorizontal: t.spacing.lg,
      paddingVertical: t.spacing.sm,
      alignItems: "center"
    },
    pressed: { backgroundColor: t.colors.surfaceAlt },
    rowText: { flex: 1, gap: 2 },
    rowTop: { flexDirection: "row", alignItems: "center", gap: t.spacing.xs },
    flex: { flex: 1 },
    bold: { fontWeight: "600" },
    badge: {
      minWidth: 22,
      height: 22,
      borderRadius: 11,
      paddingHorizontal: 6,
      backgroundColor: t.colors.primary,
      alignItems: "center",
      justifyContent: "center"
    },
    hint: { paddingHorizontal: t.spacing.lg }
  });
