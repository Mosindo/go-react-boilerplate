import React, { useState } from "react";
import { StyleSheet } from "react-native";
import { deleteAccount } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { savePrivacy } from "../../api/profile";
import { useAuth } from "../../auth/AuthProvider";
import { useMyProfile, useProfileMutation } from "../../features/profile/hooks";
import type { AppScreenProps } from "../../navigation/types";
import { Button, Card, Dialog, Row, Screen, SectionTitle, SwitchRow, Text, TextField, useToast } from "../../ui";

export default function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const { signOut, forgetSession } = useAuth();
  const toast = useToast();
  const query = useMyProfile();
  const profile = query.data?.profile;
  const privacy = useProfileMutation((vars: { discoverable: boolean; showDistance: boolean }) =>
    savePrivacy(vars.discoverable, vars.showDistance)
  );
  const [confirmLogout, setConfirmLogout] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [password, setPassword] = useState("");
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const updatePrivacy = (patch: Partial<{ discoverable: boolean; showDistance: boolean }>) => {
    if (!profile) return;
    privacy.mutate(
      { discoverable: profile.discoverable, showDistance: profile.showDistance, ...patch },
      { onError: (error) => toast.show(errorMessage(error), "error") }
    );
  };

  const confirmDelete = async () => {
    if (!password) {
      setDeleteError("Saisissez votre mot de passe.");
      return;
    }
    setBusy(true);
    setDeleteError(null);
    try {
      await deleteAccount(password);
      setDeleting(false);
      await forgetSession();
    } catch (error) {
      setDeleteError(errorMessage(error));
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["left", "right", "bottom"]} contentStyle={styles.content}>
      <SectionTitle>Confidentialité</SectionTitle>
      <Card>
        <SwitchRow
          icon="eye-outline"
          label="Apparaître dans Découvrir"
          description="Désactivez pour faire une pause : vos matchs et conversations restent accessibles."
          value={profile?.discoverable ?? true}
          disabled={!profile || privacy.isPending}
          onChange={(discoverable) => updatePrivacy({ discoverable })}
          testID="toggle-discoverable"
        />
        <SwitchRow
          icon="navigate-circle-outline"
          label="Afficher ma distance"
          description="Toujours approximative (jamais votre position exacte)."
          value={profile?.showDistance ?? true}
          disabled={!profile || privacy.isPending}
          onChange={(showDistance) => updatePrivacy({ showDistance })}
        />
        <Row icon="ban-outline" label="Membres bloqués" onPress={() => navigation.navigate("BlockedUsers")} />
      </Card>

      <SectionTitle>Compte</SectionTitle>
      <Card>
        <Row icon="log-out-outline" label="Se déconnecter" onPress={() => setConfirmLogout(true)} testID="logout" />
        <Row
          icon="trash-outline"
          label="Supprimer mon compte"
          description="Définitif : profil, photos, matchs et messages."
          danger
          onPress={() => setDeleting(true)}
          testID="delete-account"
        />
      </Card>

      <Text variant="caption" tone="subtle" align="center" style={styles.footnote}>
        Vos photos sont débarrassées de leurs métadonnées, votre position est arrondie à ~1 km et vos données sont
        supprimées avec votre compte.
      </Text>

      <Dialog visible={confirmLogout} title="Se déconnecter ?" onClose={() => setConfirmLogout(false)}>
        <Button label="Se déconnecter" onPress={() => void signOut()} testID="confirm-logout" />
        <Button label="Annuler" variant="ghost" onPress={() => setConfirmLogout(false)} />
      </Dialog>

      <Dialog
        visible={deleting}
        title="Supprimer mon compte"
        message="Cette action est irréversible. Votre profil, vos photos, vos matchs et vos messages seront effacés."
        onClose={() => setDeleting(false)}
      >
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          error={deleteError}
          testID="delete-password"
        />
        <Button
          label="Supprimer définitivement"
          variant="danger"
          onPress={() => void confirmDelete()}
          loading={busy}
          testID="confirm-delete"
        />
        <Button label="Annuler" variant="ghost" onPress={() => setDeleting(false)} />
      </Dialog>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  footnote: { marginTop: 24 }
});
