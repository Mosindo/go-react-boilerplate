import React, { useMemo } from "react";
import { StyleSheet, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { profileApi } from "../../api/endpoints";
import type { Gender, Interest } from "../../api/types";
import { genderLabels, interestedInLabels } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import { MAX_BIO, MAX_INTERESTS } from "../../lib/validation";
import { Chip, ErrorState, Loading, Stepper, Text, TextField } from "../../ui";
import type { ProfileDraft } from "./draft";

type FieldsProps = {
  draft: ProfileDraft;
  update: (patch: Partial<ProfileDraft>) => void;
  errors?: Partial<Record<"firstName" | "birthdate" | "gender", string | null>>;
};

const genders: Gender[] = ["woman", "man", "nonbinary"];

export function Section({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  return (
    <View style={styles.section}>
      <View style={styles.sectionHead}>
        <Text variant="heading">{title}</Text>
        {subtitle ? <Text tone="muted">{subtitle}</Text> : null}
      </View>
      {children}
    </View>
  );
}

export function BasicsFields({ draft, update, errors }: FieldsProps) {
  return (
    <>
      <TextField
        autoCapitalize="words"
        autoComplete="given-name"
        error={errors?.firstName}
        label="Prénom"
        maxLength={40}
        onChangeText={(firstName) => update({ firstName })}
        placeholder="Votre prénom"
        testID="profile-first-name"
        value={draft.firstName}
      />
      <View style={styles.gap6}>
        <Text tone="muted" variant="label">
          Date de naissance
        </Text>
        <View style={styles.dateRow}>
          <TextField
            keyboardType="number-pad"
            label="Jour"
            maxLength={2}
            onChangeText={(day) => update({ day: day.replace(/\D/g, "") })}
            placeholder="JJ"
            style={styles.dateInput}
            testID="profile-birth-day"
            value={draft.day}
          />
          <TextField
            keyboardType="number-pad"
            label="Mois"
            maxLength={2}
            onChangeText={(month) => update({ month: month.replace(/\D/g, "") })}
            placeholder="MM"
            style={styles.dateInput}
            testID="profile-birth-month"
            value={draft.month}
          />
          <TextField
            keyboardType="number-pad"
            label="Année"
            maxLength={4}
            onChangeText={(year) => update({ year: year.replace(/\D/g, "") })}
            placeholder="AAAA"
            style={styles.yearInput}
            testID="profile-birth-year"
            value={draft.year}
          />
        </View>
        {errors?.birthdate ? (
          <Text tone="danger" variant="caption">
            {errors.birthdate}
          </Text>
        ) : (
          <Text tone="subtle" variant="caption">
            Seul votre âge est visible. L’application est réservée aux 18 ans et plus.
          </Text>
        )}
      </View>
      <View style={styles.gap6}>
        <Text tone="muted" variant="label">
          Je suis
        </Text>
        <View style={styles.wrap}>
          {genders.map((g) => (
            <Chip
              key={g}
              label={genderLabels[g]}
              onPress={() => update({ gender: g })}
              selected={draft.gender === g}
              testID={`profile-gender-${g}`}
            />
          ))}
        </View>
        {errors?.gender ? (
          <Text tone="danger" variant="caption">
            {errors.gender}
          </Text>
        ) : null}
      </View>
    </>
  );
}

export function PreferencesFields({ draft, update }: FieldsProps) {
  const toggle = (g: Gender) =>
    update({
      interestedIn: draft.interestedIn.includes(g) ? draft.interestedIn.filter((x) => x !== g) : [...draft.interestedIn, g]
    });
  return (
    <>
      <View style={styles.gap6}>
        <Text tone="muted" variant="label">
          Je souhaite rencontrer
        </Text>
        <View style={styles.wrap}>
          {genders.map((g) => (
            <Chip
              key={g}
              label={interestedInLabels[g]}
              onPress={() => toggle(g)}
              selected={draft.interestedIn.includes(g)}
              testID={`pref-interested-${g}`}
            />
          ))}
        </View>
      </View>
      <Stepper
        format={(v) => `${v} ans`}
        label="Âge minimum"
        max={draft.ageMax}
        min={18}
        onChange={(ageMin) => update({ ageMin })}
        value={draft.ageMin}
      />
      <Stepper
        format={(v) => (v >= 99 ? "99+ ans" : `${v} ans`)}
        label="Âge maximum"
        max={99}
        min={draft.ageMin}
        onChange={(ageMax) => update({ ageMax })}
        value={draft.ageMax}
      />
      <Stepper
        format={(v) => `${v} km`}
        label="Distance maximale"
        max={500}
        min={5}
        onChange={(maxDistanceKm) => update({ maxDistanceKm })}
        step={5}
        value={draft.maxDistanceKm}
      />
    </>
  );
}

export function AboutFields({ draft, update }: FieldsProps) {
  return (
    <>
      <TextField
        hint={`${draft.bio.length}/${MAX_BIO}`}
        label="Quelques mots sur vous"
        maxLength={MAX_BIO}
        multiline
        onChangeText={(bio) => update({ bio })}
        placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
        testID="profile-bio"
        value={draft.bio}
      />
      <TextField
        label="Métier (facultatif)"
        maxLength={60}
        onChangeText={(jobTitle) => update({ jobTitle })}
        placeholder="Ex. Architecte"
        value={draft.jobTitle}
      />
      <TextField
        hint="Affichée sur votre profil à la place d'une position précise."
        label="Ville (facultatif)"
        maxLength={80}
        onChangeText={(city) => update({ city })}
        placeholder="Ex. Lyon"
        testID="profile-city"
        value={draft.city}
      />
    </>
  );
}

export function InterestsPicker({ draft, update }: FieldsProps) {
  const query = useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: Infinity });
  const grouped = useMemo(() => {
    const map = new Map<string, Interest[]>();
    for (const i of query.data ?? []) {
      map.set(i.category, [...(map.get(i.category) ?? []), i]);
    }
    return [...map.entries()];
  }, [query.data]);

  if (query.isPending) return <Loading />;
  if (query.isError) return <ErrorState message="Impossible de charger les centres d'intérêt." onRetry={() => query.refetch()} />;

  const toggle = (id: number) => {
    if (draft.interestIds.includes(id)) {
      update({ interestIds: draft.interestIds.filter((x) => x !== id) });
    } else if (draft.interestIds.length < MAX_INTERESTS) {
      update({ interestIds: [...draft.interestIds, id] });
    }
  };

  return (
    <View style={styles.gap16}>
      <Text tone="muted" variant="caption">
        {draft.interestIds.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      {grouped.map(([category, items]) => (
        <View key={category} style={styles.gap6}>
          <Text tone="subtle" variant="label">
            {category}
          </Text>
          <View style={styles.wrap}>
            {items.map((i) => (
              <Chip
                key={i.id}
                label={i.label}
                onPress={() => toggle(i.id)}
                selected={draft.interestIds.includes(i.id)}
                testID={`interest-${i.slug}`}
              />
            ))}
          </View>
        </View>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  section: {
    gap: 16
  },
  sectionHead: {
    gap: 4
  },
  gap6: {
    gap: 6
  },
  gap16: {
    gap: 16
  },
  wrap: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: 8
  },
  dateRow: {
    flexDirection: "row",
    gap: 10
  },
  dateInput: {
    width: 74,
    textAlign: "center"
  },
  yearInput: {
    width: 96,
    textAlign: "center"
  }
});
