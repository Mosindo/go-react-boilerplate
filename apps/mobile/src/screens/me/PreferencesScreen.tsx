import { useNavigation } from "@react-navigation/native";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, Preferences } from "../../api/types";
import { Stepper } from "../../components/Stepper";
import { useOwnProfile, useSetProfile } from "../../hooks/queries";
import { Button, Chip, LoadingState, Screen, Text, TopBar, showToast } from "../../ui";
import { interestedInLabels } from "../../utils/format";

const distances = [5, 10, 25, 50, 100, 200, 500];

export default function PreferencesScreen() {
  const profile = useOwnProfile();
  if (!profile.data) {
    return (
      <Screen>
        <TopBar back title="Préférences" />
        <LoadingState />
      </Screen>
    );
  }
  return <PreferencesForm initial={profile.data.preferences} hasLocation={profile.data.hasLocation} />;
}

function PreferencesForm({ initial, hasLocation }: { initial: Preferences; hasLocation: boolean }) {
  const navigation = useNavigation();
  const setProfile = useSetProfile();
  const [prefs, setPrefs] = useState<Preferences>(initial);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const toggle = (g: Gender) =>
    setPrefs((p) => ({ ...p, interestedIn: p.interestedIn.includes(g) ? p.interestedIn.filter((x) => x !== g) : [...p.interestedIn, g] }));

  const save = async () => {
    if (prefs.interestedIn.length === 0) return setError("Choisissez au moins une option.");
    setSaving(true);
    setError(null);
    try {
      setProfile(await profileApi.updatePreferences(prefs));
      showToast("Préférences enregistrées.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Screen scroll footer={<Button label="Enregistrer" onPress={save} loading={saving} size="lg" testID="preferences-save" />}>
      <TopBar back title="Préférences" />
      <View style={styles.body}>
        <Text variant="heading">Je souhaite rencontrer</Text>
        <View style={styles.chips}>
          {(Object.keys(interestedInLabels) as Gender[]).map((g) => (
            <Chip key={g} label={interestedInLabels[g]} selected={prefs.interestedIn.includes(g)} onPress={() => toggle(g)} />
          ))}
        </View>
        <Text variant="heading">Âge</Text>
        <Stepper
          label="Minimum"
          value={prefs.ageMin}
          min={18}
          max={prefs.ageMax}
          suffix=" ans"
          onChange={(v) => setPrefs((p) => ({ ...p, ageMin: v }))}
        />
        <Stepper
          label="Maximum"
          value={prefs.ageMax}
          min={prefs.ageMin}
          max={99}
          suffix=" ans"
          onChange={(v) => setPrefs((p) => ({ ...p, ageMax: v }))}
        />
        <Text variant="heading">Distance maximale</Text>
        <View style={styles.chips}>
          {distances.map((d) => (
            <Chip
              key={d}
              label={`${d} km`}
              selected={prefs.maxDistanceKm === d}
              onPress={() => setPrefs((p) => ({ ...p, maxDistanceKm: d }))}
            />
          ))}
        </View>
        {!hasLocation ? (
          <Text variant="caption" tone="muted">
            Activez votre position dans Confidentialité pour que la distance soit prise en compte.
          </Text>
        ) : null}
        {error ? <Text tone="danger">{error}</Text> : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: 14, paddingBottom: 16 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
