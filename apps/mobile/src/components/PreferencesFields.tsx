import React from "react";
import { View } from "react-native";
import type { Gender, Preferences } from "../api/types";
import { Chip, ChipGroup, Text } from "../ui";
import { GENDER_OPTIONS } from "../utils/format";
import { MAX_AGE, MIN_AGE } from "../utils/validation";
import { NumberStepper } from "./NumberStepper";

export const DEFAULT_PREFERENCES: Preferences = { interestedIn: [], minAge: 18, maxAge: 45, maxDistanceKm: 50 };

type Props = { value: Preferences; onChange: (value: Preferences) => void; error?: string | null };

export function validatePreferences(value: Preferences): string | null {
  if (value.interestedIn.length === 0) return "Choisissez au moins une option.";
  if (value.minAge > value.maxAge) return "L'âge minimum doit être inférieur à l'âge maximum.";
  return null;
}

export function PreferencesFields({ value, onChange, error }: Props) {
  const toggle = (gender: Gender) => {
    const has = value.interestedIn.includes(gender);
    onChange({
      ...value,
      interestedIn: has ? value.interestedIn.filter((item) => item !== gender) : [...value.interestedIn, gender]
    });
  };
  return (
    <View style={{ gap: 16 }}>
      <View style={{ gap: 8 }}>
        <Text variant="label">Je souhaite rencontrer</Text>
        <ChipGroup>
          {GENDER_OPTIONS.map((option) => (
            <Chip
              key={option.value}
              label={option.plural}
              onPress={() => toggle(option.value)}
              selected={value.interestedIn.includes(option.value)}
              testID={`onboarding-interested-${option.value}`}
            />
          ))}
        </ChipGroup>
        {error ? (
          <Text color="danger" variant="caption">
            {error}
          </Text>
        ) : null}
      </View>
      <View style={{ gap: 8 }}>
        <Text variant="label">Tranche d&apos;âge</Text>
        <NumberStepper
          label="À partir de"
          max={value.maxAge}
          min={MIN_AGE}
          onChange={(minAge) => onChange({ ...value, minAge })}
          testID="pref-min-age"
          unit="ans"
          value={value.minAge}
        />
        <NumberStepper
          label="Jusqu'à"
          max={MAX_AGE}
          min={value.minAge}
          onChange={(maxAge) => onChange({ ...value, maxAge })}
          testID="pref-max-age"
          unit="ans"
          value={value.maxAge}
        />
      </View>
      <View style={{ gap: 8 }}>
        <Text variant="label">Distance maximale</Text>
        <NumberStepper
          label="Rayon"
          max={500}
          min={5}
          onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
          step={5}
          testID="pref-distance"
          unit="km"
          value={value.maxDistanceKm}
        />
        <Text color="textMuted" variant="caption">
          La distance s&apos;applique quand vous et l&apos;autre personne avez partagé une position approximative.
        </Text>
      </View>
    </View>
  );
}
