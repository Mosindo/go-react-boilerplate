import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Preferences } from "../../api/types";
import { PreferencesFields } from "../../components/PreferencesFields";
import type { AppScreenProps } from "../../navigation/types";
import { setOwnProfile, useOwnProfile } from "../../state/hooks";
import { Button, LoadingState, Screen, Text, showToast } from "../../ui";

function Form({ initial, onDone }: { initial: Preferences; onDone: () => void }) {
  const [prefs, setPrefs] = useState(initial);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function save() {
    if (prefs.interestedIn.length === 0) {
      setError("Choisissez au moins une option.");
      return;
    }
    setSaving(true);
    try {
      setOwnProfile(await profileApi.updatePreferences(prefs));
      showToast("Préférences enregistrées.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  }

  return (
    <Screen footer={<Button label="Enregistrer" loading={saving} onPress={save} testID="preferences-save" />} scroll>
      <PreferencesFields onChange={setPrefs} value={prefs} />
      <Text tone="subtle" variant="caption">
        Les critères sont appliqués dans les deux sens : vous ne voyez que des personnes qui souhaitent aussi vous rencontrer.
      </Text>
      {error ? <Text tone="danger">{error}</Text> : null}
    </Screen>
  );
}

export default function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const { data } = useOwnProfile();
  if (!data) {
    return <LoadingState />;
  }
  return <Form initial={data.preferences} onDone={() => navigation.goBack()} />;
}
