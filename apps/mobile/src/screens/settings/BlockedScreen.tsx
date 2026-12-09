import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { useBlocks } from "../../state/hooks";
import { queryClient, queryKeys } from "../../state/queryClient";
import { radii, spacing, useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";

export default function BlockedScreen() {
  const { colors } = useTheme();
  const { data, isLoading, isError, refetch } = useBlocks();
  if (isLoading) {
    return <LoadingState />;
  }
  if (isError || !data) {
    return <ErrorState onRetry={refetch} />;
  }
  return (
    <Screen>
      {data.length === 0 ? (
        <EmptyState
          icon="shield-checkmark-outline"
          message="Les membres que vous bloquez apparaîtront ici."
          title="Aucun membre bloqué"
        />
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={data}
          keyExtractor={(b) => b.userId}
          renderItem={({ item }) => (
            <View style={[styles.row, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Text style={styles.flex} variant="label">
                {item.firstName || "Membre"}
              </Text>
              <Button
                label="Débloquer"
                onPress={async () => {
                  try {
                    await safetyApi.unblock(item.userId);
                    void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
                    showToast("Membre débloqué.", "success");
                  } catch (e) {
                    showToast(errorMessage(e), "error");
                  }
                }}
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
  list: { gap: spacing.xs },
  row: {
    flexDirection: "row",
    alignItems: "center",
    padding: spacing.sm,
    paddingLeft: spacing.md,
    borderRadius: radii.md,
    borderWidth: 1
  },
  flex: { flex: 1 }
});
