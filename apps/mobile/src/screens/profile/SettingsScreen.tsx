import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient, useAuth } from "../../state/AuthProvider";
import { keys, useMyProfile } from "../../state/queries";
import { showToast } from "../../state/toast";
import { Card, ConfirmDialog, Header, ListRow, Screen, Text, ToggleRow } from "../../ui";

export function SettingsScreen({ navigation }: RootScreenProps<"Settings">) {
  const { signOut } = useAuth();
  const profile = useMyProfile();
  const [confirmLogout, setConfirmLogout] = useState(false);

  const privacy = useMutation({
    mutationFn: profileApi.savePrivacy,
    onSuccess: (p) => queryClient.setQueryData(keys.profile, p),
    onError: (e) => showToast(errorMessage(e), { tone: "error" })
  });

  return (
    <Screen scroll testID="settings-screen">
      <Header onBack={navigation.goBack} title="Confidentialité et compte" />
      <View style={styles.sections}>
        <Text variant="heading">Confidentialité</Text>
        <Card>
          <ToggleRow
            label="Apparaître dans la découverte"
            description="Désactivez pour mettre votre profil en pause. Vos matchs actuels restent actifs."
            value={profile.data?.isVisible ?? true}
            onChange={(v) => privacy.mutate({ isVisible: v })}
          />
          <ToggleRow
            label="Masquer ma distance"
            description="Les autres membres ne verront pas à quelle distance vous êtes."
            value={profile.data?.hideDistance ?? false}
            onChange={(v) => privacy.mutate({ hideDistance: v })}
          />
          <ListRow icon="ban-outline" label="Personnes bloquées" onPress={() => navigation.navigate("Blocked")} />
        </Card>

        <Text variant="heading">Compte</Text>
        <Card>
          <ListRow icon="key-outline" label="Changer de mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
          <ListRow icon="log-out-outline" label="Se déconnecter" onPress={() => setConfirmLogout(true)} testID="settings-logout" />
          <ListRow icon="trash-outline" label="Supprimer mon compte" danger onPress={() => navigation.navigate("DeleteAccount")} />
        </Card>

        <Text variant="caption" tone="subtle">
          Vos photos sont débarrassées de leurs métadonnées, votre position est arrondie à ~1 km et n’est jamais montrée aux autres membres.
          La suppression du compte efface définitivement vos données.
        </Text>
      </View>
      <ConfirmDialog
        visible={confirmLogout}
        title="Se déconnecter ?"
        confirmLabel="Déconnexion"
        onCancel={() => setConfirmLogout(false)}
        onConfirm={() => {
          setConfirmLogout(false);
          void signOut();
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  sections: { gap: 14, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" }
});
