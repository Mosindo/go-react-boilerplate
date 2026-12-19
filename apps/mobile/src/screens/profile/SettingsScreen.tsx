import React from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/profile";
import { errorMessage } from "../../api/errors";
import type { PrivacySettings } from "../../api/types";
import { useMyProfile, useProfileMutation } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { spacing } from "../../theme";
import { Header, ListRow, ListSection, Loading, Screen, Text, confirm, showToast } from "../../ui";

export default function SettingsScreen({ navigation }: MainScreenProps<"Settings">) {
  const profile = useMyProfile();
  const { signOut, user } = useSession();
  const save = useProfileMutation(profileApi.updateSettings);

  const toggle = async (patch: Partial<PrivacySettings>) => {
    if (!profile.data) return;
    try {
      await save.mutateAsync({ ...profile.data.settings, ...patch });
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const logout = async () => {
    if (await confirm({ title: "Se déconnecter ?", confirmLabel: "Se déconnecter" })) {
      await signOut();
    }
  };

  if (!profile.data) return <Loading />;
  const s = profile.data.settings;

  return (
    <Screen scroll header={<Header title="Réglages" onBack={navigation.goBack} />}>
      <View style={styles.body}>
        <ListSection title="Confidentialité">
          <ListRow
            icon="eye-outline"
            title="Profil visible"
            subtitle="Désactivez pour faire une pause : vous n'apparaîtrez plus dans Découvrir, vos matchs restent."
            value={s.discoverable}
            onValueChange={(discoverable) => toggle({ discoverable })}
          />
          <ListRow
            icon="navigate-outline"
            title="Afficher la distance"
            subtitle="Toujours arrondie au kilomètre."
            value={s.showDistance}
            onValueChange={(showDistance) => toggle({ showDistance })}
          />
          <ListRow icon="ban-outline" title="Personnes bloquées" onPress={() => navigation.navigate("BlockedUsers")} />
        </ListSection>
        <ListSection title="Compte">
          <ListRow icon="mail-outline" title="E-mail" subtitle={user?.email} />
          <ListRow
            icon="key-outline"
            title="Changer de mot de passe"
            onPress={() => navigation.navigate("ChangePassword")}
          />
          <ListRow icon="log-out-outline" title="Se déconnecter" onPress={logout} testID="settings-logout" />
          <ListRow
            icon="trash-outline"
            title="Supprimer mon compte"
            destructive
            onPress={() => navigation.navigate("DeleteAccount")}
          />
        </ListSection>
        <Text variant="caption" tone="subtle" center>
          Lueur est entièrement gratuit : pas d&apos;abonnement, pas de publicité, aucune limite de likes.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.xl }
});
