import React, { useRef } from "react";
import { StyleSheet, TextInput, View } from "react-native";
import type { Gender, Interest, OwnProfile, ProfileInput, RelationshipGoal } from "../api/types";
import { useInterests } from "../hooks/queries";
import { Chip, ChipGroup, LoadingState, Text, TextField } from "../ui";
import { GENDER_OPTIONS, GOAL_OPTIONS } from "../utils/format";
import {
  MAX_BIO,
  MAX_INTERESTS,
  birthdatePartsFromIso,
  parseBirthdate,
  validateFirstName,
  type BirthdateParts
} from "../utils/validation";

export type ProfileDraft = {
  firstName: string;
  birth: BirthdateParts;
  gender: Gender | null;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: string;
  relationshipGoal: RelationshipGoal | null;
  interestIds: number[];
};

export type DraftErrors = Partial<Record<"firstName" | "birthdate" | "gender" | "bio" | "city" | "jobTitle" | "heightCm" | "interestIds", string>>;

export function draftFromProfile(profile: OwnProfile | null | undefined): ProfileDraft {
  return {
    firstName: profile?.firstName ?? "",
    birth: birthdatePartsFromIso(profile?.birthdate),
    gender: profile?.gender ?? null,
    bio: profile?.bio ?? "",
    city: profile?.city ?? "",
    jobTitle: profile?.jobTitle ?? "",
    heightCm: profile?.heightCm ? String(profile.heightCm) : "",
    relationshipGoal: profile?.relationshipGoal ?? null,
    interestIds: profile?.interests.map((interest) => interest.id) ?? []
  };
}

export function validateBasics(draft: ProfileDraft): DraftErrors {
  const errors: DraftErrors = {};
  const nameError = validateFirstName(draft.firstName);
  if (nameError) errors.firstName = nameError;
  const birth = parseBirthdate(draft.birth);
  if ("error" in birth) errors.birthdate = birth.error;
  if (!draft.gender) errors.gender = "Choisissez une option.";
  return errors;
}

export function validateAbout(draft: ProfileDraft): DraftErrors {
  const errors: DraftErrors = {};
  if (draft.bio.length > MAX_BIO) errors.bio = `${MAX_BIO} caractères maximum.`;
  if (draft.city.trim().length > 80) errors.city = "80 caractères maximum.";
  if (draft.jobTitle.trim().length > 80) errors.jobTitle = "80 caractères maximum.";
  if (draft.heightCm) {
    const height = Number(draft.heightCm);
    if (!Number.isInteger(height) || height < 120 || height > 230) errors.heightCm = "Entre 120 et 230 cm.";
  }
  if (draft.interestIds.length > MAX_INTERESTS) errors.interestIds = `${MAX_INTERESTS} centres d'intérêt maximum.`;
  return errors;
}

/** Call only after validateBasics/validateAbout returned no errors. */
export function draftToInput(draft: ProfileDraft): ProfileInput {
  const birth = parseBirthdate(draft.birth);
  return {
    firstName: draft.firstName.trim(),
    birthdate: "iso" in birth ? birth.iso : "",
    gender: draft.gender ?? "woman",
    bio: draft.bio.trim(),
    city: draft.city.trim(),
    jobTitle: draft.jobTitle.trim(),
    heightCm: draft.heightCm ? Number(draft.heightCm) : null,
    relationshipGoal: draft.relationshipGoal,
    interestIds: draft.interestIds
  };
}

type FieldsProps = {
  draft: ProfileDraft;
  onChange: (draft: ProfileDraft) => void;
  errors: DraftErrors;
};

const digitsOnly = (value: string) => value.replace(/\D/g, "");

