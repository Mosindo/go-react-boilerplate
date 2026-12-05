import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Preferences } from "../../api/types";
import { DEFAULT_PREFERENCES, PreferencesForm } from "../../components/PreferencesForm";
import { LocationCard } from "../../components/LocationCard";
import { useMyProfile, useSetMyProfile } from "../../hooks/queries";
import type { RootScreenProps } from "../../navigation/types";
import { Button, Screen, showToast } from "../../ui";
import { resetDeck } from "../discover/deckEvents";

export default function PreferencesScreen({ navigation }: RootScreenProps<"Preferences">) {
  const profile = useMyProfile();
  const setProfile = useSetMyProfile();
  const [prefs, setPrefs] = useState<Preferences>(profile.data?.preferences ?? DEFAULT_PREFERENCES);
  const [saving, setSaving] = useState(false);

  const save = async () => {
    if (prefs.interestedIn.length === 0) {
      showToast("Choisissez au moins une option.", "error");
      return;
    }
    setSaving(true);
    try {
      setProfile(await profileApi.savePreferences(prefs));
      resetDeck();
      showToast("Préférences enregistrées.", "success");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setSaving(false);
    }
  };

  return (
    <Screen
      title="Préférences"
      onBack={() => navigation.goBack()}
      scroll
      testID="preferences-screen"
      footer={<Button label="Enregistrer" onPress={save} loading={saving} testID="preferences-save" />}
    >
      <PreferencesForm value={prefs} onChange={setPrefs} />
      <LocationCard hasLocation={profile.data?.profile?.hasLocation ?? false} />
    </Screen>
  );
}
