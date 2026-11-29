import React, { useState } from "react";
import { View } from "react-native";
import Constants from "expo-constants";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { getApproximatePosition } from "../../lib/location";
import { relativeTime } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { useClearLocation, useMyProfile, useSetLocation, useSetPrivacy } from "../../state/profile";
import { forgetSession, signOut, useSession } from "../../state/session";
import { useTheme } from "../../theme";
import { Button, Card, Header, ListRow, Screen, SectionTitle, Sheet, SwitchRow, Text, TextField, showToast } from "../../ui";

export default function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const me = useMyProfile();
  const session = useSession();
  const privacy = useSetPrivacy();
  const setLocation = useSetLocation();
  const clearLocation = useClearLocation();
  const { spacing } = useTheme();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);
  const p = me.data?.profile;

  async function updatePrivacy(change: { discoverable?: boolean; showDistance?: boolean }) {
    try {
      await privacy.mutateAsync(change);
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function refreshLocation() {
    try {
      await setLocation.mutateAsync(await getApproximatePosition());
      showToast("Position mise à jour (arrondie à ~1 km)", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function removeLocation() {
    try {
      await clearLocation.mutateAsync();
      showToast("Position supprimée. Vous n'apparaissez plus dans Découvrir.", "info");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function deleteAccount() {
    if (!password) {
      setDeleteError("Saisissez votre mot de passe pour confirmer.");
      return;
    }
    setDeleting(true);
    setDeleteError(null);
    try {
      await authApi.deleteAccount(password);
      setDeleteOpen(false);
      await forgetSession();
      showToast("Votre compte et vos données ont été supprimés.", "success");
    } catch (e) {
      setDeleteError(errorMessage(e));
      setDeleting(false);
    }
  }

  return (
    <Screen scroll testID="settings-screen">
      <Header back title="Confidentialité et compte" />
      <View style={{ maxWidth: 560, width: "100%", alignSelf: "center", gap: spacing.xs }}>
        <SectionTitle>Visibilité</SectionTitle>
        <Card>
          <SwitchRow
            label="Apparaître dans Découvrir"
            description="Désactivez pour faire une pause : vos matchs et conversations restent accessibles."
            value={p?.discoverable ?? true}
            onChange={(discoverable) => void updatePrivacy({ discoverable })}
            disabled={privacy.isPending}
            testID="settings-discoverable"
          />
          <SwitchRow
            label="Afficher ma distance"
            description="Les autres voient une distance arrondie, jamais votre position."
            value={p?.showDistance ?? true}
            onChange={(showDistance) => void updatePrivacy({ showDistance })}
            disabled={privacy.isPending}
          />
        </Card>

        <SectionTitle>Localisation</SectionTitle>
        <Card>
          <Text variant="caption" tone="muted">
            {p?.hasLocation && p.locationUpdatedAt
              ? `Position approximative enregistrée ${relativeTime(p.locationUpdatedAt)}.`
              : "Aucune position enregistrée : vous n'apparaissez pas dans Découvrir."}
          </Text>
          <ListRow icon="navigate-outline" label="Mettre à jour ma position" onPress={() => void refreshLocation()} />
          {p?.hasLocation ? <ListRow icon="trash-outline" label="Supprimer ma position" onPress={() => void removeLocation()} destructive /> : null}
        </Card>

        <SectionTitle>Sécurité</SectionTitle>
        <Card>
          <ListRow icon="ban-outline" label="Utilisateurs bloqués" onPress={() => navigation.navigate("BlockedUsers")} testID="settings-blocked" />
        </Card>

        <SectionTitle>Compte</SectionTitle>
        <Card>
          <ListRow icon="mail-outline" label="Email" value={session?.user.email} />
          <ListRow icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} testID="settings-logout" />
          <ListRow icon="trash-outline" label="Supprimer mon compte" destructive onPress={() => setDeleteOpen(true)} testID="settings-delete" />
        </Card>

        <Text variant="caption" tone="subtle" align="center" style={{ marginTop: spacing.lg }}>
          Hearth {Constants.expoConfig?.version ?? ""} · 100 % gratuit, sans publicité.
        </Text>
      </View>

      <Sheet visible={deleteOpen} onClose={() => setDeleteOpen(false)} title="Supprimer mon compte">
        <View style={{ gap: 12 }}>
          <Text tone="muted">
            Votre profil, vos photos, vos likes, vos matchs et vos messages seront définitivement supprimés. Cette action est
            irréversible.
          </Text>
          <TextField
            label="Mot de passe"
            value={password}
            onChangeText={setPassword}
            secureToggle
            error={deleteError}
            autoComplete="current-password"
            testID="delete-password"
          />
          <Button label="Supprimer définitivement" variant="danger" onPress={() => void deleteAccount()} loading={deleting} testID="delete-confirm" />
          <Button label="Annuler" variant="ghost" onPress={() => setDeleteOpen(false)} />
        </View>
      </Sheet>
    </Screen>
  );
}
