import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/profile";
import { errorMessage } from "../../api/errors";
import type { Preferences } from "../../api/types";
import { InterestedInPicker, Stepper } from "../../components/Pickers";
import { useMyProfile, useProfileMutation } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Loading, Screen, Text, showToast } from "../../ui";

function Form({ initial, hasLocation, onDone }: { initial: Preferences; hasLocation: boolean; onDone: () => void }) {
  const [prefs, setPrefs] = useState(initial);
  const save = useProfileMutation(profileApi.updatePreferences);
  const set = (patch: Partial<Preferences>) => setPrefs((p) => ({ ...p, ...patch }));

  const submit = async () => {
    if (prefs.interestedIn.length === 0) {
      showToast("Choisissez au moins une option.", "error");
      return;
    }
    try {
      await save.mutateAsync(prefs);
      showToast("Préférences enregistrées", "success");
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen
      scroll
      header={<Header title="Préférences" onBack={onDone} />}
      footer={<Button label="Enregistrer" testID="preferences-save" loading={save.isPending} onPress={submit} />}
    >
      <View style={styles.body}>
        <Text variant="heading">Je souhaite rencontrer</Text>
        <InterestedInPicker value={prefs.interestedIn} onChange={(interestedIn) => set({ interestedIn })} />
        <Text variant="heading" style={styles.section}>
          Âge
        </Text>
        <Stepper
          label="Minimum"
          value={prefs.ageMin}
          min={18}
          max={prefs.ageMax}
          unit="ans"
          onChange={(ageMin) => set({ ageMin })}
        />
        <Stepper
          label="Maximum"
          value={prefs.ageMax}
          min={prefs.ageMin}
          max={99}
          unit="ans"
          onChange={(ageMax) => set({ ageMax })}
        />
        <Text variant="heading" style={styles.section}>
          Distance maximale
        </Text>
        <Stepper
          label="Rayon"
          value={prefs.maxDistanceKm}
          min={5}
          max={500}
          step={prefs.maxDistanceKm >= 100 ? 25 : 5}
          unit="km"
          onChange={(maxDistanceKm) => set({ maxDistanceKm })}
        />
        {!hasLocation ? (
          <Text variant="caption" tone="muted">
            Activez votre position dans « Mes informations » pour filtrer par distance.
          </Text>
        ) : null}
        <Text variant="caption" tone="subtle">
          Les préférences sont réciproques : vous ne voyez que les personnes qui recherchent aussi quelqu&apos;un comme
          vous.
        </Text>
      </View>
    </Screen>
  );
}

export default function PreferencesScreen({ navigation }: MainScreenProps<"Preferences">) {
  const profile = useMyProfile();
  if (!profile.data) return <Loading />;
  return <Form initial={profile.data.preferences} hasLocation={profile.data.hasLocation} onDone={navigation.goBack} />;
}

const styles = StyleSheet.create({
  body: { gap: spacing.sm },
  section: { marginTop: spacing.lg }
});
