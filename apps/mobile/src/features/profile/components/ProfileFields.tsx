import React from "react";
import { StyleSheet, View } from "react-native";
import type { Gender, Interest } from "../../../api/types";
import { GENDER_OPTIONS } from "../../../lib/format";
import { maskDateInput } from "../../../lib/validation";
import { spacing } from "../../../theme";
import { Chip, Stepper, Text, TextField } from "../../../ui";

export const MAX_INTERESTS = 10;

type BasicsProps = {
  firstName: string;
  birthdate: string;
  gender: Gender | null;
  onChange: (patch: Partial<{ firstName: string; birthdate: string; gender: Gender }>) => void;
  errors: { firstName?: string | null; birthdate?: string | null; gender?: string | null };
};

export function BasicsFields({ firstName, birthdate, gender, onChange, errors }: BasicsProps) {
  return (
    <View style={styles.group}>
      <TextField
        label="Prénom"
        value={firstName}
        onChangeText={(v) => onChange({ firstName: v })}
        autoComplete="given-name"
        textContentType="givenName"
        maxLength={40}
        error={errors.firstName}
        testID="field-first-name"
      />
      <TextField
        label="Date de naissance"
        value={birthdate}
        onChangeText={(v) => onChange({ birthdate: maskDateInput(v) })}
        placeholder="JJ/MM/AAAA"
        keyboardType="number-pad"
        helper="Seul votre âge sera affiché."
        error={errors.birthdate}
        testID="field-birthdate"
      />
      <View style={styles.group}>
        <Text variant="label" tone="muted">
          Je suis
        </Text>
        <View style={styles.chips}>
          {GENDER_OPTIONS.map((g) => (
            <Chip key={g.value} label={g.label} selected={gender === g.value} onPress={() => onChange({ gender: g.value })} />
          ))}
        </View>
        {errors.gender ? (
          <Text variant="caption" tone="danger">
            {errors.gender}
          </Text>
        ) : null}
      </View>
    </View>
  );
}

type PreferencesProps = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  onChange: (patch: Partial<{ interestedIn: Gender[]; ageMin: number; ageMax: number; maxDistanceKm: number }>) => void;
  error?: string | null;
};

export function PreferencesFields({ interestedIn, ageMin, ageMax, maxDistanceKm, onChange, error }: PreferencesProps) {
  const toggle = (g: Gender) => onChange({ interestedIn: interestedIn.includes(g) ? interestedIn.filter((x) => x !== g) : [...interestedIn, g] });
  return (
    <View style={styles.group}>
      <Text variant="label" tone="muted">
        Je souhaite rencontrer
      </Text>
      <View style={styles.chips}>
        {GENDER_OPTIONS.map((g) => (
          <Chip key={g.value} label={g.plural} selected={interestedIn.includes(g.value)} onPress={() => toggle(g.value)} />
        ))}
      </View>
      {error ? (
        <Text variant="caption" tone="danger">
          {error}
        </Text>
      ) : null}
      <Stepper
        label="Âge minimum"
        value={ageMin}
        min={18}
        max={ageMax}
        onChange={(v) => onChange({ ageMin: v })}
        format={(v) => `${v} ans`}
        testID="stepper-age-min"
      />
      <Stepper
        label="Âge maximum"
        value={ageMax}
        min={ageMin}
        max={99}
        onChange={(v) => onChange({ ageMax: v })}
        format={(v) => `${v} ans`}
        testID="stepper-age-max"
      />
      <Stepper
        label="Distance max."
        value={maxDistanceKm}
        min={5}
        max={500}
        step={maxDistanceKm >= 100 ? 50 : 5}
        onChange={(v) => onChange({ maxDistanceKm: v })}
        format={(v) => `${v} km`}
        testID="stepper-distance"
      />
    </View>
  );
}

type AboutProps = {
  bio: string;
  city: string;
  interestIds: number[];
  catalog: Interest[];
  onChange: (patch: Partial<{ bio: string; city: string; interestIds: number[] }>) => void;
};

export function AboutFields({ bio, city, interestIds, catalog, onChange }: AboutProps) {
  const toggle = (id: number) => {
    if (interestIds.includes(id)) onChange({ interestIds: interestIds.filter((x) => x !== id) });
    else if (interestIds.length < MAX_INTERESTS) onChange({ interestIds: [...interestIds, id] });
  };
  return (
    <View style={styles.group}>
      <TextField
        label="Quelques mots sur vous"
        value={bio}
        onChangeText={(v) => onChange({ bio: v })}
        multiline
        maxLength={500}
        placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
        helper={`${bio.length}/500`}
        testID="field-bio"
      />
      <TextField
        label="Ville ou quartier (facultatif)"
        value={city}
        onChangeText={(v) => onChange({ city: v })}
        maxLength={80}
        autoComplete="off"
        testID="field-city"
      />
      <Text variant="label" tone="muted">
        Centres d’intérêt ({interestIds.length}/{MAX_INTERESTS})
      </Text>
      <View style={styles.chips}>
        {catalog.map((i) => (
          <Chip key={i.id} label={i.label} selected={interestIds.includes(i.id)} onPress={() => toggle(i.id)} />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  group: { gap: spacing.sm },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
