import React from "react";
import { View } from "react-native";
import type { Gender, Preferences } from "../../api/types";
import { genders, interestedInLabels } from "../../lib/labels";
import { Chip, ChipRow, SectionTitle, Stepper, Text } from "../../ui";

const distances = [5, 10, 25, 50, 100, 200];

export const defaultPreferences: Preferences = { interestedIn: [], ageMin: 18, ageMax: 45, maxDistanceKm: 50 };

export function PreferencesForm({ value, onChange }: { value: Preferences; onChange: (value: Preferences) => void }) {
  const toggleGender = (g: Gender) => {
    const next = value.interestedIn.includes(g) ? value.interestedIn.filter((x) => x !== g) : [...value.interestedIn, g];
    onChange({ ...value, interestedIn: next });
  };
  return (
    <View>
      <SectionTitle>Je souhaite rencontrer</SectionTitle>
      <ChipRow>
        {genders.map((g) => (
          <Chip
            key={g}
            label={interestedInLabels[g]}
            selected={value.interestedIn.includes(g)}
            onPress={() => toggleGender(g)}
            testID={`interested-${g}`}
          />
        ))}
      </ChipRow>
      <SectionTitle>Âge</SectionTitle>
      <View style={{ gap: 8 }}>
        <Stepper
          label="Minimum"
          value={value.ageMin}
          min={18}
          max={value.ageMax}
          suffix=" ans"
          onChange={(ageMin) => onChange({ ...value, ageMin })}
        />
        <Stepper
          label="Maximum"
          value={value.ageMax}
          min={value.ageMin}
          max={99}
          suffix=" ans"
          onChange={(ageMax) => onChange({ ...value, ageMax })}
        />
      </View>
      <SectionTitle>Distance maximale</SectionTitle>
      <ChipRow>
        {distances.map((d) => (
          <Chip
            key={d}
            label={`${d} km`}
            selected={value.maxDistanceKm === d}
            onPress={() => onChange({ ...value, maxDistanceKm: d })}
            testID={`distance-${d}`}
          />
        ))}
      </ChipRow>
      <Text variant="caption" tone="subtle" style={{ marginTop: 10 }}>
        Les critères sont appliqués dans les deux sens : vous ne voyez que les personnes qui souhaitent aussi vous rencontrer.
      </Text>
    </View>
  );
}
