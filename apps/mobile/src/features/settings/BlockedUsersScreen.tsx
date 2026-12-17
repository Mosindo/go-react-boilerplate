import { useQueryClient } from "@tanstack/react-query";
import React from "react";
import { FlatList, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { keys, useBlocks } from "../../hooks/queries";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text, toast } from "../../ui";

export function BlockedUsersScreen({ navigation }: AppScreenProps<"BlockedUsers">) {
  const { spacing } = useTheme();
  const queryClient = useQueryClient();
  const blocks = useBlocks();

  const unblock = async (userId: string, name: string) => {
    try {
      await safetyApi.unblock(userId);
      void queryClient.invalidateQueries({ queryKey: keys.blocks });
      toast(`${name} est débloqué·e.`, "success");
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  return (
    <Screen>
      <Header title="Membres bloqués" onBack={() => navigation.goBack()} />
      {blocks.isPending ? (
        <LoadingState />
      ) : blocks.isError ? (
        <ErrorState message={errorMessage(blocks.error)} onRetry={() => void blocks.refetch()} />
      ) : blocks.data.length === 0 ? (
        <EmptyState icon="shield-checkmark-outline" title="Aucun membre bloqué" message="Les personnes que tu bloques ou signales apparaîtront ici." />
      ) : (
        <FlatList
          data={blocks.data}
          keyExtractor={(b) => b.user.id}
          contentContainerStyle={{ gap: spacing.sm }}
          renderItem={({ item }) => (
            <View style={{ flexDirection: "row", alignItems: "center", gap: spacing.md }}>
              <Avatar name={item.user.firstName} size={44} />
              <Text variant="bodyStrong" style={{ flex: 1 }}>
                {item.user.firstName}
              </Text>
              <Button label="Débloquer" variant="secondary" size="md" onPress={() => void unblock(item.user.id, item.user.firstName)} />
            </View>
          )}
          ListFooterComponent={
            <Text variant="caption" tone="subtle" style={{ marginTop: spacing.lg }}>
              Débloquer ne restaure pas un ancien match.
            </Text>
          }
        />
      )}
    </Screen>
  );
}
