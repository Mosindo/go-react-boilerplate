import React from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Settings } from "../../api/types";
import { useMyProfile, useSetMyProfile } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { RootScreenProps } from "../../navigation/types";
import { ListRow, Screen, Section, Text, confirmAction, showToast } from "../../ui";

export default function SettingsScreen({ navigation }: RootScreenProps<"Settings">) {
  const { user, signOut } = useAuth();
  const profile = useMyProfile();
  const setProfile = useSetMyProfile();
  const settings = profile.data?.settings;

  const update = async (patch: Partial<Settings>) => {
    try {
      setProfile(await profileApi.updateSettings(patch));
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const logout = async () => {
    if (await confirmAction({ title: "Se déconnecter ?", confirmLabel: "Déconnexion" })) {
      await signOut();
    }
  };

  return (
    <Screen title="Confidentialité" onBack={() => navigation.goBack()} scroll testID="settings-screen">
      <Section title="Visibilité">
        <ListRow
          icon="eye-outline"
          title="Apparaître dans la découverte"
          subtitle="Désactivez pour mettre votre profil en pause. Vos matchs restent actifs."
          toggle={{
            value: settings?.discoverable ?? true,
            onChange: (discoverable) => update({ discoverable }),
            disabled: !settings
          }}
          testID="settings-discoverable"
        />
        <ListRow
          icon="navigate-outline"
          title="Afficher ma distance"
          subtitle="Les autres verront une distance approximative (jamais votre position)."
          toggle={{
            value: settings?.showDistance ?? true,
            onChange: (showDistance) => update({ showDistance }),
            disabled: !settings
          }}
          testID="settings-distance"
        />
        <ListRow
          icon="location-outline"
          title="Ma position"
          subtitle="Partager, actualiser ou retirer"
          onPress={() => navigation.navigate("Preferences")}
        />
      </Section>
      <Section title="Sécurité">
        <ListRow
          icon="ban-outline"
          title="Membres bloqués"
          onPress={() => navigation.navigate("Blocked")}
          testID="settings-blocked"
        />
        <ListRow
          icon="key-outline"
          title="Changer de mot de passe"
          onPress={() => navigation.navigate("ChangePassword")}
        />
      </Section>
      <Section title="Compte">
        <ListRow
          icon="log-out-outline"
          title="Se déconnecter"
          subtitle={user?.email}
          onPress={logout}
          testID="settings-logout"
        />
        <ListRow
          icon="trash-outline"
          title="Supprimer mon compte"
          danger
          onPress={() => navigation.navigate("DeleteAccount")}
          testID="settings-delete"
        />
      </Section>
      <Text variant="caption" tone="subtle" center>
        Vos photos sont servies via des liens temporaires signés et leurs métadonnées sont supprimées à l’envoi.
      </Text>
    </Screen>
  );
}
