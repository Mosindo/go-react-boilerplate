import React from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { safetyApi } from "../api/dating";
import { useBlocks } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import { EmptyView, ErrorView, showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Button, Card, Loader, Text, spacing } from "../shared/ui";

export default function BlockedUsersScreen() {
  const query = useBlocks();
  const queryClient = useQueryClient();

  const unblock = async (userId: string, name: string) => {
    try {
      await safetyApi.unblock(userId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      showToast({ title: `${name || "Ce membre"} a été débloqué·e` });
    } catch (err) {
      showToast({ title: "Déblocage impossible", body: errorMessage(err), tone: "danger" });
    }
  };

  return (
    <FormScreen testID="blocked-screen">
      {query.isLoading ? (
        <Loader />
      ) : query.isError ? (
        <ErrorView message="Impossible de charger la liste." onAction={() => void query.refetch()} />
      ) : (query.data ?? []).length === 0 ? (
        <EmptyView message="Les membres que vous bloquez apparaîtront ici." title="Aucun membre bloqué" />
      ) : (
        <View style={styles.list}>
          <Text tone="muted">Débloquer quelqu’un ne rétablit pas un match supprimé.</Text>
          {(query.data ?? []).map((b) => (
            <Card key={b.userId} style={styles.row}>
              <Text weight="semibold">{b.firstName || "Membre"}</Text>
              <Button label="Débloquer" onPress={() => void unblock(b.userId, b.firstName)} size="sm" variant="outline" />
            </Card>
          ))}
        </View>
      )}
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  list: {
    gap: spacing.sm
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between"
  }
});
