import React from "react";
import { StyleSheet, View } from "react-native";
import { GENDERS, type Gender, type Interest } from "../../api/types";
import { useTheme } from "../../theme";
import { Chip, Input, Loading, Stepper, Text } from "../../shared/ui";
import { MAX_AGE, MAX_BIO_LENGTH, MAX_CITY_LENGTH, MAX_INTERESTS, MIN_AGE } from "../../utils/validation";
import { genderLabels, interestedInLabels } from "./labels";

export type BasicsValue = { firstName: string; birthdate: string; gender: Gender | null };
export type BasicsErrors = { firstName?: string | null; birthdate?: string | null; gender?: string | null };

export function BasicsFields({
  value,
  errors,
  onChange
}: {
  value: BasicsValue;
  errors: BasicsErrors;
  onChange: (next: BasicsValue) => void;
}) {
  const { spacing } = useTheme();
  return (
    <View style={{ gap: spacing.lg }}>
      <Input
        label="First name"
        value={value.firstName}
        onChangeText={(firstName) => onChange({ ...value, firstName })}
        autoComplete="given-name"
        maxLength={40}
        error={errors.firstName}
        testID="onboarding-first-name-input"
      />
      <Input
        label="Birthdate"
        value={value.birthdate}
        onChangeText={(birthdate) => onChange({ ...value, birthdate })}
        placeholder="YYYY-MM-DD"
        keyboardType="numbers-and-punctuation"
        maxLength={10}
        hint="Only your age is shown on your profile."
        error={errors.birthdate}
        testID="onboarding-birthdate-input"
      />
      <View>
        <Text variant="label" style={{ marginBottom: spacing.xs }}>
          I am a
        </Text>
        <View style={styles.wrap} accessibilityRole="radiogroup">
          {GENDERS.map((gender) => (
            <Chip
              key={gender}
              label={genderLabels[gender]}
              selected={value.gender === gender}
              onPress={() => onChange({ ...value, gender })}
              testID={`onboarding-gender-${gender}`}
            />
          ))}
        </View>
        {errors.gender ? (
          <Text variant="caption" tone="danger" style={{ marginTop: spacing.xxs }}>
            {errors.gender}
          </Text>
        ) : null}
      </View>
    </View>
  );
}

export type PreferencesValue = { interestedIn: Gender[]; minAge: number; maxAge: number; maxDistanceKm: number };

export function PreferencesFields({
  value,
  error,
  onChange
}: {
  value: PreferencesValue;
  error?: string | null;
  onChange: (next: PreferencesValue) => void;
}) {
  const { spacing } = useTheme();
  function toggle(gender: Gender) {
    const has = value.interestedIn.includes(gender);
    onChange({
      ...value,
      interestedIn: has ? value.interestedIn.filter((item) => item !== gender) : [...value.interestedIn, gender]
    });
  }
  return (
    <View style={{ gap: spacing.lg }}>
      <View>
        <Text variant="label" style={{ marginBottom: spacing.xs }}>
          Show me
        </Text>
        <View style={styles.wrap}>
          {GENDERS.map((gender) => (
            <Chip
              key={gender}
              label={interestedInLabels[gender]}
              selected={value.interestedIn.includes(gender)}
              onPress={() => toggle(gender)}
              testID={`onboarding-interested-${gender}`}
            />
          ))}
        </View>
      </View>
      <View>
        <Text variant="label">Age range</Text>
        <Stepper
          label="From"
          value={value.minAge}
          min={MIN_AGE}
          max={value.maxAge}
          onChange={(minAge) => onChange({ ...value, minAge })}
          testID="preferences-min-age"
        />
        <Stepper
          label="To"
          value={value.maxAge}
          min={value.minAge}
          max={MAX_AGE}
          onChange={(maxAge) => onChange({ ...value, maxAge })}
          testID="preferences-max-age"
        />
      </View>
      <View>
        <Text variant="label">Distance</Text>
        <Stepper
          label="Up to"
          value={value.maxDistanceKm}
          min={5}
          max={500}
          step={5}
          unit="km"
          onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
          testID="preferences-distance"
        />
        <Text variant="caption" tone="muted">
          Distance applies when you share an approximate location.
        </Text>
      </View>
      {error ? (
        <Text variant="caption" tone="danger">
          {error}
        </Text>
      ) : null}
    </View>
  );
}

export type AboutValue = { bio: string; city: string; interestIds: number[] };

export function AboutFields({
  value,
  interests,
  interestsLoading,
  onChange
}: {
  value: AboutValue;
  interests: Interest[] | undefined;
  interestsLoading: boolean;
  onChange: (next: AboutValue) => void;
}) {
  const { spacing } = useTheme();
  const atLimit = value.interestIds.length >= MAX_INTERESTS;
  function toggle(id: number) {
    const has = value.interestIds.includes(id);
    onChange({ ...value, interestIds: has ? value.interestIds.filter((item) => item !== id) : [...value.interestIds, id] });
  }
  return (
    <View style={{ gap: spacing.lg }}>
      <Input
        label="About you"
        value={value.bio}
        onChangeText={(bio) => onChange({ ...value, bio })}
        multiline
        maxLength={MAX_BIO_LENGTH}
        placeholder="What makes a good Sunday? What are you curious about?"
        hint={`${value.bio.length}/${MAX_BIO_LENGTH}`}
        testID="onboarding-bio-input"
      />
      <Input
        label="City"
        value={value.city}
        onChangeText={(city) => onChange({ ...value, city })}
        maxLength={MAX_CITY_LENGTH}
        placeholder="Lyon"
        autoComplete="off"
        testID="onboarding-city-input"
      />
      <View>
        <Text variant="label">Interests</Text>
        <Text variant="caption" tone="muted" style={{ marginBottom: spacing.xs }}>
          Pick up to {MAX_INTERESTS}. Shared interests are highlighted for both of you.
        </Text>
        {interestsLoading ? (
          <Loading />
        ) : (
          <View style={styles.wrap}>
            {(interests ?? []).map((interest) => {
              const selected = value.interestIds.includes(interest.id);
              return (
                <Chip
                  key={interest.id}
                  label={interest.label}
                  selected={selected}
                  disabled={!selected && atLimit}
                  onPress={() => toggle(interest.id)}
                  testID={`interest-chip-${interest.slug}`}
                />
              );
            })}
          </View>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
