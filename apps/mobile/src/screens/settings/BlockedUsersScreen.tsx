import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { useBlocks, useUnblock } from "../../state/queries";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text, showToast, spacing } from "../../ui";

export default function BlockedUsersScreen() {
  const { data, isLoading, isError, refetch } = useBlocks();
  const unblock = useUnblock();

  if (isLoading) return <LoadingState />;
  if (isError) return <ErrorState onRetry={() => void refetch()} />;

  return (
    <Screen edges={["bottom"]} padded={false}>
      <FlatList
        data={data ?? []}
        keyExtractor={(b) => b.userId}
        contentContainerStyle={styles.list}
        ListEmptyComponent={
          <EmptyState icon="shield-checkmark-outline" title="Aucune personne bloquée" message="Les personnes que vous bloquez apparaîtront ici." />
        }
        renderItem={({ item }) => (
          <View style={styles.row}>
            <Avatar name={item.firstName} photoUrl={item.photoUrl} size={44} />
            <Text variant="bodyStrong" style={styles.name}>
              {item.firstName}
            </Text>
            <Button
              label="Débloquer"
              variant="secondary"
              compact
              loading={unblock.isPending && unblock.variables === item.userId}
              onPress={() =>
                unblock.mutate(item.userId, {
                  onSuccess: () => showToast(`${item.firstName} est débloqué·e.`, "success"),
                  onError: (e) => showToast(errorMessage(e), "error")
                })
              }
            />
          </View>
        )}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { padding: spacing.lg, gap: spacing.md, flexGrow: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.md },
  name: { flex: 1 }
});
