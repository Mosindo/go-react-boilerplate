import React, { useState } from "react";
import { StyleSheet, Switch, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/profile";
import type { Gender, Preferences } from "../../api/types";
import type { AppStackParamList } from "../../navigation/types";
import { queryKeys } from "../../state/queryClient";
import { useMyProfile, useSetMyProfile } from "../../state/queries";
import { Button, Chip, ChoiceList, IconButton, LoadingState, Screen, Text, colors, radii, showToast, spacing } from "../../ui";
import { interestedInLabels } from "../../utils/format";

type Props = NativeStackScreenProps<AppStackParamList, "Preferences">;

const interestedOptions = (Object.keys(interestedInLabels) as Gender[]).map((value) => ({ value, label: interestedInLabels[value] }));
const distances = [5, 10, 25, 50, 100, 200, 300];

export default function PreferencesScreen({ navigation }: Props) {
  const { data } = useMyProfile();
  if (!data) return <LoadingState />;
  return <PreferencesForm initial={data.preferences} onSaved={() => navigation.goBack()} />;
}

function Stepper({
  label,
  value,
  min,
  max,
  onChange,
  testID
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  onChange: (v: number) => void;
  testID?: string;
}) {
  return (
    <View style={styles.stepper}>
      <Text tone="muted">{label}</Text>
      <View style={styles.stepperControls}>
        <IconButton icon="remove" label={`${label} moins`} size={18} onPress={() => onChange(Math.max(min, value - 1))} disabled={value <= min} />
        <Text variant="heading" style={styles.stepperValue} testID={testID}>
          {value}
        </Text>
        <IconButton icon="add" label={`${label} plus`} size={18} onPress={() => onChange(Math.min(max, value + 1))} disabled={value >= max} />
      </View>
    </View>
  );
}

function PreferencesForm({ initial, onSaved }: { initial: Preferences; onSaved: () => void }) {
  const setProfile = useSetMyProfile();
  const client = useQueryClient();
  const [prefs, setPrefs] = useState<Preferences>(initial);
  const [saving, setSaving] = useState(false);
  const update = (patch: Partial<Preferences>) => setPrefs((p) => ({ ...p, ...patch }));

  const toggleGender = (g: Gender) =>
    update({ interestedIn: prefs.interestedIn.includes(g) ? prefs.interestedIn.filter((v) => v !== g) : [...prefs.interestedIn, g] });

  const save = async () => {
    if (prefs.interestedIn.length === 0) {
      showToast("Choisissez au moins une option.", "error");
      return;
    }
    setSaving(true);
    try {
      setProfile(await profileApi.updatePreferences(prefs));
      client.removeQueries({ queryKey: queryKeys.discovery });
      showToast("Critères enregistrés", "success");
      onSaved();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setSaving(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]} footer={<Button label="Enregistrer" onPress={save} loading={saving} testID="preferences-save" />}>
      <View style={styles.body}>
        <View style={styles.section}>
          <Text variant="heading">Je souhaite rencontrer</Text>
          <ChoiceList options={interestedOptions} selected={prefs.interestedIn} onToggle={toggleGender} multiple />
        </View>
        <View style={styles.section}>
          <Text variant="heading">Âge</Text>
          <View style={styles.card}>
            <Stepper label="Minimum" value={prefs.ageMin} min={18} max={prefs.ageMax} onChange={(v) => update({ ageMin: v })} />
            <Stepper label="Maximum" value={prefs.ageMax} min={prefs.ageMin} max={99} onChange={(v) => update({ ageMax: v })} />
          </View>
        </View>
        <View style={styles.section}>
          <Text variant="heading">Distance maximale</Text>
          <View style={styles.chips}>
            {distances.map((d) => (
              <Chip key={d} label={`${d} km`} selected={prefs.maxDistanceKm === d} onPress={() => update({ maxDistanceKm: d })} />
            ))}
          </View>
        </View>
        <View style={styles.section}>
          <Text variant="heading">Confidentialité</Text>
          <View style={styles.card}>
            <ToggleRow
              title="Afficher ma distance"
              description="Les autres voient une distance arrondie, jamais votre position."
              value={prefs.showDistance}
              onChange={(v) => update({ showDistance: v })}
            />
            <ToggleRow
              title="Profil visible"
              description="Désactivez pour faire une pause : vous n'apparaîtrez plus dans la découverte. Vos matchs restent."
              value={prefs.discoverable}
              onChange={(v) => update({ discoverable: v })}
              testID="preferences-discoverable"
            />
          </View>
        </View>
      </View>
    </Screen>
  );
}

function ToggleRow({
  title,
  description,
  value,
  onChange,
  testID
}: {
  title: string;
  description: string;
  value: boolean;
  onChange: (v: boolean) => void;
  testID?: string;
}) {
  return (
    <View style={styles.toggle}>
      <View style={styles.toggleText}>
        <Text variant="bodyStrong">{title}</Text>
        <Text variant="caption" tone="muted">
          {description}
        </Text>
      </View>
      <Switch
        value={value}
        onValueChange={onChange}
        accessibilityLabel={title}
        trackColor={{ false: colors.surfaceStrong, true: colors.primary }}
        thumbColor={colors.text}
        testID={testID}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.xl, paddingVertical: spacing.md },
  section: { gap: spacing.sm },
  card: { backgroundColor: colors.surface, borderRadius: radii.lg, padding: spacing.md, gap: spacing.md },
  stepper: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  stepperControls: { flexDirection: "row", alignItems: "center", gap: spacing.md },
  stepperValue: { minWidth: 32, textAlign: "center" },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  toggle: { flexDirection: "row", alignItems: "center", gap: spacing.md },
  toggleText: { flex: 1, gap: 2 }
});
