import React from "react";
import { StyleSheet, View } from "react-native";
import { GENDER_OPTIONS, type Gender } from "../../lib/format";
import { firstNameProblem, MAX_BIO, parseBirthdate } from "../../lib/validation";
import { AppText, Chip, TextField } from "../../ui";

export type BasicsValue = {
  firstName: string;
  day: string;
  month: string;
  year: string;
  gender: Gender | null;
  bio: string;
};

export function basicsFromIso(firstName: string, birthdate: string, gender: Gender, bio: string): BasicsValue {
  const [year, month, day] = birthdate.split("-");
  return { firstName, day, month, year, gender, bio };
}

export function validateBasics(v: BasicsValue): {
  firstName: string | null;
  birthdate: string | null;
  gender: string | null;
} {
  const birth = parseBirthdate(v.day, v.month, v.year);
  return {
    firstName: firstNameProblem(v.firstName),
    birthdate: birth.ok ? null : birth.error,
    gender: v.gender ? null : "Choisissez une option."
  };
}

type Props = {
  value: BasicsValue;
  onChange: (next: BasicsValue) => void;
  showErrors: boolean;
  birthdateLocked?: boolean;
  showBio?: boolean;
};

export function BasicsForm({ value, onChange, showErrors, birthdateLocked, showBio = true }: Props) {
  const errors = validateBasics(value);
  const set = (patch: Partial<BasicsValue>) => onChange({ ...value, ...patch });
  return (
    <View style={styles.wrap}>
      <TextField
        autoCapitalize="words"
        autoComplete="given-name"
        error={showErrors ? errors.firstName : null}
        label="Prénom"
        maxLength={40}
        onChangeText={(firstName) => set({ firstName })}
        testID="profile-first-name"
        value={value.firstName}
      />
      <View style={styles.group}>
        <AppText tone="muted" variant="label">
          Date de naissance
        </AppText>
        <View style={styles.dateRow}>
          <View style={styles.dateSmall}>
            <TextField
              editable={!birthdateLocked}
              inputMode="numeric"
              label="Jour"
              maxLength={2}
              onChangeText={(day) => set({ day: day.replace(/\D/g, "") })}
              placeholder="JJ"
              testID="profile-birth-day"
              value={value.day}
            />
          </View>
          <View style={styles.dateSmall}>
            <TextField
              editable={!birthdateLocked}
              inputMode="numeric"
              label="Mois"
              maxLength={2}
              onChangeText={(month) => set({ month: month.replace(/\D/g, "") })}
              placeholder="MM"
              testID="profile-birth-month"
              value={value.month}
            />
          </View>
          <View style={styles.dateLarge}>
            <TextField
              editable={!birthdateLocked}
              inputMode="numeric"
              label="Année"
              maxLength={4}
              onChangeText={(year) => set({ year: year.replace(/\D/g, "") })}
              placeholder="AAAA"
              testID="profile-birth-year"
              value={value.year}
            />
          </View>
        </View>
        {showErrors && errors.birthdate ? (
          <AppText testID="birthdate-error" tone="danger" variant="caption">
            {errors.birthdate}
          </AppText>
        ) : (
          <AppText tone="subtle" variant="caption">
            {birthdateLocked
              ? "La date de naissance ne peut pas être modifiée."
              : "Seul votre âge sera affiché. Elle ne pourra plus être modifiée ensuite."}
          </AppText>
        )}
      </View>
      <View style={styles.group}>
        <AppText tone="muted" variant="label">
          Je suis
        </AppText>
        <View style={styles.chips}>
          {GENDER_OPTIONS.map((g) => (
            <Chip
              key={g.value}
              label={g.label}
              onPress={() => set({ gender: g.value })}
              selected={value.gender === g.value}
              testID={`gender-${g.value}`}
            />
          ))}
        </View>
        {showErrors && errors.gender ? (
          <AppText tone="danger" variant="caption">
            {errors.gender}
          </AppText>
        ) : null}
      </View>
      {showBio ? (
        <TextField
          hint="Quelques mots sur vous, ce que vous aimez, ce que vous cherchez."
          label="Bio (facultatif)"
          maxCount={MAX_BIO}
          maxLength={MAX_BIO}
          multiline
          onChangeText={(bio) => set({ bio })}
          testID="profile-bio"
          value={value.bio}
        />
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 18 },
  group: { gap: 8 },
  dateRow: { flexDirection: "row", gap: 10 },
  dateSmall: { flex: 1 },
  dateLarge: { flex: 1.4 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