export function BasicsFields({ draft, onChange, errors }: FieldsProps) {
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const setBirth = (part: keyof BirthdateParts, value: string) =>
    onChange({ ...draft, birth: { ...draft.birth, [part]: digitsOnly(value) } });

  return (
    <View style={styles.group}>
      <TextField
        autoCapitalize="words"
        autoComplete="given-name"
        error={errors.firstName}
        label="Prénom"
        maxLength={40}
        onChangeText={(firstName) => onChange({ ...draft, firstName })}
        placeholder="Votre prénom"
        testID="onboarding-first-name"
        value={draft.firstName}
      />
      <View style={styles.subgroup}>
        <Text color="textMuted" variant="label">
          Date de naissance
        </Text>
        <View style={styles.dateRow}>
          <View style={styles.dateSmall}>
            <TextField
              keyboardType="number-pad"
              label="Jour"
              maxLength={2}
              onChangeText={(value) => {
                setBirth("day", value);
                if (digitsOnly(value).length === 2) monthRef.current?.focus();
              }}
              placeholder="JJ"
              testID="onboarding-birth-day"
              value={draft.birth.day}
            />
          </View>
          <View style={styles.dateSmall}>
            <TextField
              keyboardType="number-pad"
              label="Mois"
              maxLength={2}
              onChangeText={(value) => {
                setBirth("month", value);
                if (digitsOnly(value).length === 2) yearRef.current?.focus();
              }}
              placeholder="MM"
              ref={monthRef}
              testID="onboarding-birth-month"
              value={draft.birth.month}
            />
          </View>
          <View style={styles.dateLarge}>
            <TextField
              keyboardType="number-pad"
              label="Année"
              maxLength={4}
              onChangeText={(value) => setBirth("year", value)}
              placeholder="AAAA"
              ref={yearRef}
              testID="onboarding-birth-year"
              value={draft.birth.year}
            />
          </View>
        </View>
        {errors.birthdate ? (
          <Text color="danger" variant="caption">
            {errors.birthdate}
          </Text>
        ) : (
          <Text color="textSubtle" variant="caption">
            Seul votre âge est affiché sur votre profil.
          </Text>
        )}
      </View>
      <View style={styles.subgroup}>
        <Text color="textMuted" variant="label">
          Je suis
        </Text>
        <ChipGroup>
          {GENDER_OPTIONS.map((option) => (
            <Chip
              key={option.value}
              label={option.label}
              onPress={() => onChange({ ...draft, gender: option.value })}
              selected={draft.gender === option.value}
              testID={`onboarding-gender-${option.value}`}
            />
          ))}
        </ChipGroup>
        {errors.gender ? (
          <Text color="danger" variant="caption">
            {errors.gender}
          </Text>
        ) : null}
      </View>
    </View>
  );
}

export function AboutFields({ draft, onChange, errors }: FieldsProps) {
  const interests = useInterests();
  const toggleInterest = (interest: Interest) => {
    const has = draft.interestIds.includes(interest.id);
    if (!has && draft.interestIds.length >= MAX_INTERESTS) return;
    onChange({
      ...draft,
      interestIds: has ? draft.interestIds.filter((id) => id !== interest.id) : [...draft.interestIds, interest.id]
    });
  };

  return (
    <View style={styles.group}>
      <TextField
        error={errors.bio}
        hint={`${draft.bio.length}/${MAX_BIO}`}
        label="Quelques mots sur vous"
        maxLength={MAX_BIO}
        multiline
        onChangeText={(bio) => onChange({ ...draft, bio })}
        placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
        testID="profile-bio"
        value={draft.bio}
      />
      <View style={styles.subgroup}>
        <Text color="textMuted" variant="label">
          Centres d&apos;intérêt ({draft.interestIds.length}/{MAX_INTERESTS})
        </Text>
        {interests.isLoading ? (
          <LoadingState />
        ) : interests.isError ? (
          <Text color="danger" variant="caption">
            Impossible de charger les centres d&apos;intérêt.
          </Text>
        ) : (
          <ChipGroup>
            {(interests.data ?? []).map((interest) => {
              const selected = draft.interestIds.includes(interest.id);
              return (
                <Chip
                  disabled={!selected && draft.interestIds.length >= MAX_INTERESTS}
                  key={interest.id}
                  label={interest.label}
                  onPress={() => toggleInterest(interest)}
                  selected={selected}
                  testID={`interest-${interest.slug}`}
                />
              );
            })}
          </ChipGroup>
        )}
        {errors.interestIds ? (
          <Text color="danger" variant="caption">
            {errors.interestIds}
          </Text>
        ) : null}
      </View>
      <View style={styles.subgroup}>
        <Text color="textMuted" variant="label">
          Je cherche
        </Text>
        <ChipGroup>
          {GOAL_OPTIONS.map((option) => (
            <Chip
              key={option.value}
              label={option.label}
              onPress={() =>
                onChange({
                  ...draft,
                  relationshipGoal: draft.relationshipGoal === option.value ? null : option.value
                })
              }
              selected={draft.relationshipGoal === option.value}
              testID={`goal-${option.value}`}
            />
          ))}
        </ChipGroup>
      </View>
      <TextField
        error={errors.jobTitle}
        label="Métier (facultatif)"
        maxLength={80}
        onChangeText={(jobTitle) => onChange({ ...draft, jobTitle })}
        placeholder="Ex. architecte"
        value={draft.jobTitle}
      />
      <TextField
        error={errors.city}
        label="Ville (facultatif)"
        maxLength={80}
        onChangeText={(city) => onChange({ ...draft, city })}
        placeholder="Ex. Lyon"
        value={draft.city}
      />
      <TextField
        error={errors.heightCm}
        keyboardType="number-pad"
        label="Taille en cm (facultatif)"
        maxLength={3}
        onChangeText={(value) => onChange({ ...draft, heightCm: digitsOnly(value) })}
        placeholder="Ex. 172"
        value={draft.heightCm}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  group: { gap: 18 },
  subgroup: { gap: 8 },
  dateRow: { flexDirection: "row", gap: 10 },
  dateSmall: { flex: 1 },
  dateLarge: { flex: 1.6 }
});
