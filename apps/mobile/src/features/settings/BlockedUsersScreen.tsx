import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { safetyApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { Button, EmptyState, ErrorState, Header, Loading, Screen, Text, useFeedback } from "../../ui";

export function BlockedUsersScreen() {
  const client = useQueryClient();
  const { toast, confirm } = useFeedback();
  const query = useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
  const unblock = useMutation({
    mutationFn: safetyApi.unblock,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      void client.invalidateQueries({ queryKey: queryKeys.discover });
      toast("Membre débloqué");
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  return (
    <Screen testID="blocked-screen">
      <Header back title="Membres bloqués" />
      {query.isPending ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : (
        <FlatList
          ListEmptyComponent={
            <EmptyState
              icon="shield-checkmark-outline"
              message="Les membres que vous bloquez apparaîtront ici."
              title="Personne de bloqué"
            />
          }
          contentContainerStyle={styles.list}
          data={query.data}
          keyExtractor={(b) => b.userId}
          renderItem={({ item }) => (
            <View style={styles.row}>
              <Text style={styles.flex} variant="label">
                {item.firstName}
              </Text>
              <Button
                compact
                label="Débloquer"
                onPress={async () => {
                  if (
                    await confirm({
                      title: `Débloquer ${item.firstName} ?`,
                      message: "Vous pourrez à nouveau vous croiser dans la découverte.",
                      confirmLabel: "Débloquer"
                    })
                  ) {
                    unblock.mutate(item.userId);
                  }
                }}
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
  list: {
    padding: 20,
    gap: 8,
    flexGrow: 1
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    paddingVertical: 8
  },
  flex: {
    flex: 1
  }
});
