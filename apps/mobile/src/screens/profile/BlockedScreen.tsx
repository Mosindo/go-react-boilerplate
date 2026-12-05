import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { queryKeys } from "../../hooks/queryClient";
import { useBlocks } from "../../hooks/queries";
import type { RootScreenProps } from "../../navigation/types";
import { spacing } from "../../theme/tokens";
import { Avatar, Button, EmptyState, ErrorState, LoadingState, Screen, Text, confirmAction, showToast } from "../../ui";

export default function BlockedScreen({ navigation }: RootScreenProps<"Blocked">) {
  const client = useQueryClient();
  const query = useBlocks();

  const unblock = async (userId: string, firstName: string) => {
    const ok = await confirmAction({
      title: `Débloquer ${firstName} ?`,
      message: "Vous pourrez de nouveau vous croiser. Votre ancienne conversation ne sera pas restaurée.",
      confirmLabel: "Débloquer"
    });
    if (!ok) {
      return;
    }
    try {
      await safetyApi.unblock(userId);
      await client.invalidateQueries({ queryKey: queryKeys.blocks });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  let body: React.ReactNode;
  if (query.isLoading) {
    body = <LoadingState />;
  } else if (query.isError) {
    body = <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />;
  } else if (!query.data?.length) {
    body = (
      <EmptyState
        icon="happy-outline"
        title="Personne n'est bloqué"
        message="Les membres que vous bloquez apparaîtront ici."
      />
    );
  } else {
    body = (
      <FlatList
        data={query.data}
        keyExtractor={(b) => b.userId}
        contentContainerStyle={styles.list}
        renderItem={({ item }) => (
          <View style={styles.row}>
            <Avatar url={item.photoUrl} name={item.firstName} size={44} />
            <Text variant="label" style={styles.flex}>
              {item.firstName}
            </Text>
            <Button label="Débloquer" variant="secondary" onPress={() => unblock(item.userId, item.firstName)} />
          </View>
        )}
      />
    );
  }
  return (
    <Screen title="Membres bloqués" onBack={() => navigation.goBack()} testID="blocked-screen">
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingHorizontal: spacing.lg, gap: spacing.sm },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  flex: { flex: 1 }
});
