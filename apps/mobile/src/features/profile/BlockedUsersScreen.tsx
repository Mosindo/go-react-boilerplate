import { useMutation, useQueryClient } from "@tanstack/react-query";
import React from "react";
import { FlatList, StyleSheet } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/lueur";
import type { AppScreenProps } from "../../navigation/types";
import { keys } from "../../state/queryClient";
import { useBlocks } from "../../state/queries";
import { Button, EmptyState, ErrorState, Header, ListRow, LoadingState, Screen, showToast } from "../../ui";

export function BlockedUsersScreen({ navigation }: AppScreenProps<"BlockedUsers">) {
  const qc = useQueryClient();
  const blocks = useBlocks();
  const unblock = useMutation({
    mutationFn: safetyApi.unblock,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: keys.blocks });
      void qc.invalidateQueries({ queryKey: keys.discovery });
      showToast("Membre débloqué.", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <Screen>
      <Header title="Membres bloqués" onBack={navigation.goBack} />
      {blocks.isLoading ? (
        <LoadingState />
      ) : blocks.isError ? (
        <ErrorState onAction={() => void blocks.refetch()} />
      ) : (
        <FlatList
          data={blocks.data}
          keyExtractor={(b) => b.userId}
          contentContainerStyle={blocks.data?.length ? undefined : styles.grow}
          ListEmptyComponent={<EmptyState icon="shield-checkmark-outline" title="Aucun membre bloqué" />}
          renderItem={({ item }) => (
            <ListRow
              icon="person-outline"
              title={item.firstName || "Membre"}
              subtitle={`Bloqué le ${new Date(item.blockedAt).toLocaleDateString("fr-FR")}`}
              right={<Button label="Débloquer" size="md" variant="secondary" fullWidth={false} onPress={() => unblock.mutate(item.userId)} />}
            />
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({ grow: { flexGrow: 1 } });
