import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { matchingApi } from "../../api/matching";
import { safetyApi } from "../../api/safety";
import { ActionSheet } from "../../components/ActionSheet";
import { ProfileView } from "../../components/ProfileView";
import { ReportSheet } from "../../components/ReportSheet";
import type { AppStackParamList } from "../../navigation/types";
import { queryKeys } from "../../state/queryClient";
import { usePublicProfile } from "../../state/queries";
import { Button, EmptyState, ErrorState, LoadingState, Screen, showToast, spacing } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "ProfileDetail">;

export default function ProfileDetailScreen({ navigation, route }: Props) {
  const { userId, matchId } = route.params;
  const client = useQueryClient();
  const { data, isLoading, isError, error, refetch } = usePublicProfile(userId);
  const [confirmBlock, setConfirmBlock] = useState(false);
  const [confirmUnmatch, setConfirmUnmatch] = useState(false);
  const [reporting, setReporting] = useState(false);

  const done = (message: string) => {
    void client.invalidateQueries({ queryKey: queryKeys.matches });
    void client.invalidateQueries({ queryKey: queryKeys.blocks });
    client.removeQueries({ queryKey: queryKeys.discovery });
    showToast(message, "success");
    navigation.popToTop();
  };

  if (isLoading) {
    return (
      <Screen edges={["bottom"]}>
        <LoadingState />
      </Screen>
    );
  }
  if (isError || !data) {
    const gone = error instanceof ApiError && error.status === 404;
    return (
      <Screen edges={["bottom"]}>
        {gone ? (
          <EmptyState
            icon="eye-off-outline"
            title="Profil indisponible"
            message="Ce profil n'est plus visible."
            actionLabel="Retour"
            onAction={() => navigation.goBack()}
          />
        ) : (
          <ErrorState onRetry={() => void refetch()} />
        )}
      </Screen>
    );
  }

  return (
    <Screen scroll edges={["bottom"]} testID="profile-detail">
      <View style={styles.body}>
        <ProfileView profile={data} />
        <View style={styles.safety}>
          {matchId ? <Button label="Annuler le match" variant="secondary" onPress={() => setConfirmUnmatch(true)} /> : null}
          <Button label={`Bloquer ${data.firstName}`} variant="secondary" onPress={() => setConfirmBlock(true)} testID="profile-block" />
          <Button label={`Signaler ${data.firstName}`} variant="danger" onPress={() => setReporting(true)} testID="profile-report" />
        </View>
      </View>
      <ActionSheet
        visible={confirmBlock}
        title={`Bloquer ${data.firstName} ?`}
        message="Vous ne vous verrez plus et toute conversation sera supprimée."
        onClose={() => setConfirmBlock(false)}
        actions={[
          {
            label: "Bloquer",
            destructive: true,
            testID: "confirm-action",
            onPress: () =>
              void safetyApi
                .block(userId)
                .then(() => done(`${data.firstName} est bloqué·e.`))
                .catch((e: unknown) => showToast(errorMessage(e), "error"))
          }
        ]}
      />
      <ActionSheet
        visible={confirmUnmatch}
        title={`Annuler le match avec ${data.firstName} ?`}
        message="La conversation sera supprimée pour vous deux."
        onClose={() => setConfirmUnmatch(false)}
        actions={[
          {
            label: "Annuler le match",
            destructive: true,
            onPress: () =>
              matchId
                ? void matchingApi
                    .unmatch(matchId)
                    .then(() => done("Match annulé."))
                    .catch((e: unknown) => showToast(errorMessage(e), "error"))
                : undefined
          }
        ]}
      />
      <ReportSheet
        visible={reporting}
        userId={userId}
        firstName={data.firstName}
        onClose={() => setReporting(false)}
        onDone={() => done("Signalement envoyé.")}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.xl, paddingVertical: spacing.md },
  safety: { gap: spacing.sm }
});
