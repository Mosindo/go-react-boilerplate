import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { keys, useBlocked } from "../../hooks/queries";
import { spacing, useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text, showToast } from "../../ui";
import { formatRelative } from "../../utils/format";

export function BlockedScreen() {
  const { colors } = useTheme();
  const client = useQueryClient();
  const query = useBlocked();

  const unblock = async (userId: string) => {
    try {
      await safetyApi.unblock(userId);
      void client.invalidateQueries({ queryKey: keys.blocked });
      void client.invalidateQueries({ queryKey: keys.deck });
      showToast("Personne débloquée.", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen>
      <Header title="Personnes bloquées" back />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          data={query.data ?? []}
          keyExtractor={(b) => b.userId}
          contentContainerStyle={(query.data ?? []).length === 0 ? styles.grow : undefined}
          ListEmptyComponent={<EmptyState icon="shield-checkmark-outline" title="Personne n'est bloqué" />}
          renderItem={({ item }) => (
            <View style={[styles.row, { borderBottomColor: colors.border }]}>
              <View style={styles.flex}>
                <Text weight="600">{item.firstName || "Membre"}</Text>
                <Text variant="caption" tone="subtle">
                  Bloqué·e {formatRelative(item.blockedAt).toLowerCase()}
                </Text>
              </View>
              <Button label="Débloquer" variant="secondary" compact onPress={() => void unblock(item.userId)} />
            </View>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  grow: { flexGrow: 1 },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    borderBottomWidth: StyleSheet.hairlineWidth
  }
});
