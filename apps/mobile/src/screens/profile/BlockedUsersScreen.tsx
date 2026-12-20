import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { unblockUser } from "../../api/safety";
import { ScreenHeader } from "../../components/ScreenHeader";
import { queryKeys } from "../../hooks/queryClient";
import { useBlocks } from "../../hooks/queries";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { shortTimestamp } from "../../utils/format";

export default function BlockedUsersScreen() {
  const client = useQueryClient();
  const query = useBlocks();
  const unblock = useMutation({
    mutationFn: (userId: string) => unblockUser(userId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      void client.invalidateQueries({ queryKey: queryKeys.discovery });
      showToast("Personne débloquée", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <Screen>
      <ScreenHeader title="Personnes bloquées" />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          contentContainerStyle={(query.data ?? []).length === 0 ? styles.empty : styles.list}
          data={query.data ?? []}
          keyExtractor={(item) => item.userId}
          ListEmptyComponent={<EmptyState icon="shield-checkmark-outline" title="Personne n'est bloqué" />}
          renderItem={({ item }) => (
            <View style={styles.row}>
              <View style={styles.flex}>
                <Text variant="bodyStrong">{item.firstName || "Utilisateur"}</Text>
                <Text color="textMuted" variant="caption">
                  Bloqué·e le {shortTimestamp(item.blockedAt)}
                </Text>
              </View>
              <Button
                disabled={unblock.isPending}
                label="Débloquer"
                onPress={() => unblock.mutate(item.userId)}
                size="sm"
                variant="secondary"
              />
            </View>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { gap: 6 },
  empty: { flexGrow: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 10 },
  flex: { flex: 1 }
});
