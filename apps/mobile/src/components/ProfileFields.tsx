import React from "react";
import { StyleSheet, View } from "react-native";
import type { Interest, OwnProfile, ProfileInput } from "../api/types";
import { spacing } from "../theme/tokens";
import { TextField } from "../ui";
import { GENDERS, genderLabel, type Gender } from "../utils/format";
import { parseBirthdate, splitIsoDate, type BirthdateParts } from "../utils/validation";
import { BirthdateField } from "./BirthdateField";
import { ChoiceGroup } from "./ChoiceGroup";

export const MAX_INTERESTS = 10;

export type ProfileDraft = {
  firstName: string;
  birthdate: BirthdateParts;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  city: string;
  interests: string[];
};

export function draftFromProfile(profile: OwnProfile | null): ProfileDraft {
  return {
    firstName: profile?.firstName ?? "",
    birthdate: profile ? splitIsoDate(profile.birthdate) : { day: "", month: "", year: "" },
    gender: profile?.gender ?? null,
    bio: profile?.bio ?? "",
    jobTitle: profile?.jobTitle ?? "",
    city: profile?.city ?? "",
    interests: profile?.interests.map((i) => i.slug) ?? []
  };
}

export type DraftErrors = Partial<Record<"firstName" | "birthdate" | "gender", string>>;

export function validateBasics(draft: ProfileDraft): DraftErrors {
  const errors: DraftErrors = {};
  const name = draft.firstName.trim();
  if (!name || name.length > 40 || !/^[\p{L}][\p{L} '’-]*$/u.test(name)) {
    errors.firstName = "Indiquez votre prénom (lettres uniquement).";
  }
  const birth = parseBirthdate(draft.birthdate);
  if ("error" in birth) {
    errors.birthdate = birth.error;
  }
  if (!draft.gender) {
    errors.gender = "Choisissez une option.";
  }
  return errors;
}

export function draftToInput(draft: ProfileDraft): ProfileInput | null {
  const birth = parseBirthdate(draft.birthdate);
  if ("error" in birth || !draft.gender) {
    return null;
  }
  return {
    firstName: draft.firstName.trim(),
    birthdate: birth.iso,
    gender: draft.gender,
    bio: draft.bio.trim(),
    jobTitle: draft.jobTitle.trim(),
    city: draft.city.trim(),
    interests: draft.interests
  };
}

type FieldsProps = {
  draft: ProfileDraft;
  onChange: (draft: ProfileDraft) => void;
  errors?: DraftErrors;
};

export function BasicsFields({
  draft,
  onChange,
  errors,
  birthdateLocked
}: FieldsProps & { birthdateLocked?: boolean }) {
  return (
    <View style={styles.wrap}>
      <TextField
        label="Prénom"
        value={draft.firstName}
        onChangeText={(firstName) => onChange({ ...draft, firstName })}
        maxLength={40}
        autoComplete="given-name"
        error={errors?.firstName}
        testID="profile-first-name"
      />
      <BirthdateField
        value={draft.birthdate}
        onChange={(birthdate) => onChange({ ...draft, birthdate })}
        error={errors?.birthdate}
        disabled={birthdateLocked}
      />
      <ChoiceGroup
        label="Je suis"
        options={GENDERS.map((g) => ({ value: g, label: genderLabel(g) }))}
        selected={draft.gender ? [draft.gender] : []}
        onToggle={(gender) => onChange({ ...draft, gender })}
        hint={errors?.gender}
        testIDPrefix="gender"
      />
    </View>
  );
}

export function AboutFields({ draft, onChange, interests }: FieldsProps & { interests: Interest[] }) {
  const toggle = (slug: string) => {
    const has = draft.interests.includes(slug);
    if (!has && draft.interests.length >= MAX_INTERESTS) {
      return;
    }
    onChange({ ...draft, interests: has ? draft.interests.filter((s) => s !== slug) : [...draft.interests, slug] });
  };
  return (
    <View style={styles.wrap}>
      <TextField
        label="Bio"
        value={draft.bio}
        onChangeText={(bio) => onChange({ ...draft, bio })}
        multiline
        maxLength={500}
        counter
        placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
        testID="profile-bio"
      />
      <TextField
        label="Métier (facultatif)"
        value={draft.jobTitle}
        onChangeText={(jobTitle) => onChange({ ...draft, jobTitle })}
        maxLength={60}
        testID="profile-job"
      />
      <TextField
        label="Ville (facultatif)"
        value={draft.city}
        onChangeText={(city) => onChange({ ...draft, city })}
        maxLength={80}
        hint="Affichée telle quelle. Votre position exacte n'est jamais montrée."
        testID="profile-city"
      />
      <ChoiceGroup
        label={`Centres d'intérêt (${draft.interests.length}/${MAX_INTERESTS})`}
        options={interests.map((i) => ({ value: i.slug, label: i.label }))}
        selected={draft.interests}
        onToggle={toggle}
        testIDPrefix="interest"
      />
    </View>
  );
}

const styles = StyleSheet.create({ wrap: { gap: spacing.lg } });
