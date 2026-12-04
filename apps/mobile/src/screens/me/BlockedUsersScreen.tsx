import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import { fetchBlocks, unblockUser } from "../../api/safety";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text, useToast } from "../../ui";

export default function BlockedUsersScreen() {
  const toast = useToast();
  const queryClient = useQueryClient();
  const query = useQuery({ queryKey: queryKeys.blocks, queryFn: fetchBlocks });

  const unblock = async (id: string) => {
    try {
      await unblockUser(id);
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      toast.show("Membre débloqué.", "success");
    } catch (error) {
      toast.show(errorMessage(error), "error");
    }
  };

  if (query.isPending) {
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
  return (
    <Screen edges={["left", "right", "bottom"]}>
      <FlatList
        data={query.data}
        keyExtractor={(b) => b.id}
        contentContainerStyle={styles.list}
        ListEmptyComponent={<EmptyState icon="happy-outline" title="Aucun membre bloqué" />}
        renderItem={({ item }) => (
          <View style={styles.row}>
            <Avatar uri={item.photoUrl} name={item.firstName || "?"} size={48} />
            <Text weight="600" style={styles.flex}>
              {item.firstName || "Compte supprimé"}
            </Text>
            <Button label="Débloquer" variant="secondary" compact onPress={() => void unblock(item.id)} />
          </View>
        )}
      />
      <Text variant="caption" tone="subtle" align="center">
        Débloquer ne restaure pas un match supprimé.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingVertical: 16, gap: 12, flexGrow: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 12 },
  flex: { flex: 1 }
});
