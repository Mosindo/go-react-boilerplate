import React from "react";
import { StyleSheet, View } from "react-native";
import type { Preferences } from "../../api/types";
import { GENDER_OPTIONS, type Gender } from "../../lib/format";
import { AppText, Chip, Section, Stepper } from "../../ui";

type Props = { value: Preferences; onChange: (next: Preferences) => void };

export const DEFAULT_PREFERENCES: Preferences = { interestedIn: [], minAge: 18, maxAge: 45, maxDistanceKm: 30 };

export function PreferencesForm({ value, onChange }: Props) {
  const toggle = (g: Gender) => {
    const next = value.interestedIn.includes(g)
      ? value.interestedIn.filter((x) => x !== g)
      : [...value.interestedIn, g];
    onChange({ ...value, interestedIn: next });
  };
  return (
    <View style={styles.wrap}>
      <View style={styles.group}>
        <AppText variant="heading">Je souhaite rencontrer</AppText>
        <View style={styles.chips}>
          {GENDER_OPTIONS.map((g) => (
            <Chip
              key={g.value}
              label={g.plural}
              onPress={() => toggle(g.value)}
              selected={value.interestedIn.includes(g.value)}
              testID={`interested-${g.value}`}
            />
          ))}
        </View>
      </View>
      <Section title="Âge">
        <Stepper
          label="Âge minimum"
          max={value.maxAge}
          min={18}
          onChange={(minAge) => onChange({ ...value, minAge })}
          testID="pref-min-age"
          value={value.minAge}
        />
        <Stepper
          label="Âge maximum"
          max={99}
          min={value.minAge}
          onChange={(maxAge) => onChange({ ...value, maxAge })}
          testID="pref-max-age"
          value={value.maxAge}
        />
      </Section>
      <Section title="Distance">
        <Stepper
          label="Rayon de recherche"
          max={500}
          min={5}
          onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
          step={5}
          testID="pref-distance"
          unit="km"
          value={value.maxDistanceKm}
        />
      </Section>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 20 },
  group: { gap: 10 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
