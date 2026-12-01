import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import { listBlocks, unblockUser } from "../../api/safety";
import { formatRelative } from "../../lib/format";
import type { RootScreenProps } from "../../navigation/types";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, EmptyState, ErrorState, Header, LoadingState, Screen, Text, showToast } from "../../ui";

export function BlockedScreen({ navigation }: RootScreenProps<"Blocked">) {
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const query = useQuery({ queryKey: queryKeys.blocks, queryFn: listBlocks });

  const unblock = async (userId: string, name: string) => {
    try {
      await unblockUser(userId);
      showToast(`${name} est débloqué·e.`, "success");
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
    } catch (err) {
      showToast(errorMessage(err), "error");
    }
  };

  let body: React.ReactNode;
  if (query.isLoading) body = <LoadingState />;
  else if (query.error) body = <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  else if ((query.data ?? []).length === 0)
    body = <EmptyState icon="shield-checkmark-outline" title="Aucun membre bloqué" />;
  else
    body = (
      <FlatList
        contentContainerStyle={styles.list}
        data={query.data}
        keyExtractor={(b) => b.userId}
        renderItem={({ item }) => (
          <View style={styles.row}>
            <View style={styles.flex}>
              <Text variant="label">{item.firstName}</Text>
              <Text color="textSubtle" variant="caption">
                Bloqué·e {formatRelative(item.blockedAt)}
              </Text>
            </View>
            <Button
              compact
              label="Débloquer"
              onPress={() => void unblock(item.userId, item.firstName)}
              variant="secondary"
            />
          </View>
        )}
      />
    );

  return (
    <Screen edges={["top", "bottom"]}>
      <Header onBack={() => navigation.goBack()} title="Membres bloqués" />
      {body}
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    list: { padding: t.spacing.md, gap: t.spacing.xs, width: "100%", maxWidth: 640, alignSelf: "center" },
    row: {
      flexDirection: "row",
      alignItems: "center",
      gap: t.spacing.sm,
      padding: t.spacing.sm,
      borderRadius: t.radius.md,
      backgroundColor: "transparent"
    },
    flex: { flex: 1 }
  });
