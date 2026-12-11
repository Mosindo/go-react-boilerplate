import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { safetyApi } from "../api/dating";
import { ProfileDetails } from "../features/profile/ProfileDetails";
import { usePublicProfile } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import type { AppScreenProps } from "../navigation/types";
import { EmptyView, showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Button, Loader, Sheet, spacing } from "../shared/ui";

export default function ProfileViewScreen({ navigation, route }: AppScreenProps<"ProfileView">) {
  const { userId } = route.params;
  const query = usePublicProfile(userId);
  const queryClient = useQueryClient();
  const [confirmBlock, setConfirmBlock] = useState(false);

  if (query.isLoading) {
    return <Loader fullScreen />;
  }
  if (!query.data) {
    return (
      <FormScreen>
        <EmptyView actionLabel="Retour" message="Ce profil n'est plus disponible." onAction={() => navigation.goBack()} title="Profil introuvable" />
      </FormScreen>
    );
  }
  const profile = query.data;

  const block = async () => {
    try {
      await safetyApi.block(userId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      queryClient.removeQueries({ queryKey: queryKeys.publicProfile(userId) });
      showToast({ title: `${profile.firstName} a été bloqué·e` });
      navigation.navigate("Tabs");
    } catch (err) {
      showToast({ title: "Blocage impossible", body: errorMessage(err), tone: "danger" });
    }
  };

  return (
    <FormScreen testID="profile-view-screen">
      <ProfileDetails profile={profile} />
      <View style={styles.actions}>
        <Button label={`Bloquer ${profile.firstName}`} onPress={() => setConfirmBlock(true)} variant="outline" />
        <Button label="Signaler" onPress={() => navigation.navigate("Report", { userId, name: profile.firstName })} variant="ghost" />
      </View>
      <Sheet
        actions={[{ label: "Bloquer", destructive: true, onPress: () => void block() }]}
        message="Vous ne vous verrez plus, nulle part dans Lueur. Cette personne ne sera pas prévenue."
        onClose={() => setConfirmBlock(false)}
        title={`Bloquer ${profile.firstName} ?`}
        visible={confirmBlock}
      />
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  actions: {
    gap: spacing.sm,
    marginTop: spacing.md
  }
});
