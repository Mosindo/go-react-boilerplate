import { useMutation, useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/lueur";
import type { AppScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { keys } from "../../state/queryClient";
import { useMyProfile } from "../../state/queries";
import { spacing } from "../../theme";
import { Card, Header, ListRow, Screen, Text, showToast } from "../../ui";
import { shareApproximateLocation } from "./location";

export function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const qc = useQueryClient();
  const { user, signOut } = useAuth();
  const profile = useMyProfile();
  const p = profile.data;
  const [locating, setLocating] = useState(false);

  const privacy = useMutation({
    mutationFn: profileApi.updatePrivacy,
    onSuccess: (saved) => qc.setQueryData(keys.profile, saved),
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const updateLocation = async () => {
    setLocating(true);
    try {
      await shareApproximateLocation();
      await qc.invalidateQueries({ queryKey: keys.profile });
      void qc.invalidateQueries({ queryKey: keys.discovery });
      showToast("Position approximative mise à jour.", "success");
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setLocating(false);
    }
  };

  const clearLocation = async () => {
    try {
      await profileApi.clearLocation();
      await qc.invalidateQueries({ queryKey: keys.profile });
      showToast("Position supprimée.", "success");
    } catch (error) {
      showToast(errorMessage(error), "error");
    }
  };

  return (
    <Screen scroll testID="settings-screen">
      <Header title="Réglages" onBack={navigation.goBack} />
      <Section title="Confidentialité">
        <ListRow
          icon="eye-outline"
          title="Apparaître dans la découverte"
          subtitle="Désactivez pour faire une pause : vos matchs restent accessibles."
          switchValue={p?.isVisible ?? true}
          onSwitch={(isVisible) => privacy.mutate({ isVisible })}
        />
        <ListRow
          icon="navigate-outline"
          title="Afficher ma distance"
          subtitle="Les autres voient une distance arrondie, jamais votre position."
          switchValue={p?.showDistance ?? true}
          onSwitch={(showDistance) => privacy.mutate({ showDistance })}
        />
        <ListRow
          icon="location-outline"
          title={locating ? "Localisation…" : p?.hasLocation ? "Actualiser ma position approximative" : "Partager ma position approximative"}
          onPress={locating ? undefined : () => void updateLocation()}
        />
        {p?.hasLocation ? <ListRow icon="close-circle-outline" title="Supprimer ma position" onPress={() => void clearLocation()} /> : null}
        <ListRow icon="ban-outline" title="Membres bloqués" onPress={() => navigation.navigate("BlockedUsers")} />
      </Section>
      <Section title="Compte">
        <ListRow icon="mail-outline" title="E-mail" subtitle={user?.email} />
        <ListRow icon="key-outline" title="Changer mon mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
        <ListRow icon="log-out-outline" title="Se déconnecter" onPress={() => void signOut()} testID="settings-signout" />
        <ListRow icon="trash-outline" title="Supprimer mon compte" danger onPress={() => navigation.navigate("DeleteAccount")} testID="settings-delete" />
      </Section>
      <Text variant="caption" tone="subtle" align="center" style={styles.footer}>
        Lueur · 100 % gratuit, sans publicité ni abonnement.
      </Text>
    </Screen>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <View style={styles.section}>
      <Text variant="label" tone="muted">
        {title}
      </Text>
      <Card>{children}</Card>
    </View>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.xs, marginTop: spacing.lg },
  footer: { marginTop: spacing.xl }
});
