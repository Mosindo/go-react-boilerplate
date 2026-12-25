import { useQueryClient } from "@tanstack/react-query";
import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { keys } from "../../hooks/queryClient";
import { useBlocks } from "../../hooks/queries";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text, TopBar, confirm, showToast } from "../../ui";

export default function BlockedUsersScreen() {
  const client = useQueryClient();
  const blocks = useBlocks();

  const unblock = async (userId: string, name: string) => {
    if (
      !(await confirm(
        `Débloquer ${name || "cette personne"} ?`,
        "Elle pourra de nouveau voir votre profil. Votre ancien match n'est pas restauré.",
        "Débloquer"
      ))
    ) {
      return;
    }
    try {
      await safetyApi.unblock(userId);
      void client.invalidateQueries({ queryKey: keys.blocks });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen>
      <TopBar back title="Personnes bloquées" />
      {blocks.isLoading ? (
        <LoadingState />
      ) : blocks.isError && !blocks.data ? (
        <ErrorState message={errorMessage(blocks.error)} onRetry={() => blocks.refetch()} />
      ) : (
        <FlatList
          data={blocks.data}
          keyExtractor={(b) => b.userId}
          contentContainerStyle={blocks.data?.length ? styles.list : styles.grow}
          renderItem={({ item }) => (
            <View style={styles.row}>
              <Avatar uri={item.photoUrl} name={item.firstName || "?"} size={44} />
              <Text weight="semibold" style={styles.flex}>
                {item.firstName || "Compte supprimé"}
              </Text>
              <Button label="Débloquer" size="sm" variant="secondary" onPress={() => unblock(item.userId, item.firstName)} />
            </View>
          )}
          ListEmptyComponent={
            <EmptyState
              icon="shield-checkmark-outline"
              title="Personne n'est bloqué"
              message="Vous pouvez bloquer quelqu'un depuis son profil ou une conversation."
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
