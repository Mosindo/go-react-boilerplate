import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Preferences } from "../../api/types";
import { getApproximatePosition } from "../../media/device";
import type { AppScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { setOwnProfile, useOwnProfile } from "../../state/hooks";
import { Button, ConfirmDialog, LoadingState, NavRow, Screen, Text, ToggleRow, showToast } from "../../ui";

export default function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const { data } = useOwnProfile();
  const { signOut } = useAuth();
  const [busy, setBusy] = useState<string | null>(null);
  const [confirmLogout, setConfirmLogout] = useState(false);

  if (!data) {
    return <LoadingState />;
  }

  async function run(label: string, action: () => Promise<void>) {
    setBusy(label);
    try {
      await action();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(null);
    }
  }

  const updatePrefs = (patch: Partial<Preferences>) =>
    run("prefs", async () => {
      setOwnProfile(await profileApi.updatePreferences({ ...data.preferences, ...patch }));
    });

  const located = data.profile?.hasLocation;

  return (
    <Screen scroll>
      <Text variant="heading">Confidentialité</Text>
      <ToggleRow
        description="Désactivez pour mettre votre profil en pause. Vos matchs et conversations restent accessibles."
        disabled={busy === "prefs"}
        label="Apparaître dans la découverte"
        onChange={(isDiscoverable) => updatePrefs({ isDiscoverable })}
        testID="settings-discoverable"
        value={data.preferences.isDiscoverable}
      />
      <ToggleRow
        description="Les autres voient une distance approximative (jamais votre position)."
        disabled={busy === "prefs"}
        label="Afficher la distance"
        onChange={(showDistance) => updatePrefs({ showDistance })}
        value={data.preferences.showDistance}
      />

      <Text variant="heading">Localisation</Text>
      <Text tone="muted" variant="caption">
        {located
          ? "Une position approximative (arrondie à ~1 km) est enregistrée."
          : "Aucune position enregistrée : la distance nâest pas utilisée pour vos suggestions."}
      </Text>
      <Button
        icon="locate-outline"
        label={located ? "Mettre à jour ma position" : "Utiliser ma position"}
        loading={busy === "locate"}
        onPress={() =>
          run("locate", async () => {
            const pos = await getApproximatePosition();
            setOwnProfile(await profileApi.updateLocation(pos.latitude, pos.longitude));
            showToast("Position mise à jour.", "success");
          })
        }
        variant="secondary"
      />
      {located ? (
        <Button
          label="Effacer ma position"
          loading={busy === "clear"}
          onPress={() =>
            run("clear", async () => {
              setOwnProfile(await profileApi.clearLocation());
              showToast("Position effacée.", "success");
            })
          }
          variant="ghost"
        />
      ) : null}

      <Text variant="heading">Sécurité</Text>
      <NavRow
        icon="ban-outline"
        label="Membres bloqués"
        onPress={() => navigation.navigate("Blocked")}
        testID="settings-blocked"
      />

      <Text variant="heading">Compte</Text>
      <NavRow icon="log-out-outline" label="Se déconnecter" onPress={() => setConfirmLogout(true)} testID="settings-logout" />
      <NavRow
        icon="trash-outline"
        label="Supprimer mon compte"
        onPress={() => navigation.navigate("DeleteAccount")}
        testID="settings-delete"
        tone="danger"
      />

      <ConfirmDialog
        confirmLabel="Se déconnecter"
        onCancel={() => setConfirmLogout(false)}
        onConfirm={() => {
          setConfirmLogout(false);
          void signOut();
        }}
        title="Se déconnecter ?"
        visible={confirmLogout}
      />
    </Screen>
  );
}
