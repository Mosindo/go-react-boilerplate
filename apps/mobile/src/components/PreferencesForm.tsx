import React from "react";
import { StyleSheet, View } from "react-native";
import type { Preferences } from "../api/types";
import { spacing } from "../theme/tokens";
import { GENDERS, seekingLabel, type Gender } from "../utils/format";
import { ChoiceGroup } from "./ChoiceGroup";
import { Stepper } from "./Stepper";

export const DEFAULT_PREFERENCES: Preferences = { interestedIn: [], ageMin: 18, ageMax: 45, maxDistanceKm: 50 };

const DISTANCES = [5, 10, 25, 50, 100, 200, 500] as const;

type Props = {
  value: Preferences;
  onChange: (value: Preferences) => void;
};

export function PreferencesForm({ value, onChange }: Props) {
  const toggleGender = (g: Gender) => {
    const has = value.interestedIn.includes(g);
    onChange({ ...value, interestedIn: has ? value.interestedIn.filter((x) => x !== g) : [...value.interestedIn, g] });
  };
  return (
    <View style={styles.wrap}>
      <ChoiceGroup
        label="Je souhaite rencontrer"
        options={GENDERS.map((g) => ({ value: g, label: seekingLabel(g) }))}
        selected={value.interestedIn}
        onToggle={toggleGender}
        hint="Plusieurs choix possibles."
        testIDPrefix="seeking"
      />
      <Stepper
        label="Âge minimum"
        value={value.ageMin}
        min={18}
        max={value.ageMax}
        onChange={(ageMin) => onChange({ ...value, ageMin })}
        suffix="ans"
        testID="age-min"
      />
      <Stepper
        label="Âge maximum"
        value={value.ageMax}
        min={value.ageMin}
        max={99}
        onChange={(ageMax) => onChange({ ...value, ageMax })}
        suffix="ans"
        testID="age-max"
      />
      <ChoiceGroup
        label="Distance maximale"
        options={DISTANCES.map((d) => ({ value: String(d), label: `${d} km` }))}
        selected={[String(value.maxDistanceKm)]}
        onToggle={(d) => onChange({ ...value, maxDistanceKm: Number(d) })}
        hint="Utilisée seulement si vous partagez votre position."
        testIDPrefix="distance"
      />
    </View>
  );
}

const styles = StyleSheet.create({ wrap: { gap: spacing.lg } });
