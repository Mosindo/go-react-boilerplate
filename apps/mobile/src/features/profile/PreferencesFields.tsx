import React from "react";
import { StyleSheet, View } from "react-native";
import type { Gender, Preferences } from "../../api/types";
import { genderPluralLabels } from "../../utils/format";
import { Chip, Stepper, Text } from "../../ui";

const genders: Gender[] = ["woman", "man", "nonbinary"];

type Props = { value: Preferences; onChange: (next: Preferences) => void };

export function PreferencesFields({ value, onChange }: Props) {
  const toggle = (g: Gender) => {
    const has = value.interestedIn.includes(g);
    if (has && value.interestedIn.length === 1) return; // at least one
    onChange({ ...value, interestedIn: has ? value.interestedIn.filter((x) => x !== g) : [...value.interestedIn, g] });
  };

  return (
    <View style={styles.stack}>
      <View style={styles.tight}>
        <Text variant="label" tone="muted">
          Je souhaite rencontrer
        </Text>
        <View style={styles.chips}>
          {genders.map((g) => (
            <Chip
              key={g}
              label={genderPluralLabels[g]}
              selected={value.interestedIn.includes(g)}
              onPress={() => toggle(g)}
              testID={`pref-${g}`}
            />
          ))}
        </View>
      </View>
      <View>
        <Stepper
          label="Âge minimum"
          value={value.ageMin}
          min={18}
          max={value.ageMax}
          suffix=" ans"
          onChange={(ageMin) => onChange({ ...value, ageMin })}
        />
        <Stepper
          label="Âge maximum"
          value={value.ageMax}
          min={value.ageMin}
          max={99}
          suffix=" ans"
          onChange={(ageMax) => onChange({ ...value, ageMax })}
        />
        <Stepper
          label="Distance maximale"
          value={value.maxDistanceKm}
          min={5}
          max={500}
          step={5}
          suffix=" km"
          onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
        />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  stack: { gap: 16 },
  tight: { gap: 8 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
