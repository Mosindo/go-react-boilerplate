import React, { useMemo, useRef, useState } from "react";
import { StyleSheet, TextInput, View } from "react-native";
import type { Gender, OwnProfile, ProfileInput } from "../../api/types";
import { genderLabels } from "../../utils/format";
import { firstNameProblem, parseBirthdate } from "../../utils/validation";
import { Chip, Text, TextField } from "../../ui";
import { useInterests } from "./hooks";

const MAX_INTERESTS = 10;
const genders: Gender[] = ["woman", "man", "nonbinary"];

export type ProfileFormState = {
  firstName: string;
  day: string;
  month: string;
  year: string;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
};

export function initialProfileForm(profile: OwnProfile | null | undefined): ProfileFormState {
  const [year = "", month = "", day = ""] = profile?.birthdate?.split("-") ?? [];
  return {
    firstName: profile?.firstName ?? "",
    day,
    month,
    year,
    gender: profile?.gender ?? null,
    bio: profile?.bio ?? "",
    jobTitle: profile?.jobTitle ?? "",
    city: profile?.city ?? "",
    interestIds: profile?.interests.map((i) => i.id) ?? []
  };
}

export type ProfileErrors = Partial<Record<"firstName" | "birthdate" | "gender" | "bio", string>>;

export function validateBasics(form: ProfileFormState): ProfileErrors {
  const errors: ProfileErrors = {};
  const nameProblem = firstNameProblem(form.firstName);
  if (nameProblem) errors.firstName = nameProblem;
  const birth = parseBirthdate(form.day, form.month, form.year);
  if ("error" in birth) errors.birthdate = birth.error;
  if (!form.gender) errors.gender = "Choisissez une option.";
  return errors;
}

export function validateAbout(form: ProfileFormState): ProfileErrors {
  return [...form.bio.trim()].length > 500 ? { bio: "500 caractères maximum." } : {};
}

export function toProfileInput(form: ProfileFormState): ProfileInput {
  const birth = parseBirthdate(form.day, form.month, form.year);
  return {
    firstName: form.firstName.trim().replace(/\s+/g, " "),
    birthdate: "iso" in birth ? birth.iso : "",
    gender: form.gender ?? "woman",
    bio: form.bio.trim(),
    jobTitle: form.jobTitle.trim(),
    city: form.city.trim(),
    interestIds: form.interestIds
  };
}

type FieldsProps = {
  form: ProfileFormState;
  errors: ProfileErrors;
  onChange: (patch: Partial<ProfileFormState>) => void;
};

export function BasicsFields({ form, errors, onChange }: FieldsProps) {
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const digits = (value: string) => value.replace(/\D/g, "");

  return (
    <View style={styles.stack}>
      <TextField
        label="Prénom"
        value={form.firstName}
        onChangeText={(firstName) => onChange({ firstName })}
        autoCapitalize="words"
        autoComplete="given-name"
        maxLength={40}
        error={errors.firstName}
        testID="input-first-name"
      />
      <View style={styles.stackTight}>
        <Text variant="label" tone="muted">
          Date de naissance
        </Text>
        <View style={styles.dateRow}>
          <View style={styles.dateSmall}>
            <TextField
              label="Jour"
              placeholder="JJ"
              value={form.day}
              keyboardType="number-pad"
              maxLength={2}
              onChangeText={(v) => {
                onChange({ day: digits(v) });
                if (digits(v).length === 2) monthRef.current?.focus();
              }}
              testID="input-day"
            />
          </View>
          <View style={styles.dateSmall}>
            <TextField
              ref={monthRef}
              label="Mois"
              placeholder="MM"
              value={form.month}
              keyboardType="number-pad"
              maxLength={2}
              onChangeText={(v) => {
                onChange({ month: digits(v) });
                if (digits(v).length === 2) yearRef.current?.focus();
              }}
              testID="input-month"
            />
          </View>
          <View style={styles.dateLarge}>
            <TextField
              ref={yearRef}
              label="Année"
              placeholder="AAAA"
              value={form.year}
              keyboardType="number-pad"
              maxLength={4}
              onChangeText={(v) => onChange({ year: digits(v) })}
              testID="input-year"
            />
          </View>
        </View>
        {errors.birthdate ? (
          <Text variant="caption" tone="danger">
            {errors.birthdate}
          </Text>
        ) : (
          <Text variant="caption" tone="subtle">
            Seul votre âge sera visible. Lueur est réservé aux 18 ans et plus.
          </Text>
        )}
      </View>
      <View style={styles.stackTight}>
        <Text variant="label" tone="muted">
          Je suis
        </Text>
        <View style={styles.chips}>
          {genders.map((g) => (
            <Chip
              key={g}
              label={genderLabels[g]}
              selected={form.gender === g}
              onPress={() => onChange({ gender: g })}
              testID={`gender-${g}`}
            />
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

export function AboutFields({ form, errors, onChange }: FieldsProps) {
  const interests = useInterests();
  const selected = useMemo(() => new Set(form.interestIds), [form.interestIds]);
  const [limitHit, setLimitHit] = useState(false);

  const toggle = (id: number) => {
    if (selected.has(id)) {
      setLimitHit(false);
      onChange({ interestIds: form.interestIds.filter((x) => x !== id) });
    } else if (form.interestIds.length >= MAX_INTERESTS) {
      setLimitHit(true);
    } else {
      onChange({ interestIds: [...form.interestIds, id] });
    }
  };

  return (
    <View style={styles.stack}>
      <TextField
        label="Bio"
        placeholder="Ce qui vous fait sourire, ce que vous cherchez…"
        value={form.bio}
        onChangeText={(bio) => onChange({ bio })}
        multiline
        maxLength={500}
        error={errors.bio}
        hint={`${[...form.bio].length}/500`}
        testID="input-bio"
      />
      <TextField
        label="Métier (facultatif)"
        value={form.jobTitle}
        onChangeText={(jobTitle) => onChange({ jobTitle })}
        maxLength={60}
      />
      <TextField
        label="Ville (facultatif)"
        value={form.city}
        onChangeText={(city) => onChange({ city })}
        maxLength={80}
        autoComplete="off"
      />
      <View style={styles.stackTight}>
        <Text variant="label" tone="muted">
          Centres d’intérêt ({form.interestIds.length}/{MAX_INTERESTS})
        </Text>
        {limitHit ? (
          <Text variant="caption" tone="danger">
            10 centres d’intérêt maximum.
          </Text>
        ) : null}
        <View style={styles.chips}>
          {(interests.data ?? []).map((interest) => (
            <Chip
              key={interest.id}
              label={interest.label}
              selected={selected.has(interest.id)}
              onPress={() => toggle(interest.id)}
              testID={`interest-${interest.slug}`}
            />
          ))}
        </View>
        {interests.isError ? (
          <Text variant="caption" tone="danger">
            Impossible de charger les centres d’intérêt.
          </Text>
        ) : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  stack: { gap: 18 },
  stackTight: { gap: 8 },
  dateRow: { flexDirection: "row", gap: 10 },
  dateSmall: { flex: 1 },
  dateLarge: { flex: 1.6 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
