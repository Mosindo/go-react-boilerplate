import React from "react";
import { FlatList, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient, queryKeys } from "../../state/queryClient";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, Header, Loading, Screen, Text, showToast } from "../../ui";

export function BlockedUsersScreen({ navigation }: RootScreenProps<"BlockedUsers">) {
  const { colors, spacing } = useTheme();
  const blocks = useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });

  const unblock = async (userId: string, name: string) => {
    try {
      await safetyApi.unblock(userId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
      showToast(`${name || "Ce profil"} n'est plus bloqué·e.`, "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen>
      <Header onBack={() => navigation.goBack()} title="Profils bloqués" />
      {blocks.isLoading ? (
        <Loading />
      ) : blocks.isError ? (
        <ErrorState message={errorMessage(blocks.error)} onRetry={() => void blocks.refetch()} />
      ) : (
        <FlatList
          contentContainerStyle={{ flexGrow: 1 }}
          data={blocks.data}
          ItemSeparatorComponent={() => <View style={{ height: 1, backgroundColor: colors.border }} />}
          keyExtractor={(b) => b.userId}
          ListEmptyComponent={<EmptyState icon="shield-outline" message="Les profils que vous bloquez apparaîtront ici." title="Aucun blocage" />}
          renderItem={({ item }) => (
            <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: spacing.sm }}>
              <View>
                <Text variant="heading">{item.firstName || "Profil supprimé"}</Text>
                <Text tone="subtle" variant="caption">
                  Bloqué·e le {new Date(item.blockedAt).toLocaleDateString("fr-FR")}
                </Text>
              </View>
              <Button label="Débloquer" onPress={() => void unblock(item.userId, item.firstName)} size="md" variant="secondary" />
            </View>
          )}
        />
      )}
    </Screen>
  );
}
