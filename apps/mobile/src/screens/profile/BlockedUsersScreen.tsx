import React from "react";
import { FlatList, StyleSheet } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { safetyApi } from "../../api/social";
import { errorMessage } from "../../api/errors";
import { keys, useBlocks } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { formatRelative } from "../../lib/format";
import { spacing } from "../../theme";
import { EmptyState, ErrorState, Header, ListRow, Loading, Screen, confirm, showToast } from "../../ui";

export default function BlockedUsersScreen({ navigation }: MainScreenProps<"BlockedUsers">) {
  const blocks = useBlocks();
  const client = useQueryClient();

  const unblock = async (userId: string, name: string) => {
    const ok = await confirm({
      title: `Débloquer ${name || "cette personne"} ?`,
      message: "Vous pourrez de nouveau vous croiser dans Découvrir. Un match annulé ne revient pas."
    });
    if (!ok) return;
    try {
      await safetyApi.unblock(userId);
      void client.invalidateQueries({ queryKey: keys.blocks });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen padded={false} header={<Header title="Personnes bloquées" onBack={navigation.goBack} />}>
      {blocks.isPending ? (
        <Loading />
      ) : blocks.isError ? (
        <ErrorState message={errorMessage(blocks.error)} onRetry={() => blocks.refetch()} />
      ) : (
        <FlatList
          data={blocks.data}
          keyExtractor={(b) => b.userId}
          contentContainerStyle={blocks.data.length === 0 ? styles.empty : styles.list}
          ListEmptyComponent={<EmptyState icon="happy-outline" title="Aucun blocage" />}
          renderItem={({ item }) => (
            <ListRow
              icon="ban-outline"
              title={item.firstName || "Profil supprimé"}
              subtitle={`Bloqué·e ${formatRelative(item.blockedAt).toLowerCase()} · toucher pour débloquer`}
              onPress={() => unblock(item.userId, item.firstName)}
            />
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  empty: { flexGrow: 1 },
  list: { paddingVertical: spacing.sm }
});
