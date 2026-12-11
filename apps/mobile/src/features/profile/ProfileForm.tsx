import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { GENDERS, GENDER_LABELS, type Gender, type MyProfile, type ProfileInput } from "../../api/types";
import { useInterests } from "../../hooks/queries";
import { Button, Chip, FormField, Input, Loader, Notice, Text, spacing } from "../../shared/ui";
import { MAX_INTERESTS, toIsoDate, validateProfile } from "./validation";

type ProfileFormProps = {
  initial: MyProfile | undefined;
  submitLabel: string;
  onSubmit: (input: ProfileInput) => Promise<void>;
  /** Which part of the form to show; onboarding splits it in two steps. */
  section?: "all" | "basics" | "about";
};

export function ProfileForm({ initial, onSubmit, section = "all", submitLabel }: ProfileFormProps) {
  const profile = initial?.profile;
  const [year, month, day] = (profile?.birthdate ?? "--").split("-");
  const [firstName, setFirstName] = useState(profile?.firstName ?? "");
  const [birthDay, setBirthDay] = useState(day ?? "");
  const [birthMonth, setBirthMonth] = useState(month ?? "");
  const [birthYear, setBirthYear] = useState(year ?? "");
  const [gender, setGender] = useState<Gender | null>(profile?.gender ?? null);
  const [bio, setBio] = useState(profile?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(profile?.jobTitle ?? "");
  const [height, setHeight] = useState(profile?.heightCm ? String(profile.heightCm) : "");
  const [city, setCity] = useState(profile?.city ?? "");
  const [interestIds, setInterestIds] = useState<number[]>(initial?.interests.map((i) => i.id) ?? []);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const interests = useInterests();

  const showBasics = section !== "about";
  const showAbout = section !== "basics";

  const toggleInterest = (id: number) => {
    setInterestIds((current) =>
      current.includes(id) ? current.filter((x) => x !== id) : current.length >= MAX_INTERESTS ? current : [...current, id]
    );
  };

  const submit = async () => {
    if (!gender) {
      setError("Choisissez votre genre.");
      return;
    }
    const parsedHeight = height.trim() ? Number(height.trim()) : null;
    const input: ProfileInput = {
      firstName: firstName.trim(),
      birthdate: toIsoDate(birthDay.trim(), birthMonth.trim(), birthYear.trim()),
      gender,
      bio: bio.trim(),
      jobTitle: jobTitle.trim(),
      heightCm: parsedHeight !== null && Number.isFinite(parsedHeight) ? Math.round(parsedHeight) : null,
      city: city.trim(),
      interestIds
    };
    const validation = validateProfile(input);
    if (validation) {
      setError(validation);
      return;
    }
    setError(null);
    setSubmitting(true);
    try {
      await onSubmit(input);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <View style={styles.form}>
      {showBasics ? (
        <>
          <Input
            autoCapitalize="words"
            autoComplete="given-name"
            label="Prénom"
            maxLength={40}
            onChangeText={setFirstName}
            placeholder="Votre prénom"
            testID="profile-first-name"
            value={firstName}
          />
          <FormField helperText="Votre âge sera visible, jamais votre date de naissance." label="Date de naissance">
            <View style={styles.dateRow}>
              <Input containerStyle={styles.dateSmall} inputMode="numeric" maxLength={2} onChangeText={setBirthDay} placeholder="JJ" testID="profile-birth-day" value={birthDay} />
              <Input containerStyle={styles.dateSmall} inputMode="numeric" maxLength={2} onChangeText={setBirthMonth} placeholder="MM" testID="profile-birth-month" value={birthMonth} />
              <Input containerStyle={styles.dateLarge} inputMode="numeric" maxLength={4} onChangeText={setBirthYear} placeholder="AAAA" testID="profile-birth-year" value={birthYear} />
            </View>
          </FormField>
          <FormField label="Je suis">
            <View style={styles.chips}>
              {GENDERS.map((g) => (
                <Chip key={g} label={GENDER_LABELS[g]} onPress={() => setGender(g)} selected={gender === g} testID={`profile-gender-${g}`} />
              ))}
            </View>
          </FormField>
        </>
      ) : null}

      {showAbout ? (
        <>
          <Input
            helperText={`${bio.length}/500`}
            label="Bio"
            maxLength={500}
            multiline
            onChangeText={setBio}
            placeholder="Quelques mots pour briser la glace…"
            testID="profile-bio"
            value={bio}
          />
          <Input label="Métier (facultatif)" maxLength={60} onChangeText={setJobTitle} placeholder="Ex. architecte" value={jobTitle} />
          <View style={styles.row}>
            <Input containerStyle={styles.flex} inputMode="numeric" label="Taille en cm (facultatif)" maxLength={3} onChangeText={setHeight} placeholder="170" value={height} />
            <Input containerStyle={styles.flex} label="Ville (facultatif)" maxLength={80} onChangeText={setCity} placeholder="Ex. Lyon" value={city} />
          </View>
          <FormField helperText={`${interestIds.length}/${MAX_INTERESTS} sélectionnés`} label="Centres d'intérêt">
            {interests.isLoading ? (
              <Loader size="small" />
            ) : (
              <View style={styles.chips}>
                {(interests.data ?? []).map((interest) => (
                  <Chip
                    disabled={!interestIds.includes(interest.id) && interestIds.length >= MAX_INTERESTS}
                    key={interest.id}
                    label={interest.label}
                    onPress={() => toggleInterest(interest.id)}
                    selected={interestIds.includes(interest.id)}
                    testID={`interest-${interest.slug}`}
                  />
                ))}
              </View>
            )}
          </FormField>
        </>
      ) : null}

      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label={submitLabel} loading={submitting} onPress={submit} size="lg" testID="profile-submit" />
      {section === "basics" ? (
        <Text style={styles.center} tone="muted" variant="caption">
          Lueur est réservée aux personnes majeures.
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: spacing.lg
  },
  dateRow: {
    flexDirection: "row",
    gap: spacing.sm
  },
  dateSmall: {
    flex: 1
  },
  dateLarge: {
    flex: 1.6
  },
  chips: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm
  },
  row: {
    flexDirection: "row",
    gap: spacing.md
  },
  flex: {
    flex: 1
  },
  center: {
    textAlign: "center"
  }
});
