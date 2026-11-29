import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { AppScreenProps } from "../../navigation/types";
import { useBlocks, useUnblock } from "../../state/matching";
import { Avatar, Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text, showToast } from "../../ui";

export default function BlockedUsersScreen(_props: AppScreenProps<"BlockedUsers">) {
  const blocks = useBlocks();
  const unblock = useUnblock();

  let body: React.ReactNode;
  if (blocks.isPending) body = <LoadingState />;
  else if (blocks.isError) body = <ErrorState message={errorMessage(blocks.error)} onRetry={() => void blocks.refetch()} />;
  else
    body = (
      <FlatList
        data={blocks.data}
        keyExtractor={(b) => b.userId}
        contentContainerStyle={blocks.data.length === 0 ? styles.flex : undefined}
        ListEmptyComponent={<EmptyState icon="happy-outline" title="Personne n'est bloqué" body="Les personnes que vous bloquez ou signalez apparaîtront ici." />}
        renderItem={({ item }) => (
          <View style={styles.row}>
            <Avatar url={item.photo?.url} name={item.firstName || "?"} size={48} />
            <Text variant="subheading" style={styles.flex}>
              {item.firstName || "Compte supprimé"}
            </Text>
            <Button
              label="Débloquer"
              variant="secondary"
              size="md"
              fullWidth={false}
              onPress={() =>
                unblock.mutate(item.userId, {
                  onSuccess: () => showToast(`${item.firstName} est débloqué·e.`, "success"),
                  onError: (e) => showToast(errorMessage(e), "error")
                })
              }
            />
          </View>
        )}
      />
    );

  return (
    <Screen>
      <Header back title="Utilisateurs bloqués" />
      <Text variant="caption" tone="muted">
        Débloquer ne recrée pas de match : la personne ne réapparaîtra pas automatiquement.
      </Text>
      <View style={styles.flex}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 10 }
});
