import React from "react";
import { FlatList, StyleSheet, View } from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Avatar, Button, EmptyState, ErrorState, Header, LoadingState, Screen, showToast } from "../../ui";

type Props = NativeStackScreenProps<MainStackParamList, "Blocked">;

export default function BlockedScreen({ navigation }: Props) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const blocks = useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
  const unblock = useMutation({
    mutationFn: safetyApi.unblock,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      showToast("Personne débloquée.", "success");
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });
  return (
    <Screen edges={["top", "bottom"]} padded={false}>
      <Header onBack={navigation.goBack} title="Personnes bloquées" />
      {blocks.isPending ? (
        <LoadingState />
      ) : blocks.isError ? (
        <ErrorState message={errorMessage(blocks.error)} onRetry={() => blocks.refetch()} />
      ) : blocks.data.length === 0 ? (
        <EmptyState
          body="Les personnes que vous bloquez ne peuvent plus vous voir ni vous écrire."
          icon="shield-outline"
          title="Personne n'est bloqué"
        />
      ) : (
        <FlatList
          contentContainerStyle={styles.list}
          data={blocks.data}
          keyExtractor={(b) => b.userId}
          renderItem={({ item }) => (
            <View style={[styles.row, { borderBottomColor: t.colors.border }]}>
              <Avatar name={item.firstName} size={44} url={item.photoUrl} />
              <AppText style={styles.name}>{item.firstName}</AppText>
              <Button compact label="Débloquer" onPress={() => unblock.mutate(item.userId)} variant="secondary" />
            </View>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingHorizontal: 20 },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    paddingVertical: 12,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  name: { flex: 1 }
});
