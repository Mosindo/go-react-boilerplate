import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { reportMember } from "../../components/safety";
import { useEndedMatches } from "../../hooks/queries";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text, TopBar } from "../../ui";
import { formatRelative } from "../../utils/format";

/** Recent former matches: ending a match must not protect anyone from being reported. */
export default function EndedMatchesScreen() {
  const matches = useEndedMatches();

  return (
    <Screen testID="ended-matches-screen">
      <TopBar back title="Anciens matchs" />
      {matches.isLoading ? (
        <LoadingState />
      ) : matches.isError && !matches.data ? (
        <ErrorState message={errorMessage(matches.error)} onRetry={() => matches.refetch()} />
      ) : (
        <FlatList
          data={matches.data}
          keyExtractor={(m) => m.matchId}
          contentContainerStyle={matches.data?.length ? styles.list : styles.grow}
          ListHeaderComponent={
            matches.data?.length ? (
              <Text variant="label" tone="muted">
                Matchs terminés depuis moins de 30 jours. Vous pouvez encore signaler un comportement déplacé.
              </Text>
            ) : null
          }
          renderItem={({ item }) => (
            <View style={styles.row}>
              <Avatar name={item.firstName} size={44} />
              <View style={styles.flex}>
                <Text weight="semibold">{item.firstName}</Text>
                <Text variant="label" tone="muted">
                  Terminé : {formatRelative(item.endedAt)}
                </Text>
              </View>
              <Button
                label="Signaler"
                size="sm"
                variant="secondary"
                onPress={() => void reportMember(item)}
                testID={`report-ended-${item.firstName}`}
              />
            </View>
          )}
          ListEmptyComponent={
            <EmptyState
              icon="heart-dislike-outline"
              title="Aucun match terminé récemment"
              message="Si quelqu'un annule un match avec vous, vous pourrez encore le signaler ici pendant 30 jours."
            />
          }
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  grow: { flexGrow: 1 },
  list: { gap: 12 },
  row: { flexDirection: "row", alignItems: "center", gap: 12 },
  flex: { flex: 1 }
});
