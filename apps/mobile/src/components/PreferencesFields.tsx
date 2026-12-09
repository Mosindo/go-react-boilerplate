import React from "react";
import { StyleSheet, View } from "react-native";
import type { Gender, Preferences } from "../api/types";
import { SEEKING_LABELS } from "../lib/format";
import { MAX_AGE, MIN_AGE } from "../lib/validation";
import { spacing } from "../theme";
import { Chip, Stepper, Text } from "../ui";

const GENDERS: Gender[] = ["woman", "man", "nonbinary"];

/** Who to meet, age range and distance: shared by onboarding and settings. */
export function PreferencesFields({ value, onChange }: { value: Preferences; onChange: (next: Preferences) => void }) {
  return (
    <View style={styles.wrap}>
      <Text variant="label">Je souhaite rencontrer</Text>
      <View style={styles.chips}>
        {GENDERS.map((g) => {
          const selected = value.interestedIn.includes(g);
          return (
            <Chip
              key={g}
              label={SEEKING_LABELS[g]}
              onPress={() =>
                onChange({
                  ...value,
                  interestedIn: selected ? value.interestedIn.filter((x) => x !== g) : [...value.interestedIn, g]
                })
              }
              selected={selected}
              testID={`seeking-${g}`}
            />
          );
        })}
      </View>
      <Stepper
        label="Âge minimum"
        max={value.ageMax}
        min={MIN_AGE}
        onChange={(ageMin) => onChange({ ...value, ageMin })}
        suffix=" ans"
        value={value.ageMin}
      />
      <Stepper
        label="Âge maximum"
        max={MAX_AGE}
        min={value.ageMin}
        onChange={(ageMax) => onChange({ ...value, ageMax })}
        suffix=" ans"
        value={value.ageMax}
      />
      <Stepper
        label="Distance maximum"
        max={500}
        min={5}
        onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
        step={5}
        suffix=" km"
        value={value.maxDistanceKm}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.sm },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
