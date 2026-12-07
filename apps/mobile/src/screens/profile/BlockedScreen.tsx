import { useMutation } from "@tanstack/react-query";
import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { safetyApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient } from "../../state/AuthProvider";
import { keys, useBlocks } from "../../state/queries";
import { showToast } from "../../state/toast";
import { Avatar, Button, EmptyState, ErrorState, Header, Loading, Screen, Text } from "../../ui";

export function BlockedScreen({ navigation }: RootScreenProps<"Blocked">) {
  const blocks = useBlocks();
  const unblock = useMutation({
    mutationFn: safetyApi.unblock,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.blocks });
      showToast("Personne débloquée.", { tone: "success" });
    },
    onError: (e) => showToast(errorMessage(e), { tone: "error" })
  });

  return (
    <Screen>
      <Header onBack={navigation.goBack} title="Personnes bloquées" />
      {blocks.isLoading ? <Loading /> : null}
      {blocks.isError ? <ErrorState message={errorMessage(blocks.error)} onRetry={() => void blocks.refetch()} /> : null}
      {blocks.data ? (
        <FlatList
          data={blocks.data}
          keyExtractor={(b) => b.userId}
          contentContainerStyle={{ flexGrow: 1 }}
          ListEmptyComponent={
            <EmptyState
              icon="shield-checkmark-outline"
              title="Personne n'est bloqué"
              body="Vous pouvez bloquer quelqu'un depuis une conversation ou un profil."
            />
          }
          renderItem={({ item }) => (
            <View style={styles.row}>
              <Avatar uri={item.photoUrl} name={item.firstName || "?"} size={48} />
              <Text style={styles.flex}>{item.firstName || "Compte supprimé"}</Text>
              <Button
                label="Débloquer"
                variant="secondary"
                size="md"
                loading={unblock.isPending && unblock.variables === item.userId}
                onPress={() => unblock.mutate(item.userId)}
              />
            </View>
          )}
        />
      ) : null}
      <Text variant="caption" tone="subtle" style={styles.note}>
        Débloquer quelqu’un ne restaure pas un match annulé.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 10 },
  flex: { flex: 1 },
  note: { paddingVertical: 12 }
});
