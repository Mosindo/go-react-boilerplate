import React, { useMemo, useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, OwnProfileResponse, Preferences } from "../../api/types";
import { InterestPicker } from "../../components/InterestPicker";
import { PhotoManager } from "../../components/PhotoManager";
import { PreferencesFields } from "../../components/PreferencesFields";
import { GENDER_LABELS } from "../../lib/format";
import { MAX_BIO, toIsoDate, validateBirthdate, validateFirstName } from "../../lib/validation";
import { getApproximatePosition } from "../../media/device";
import { setOwnProfile } from "../../state/hooks";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Chip, Screen, Text, TextField, showToast } from "../../ui";

const STEPS = ["Vous", "Vos envies", "Photos", "À propos", "Autour de vous"] as const;
const GENDERS: Gender[] = ["woman", "man", "nonbinary"];

function firstIncompleteStep(data: OwnProfileResponse): number {
  if (!data.completion.hasProfile) {
    return 0;
  }
  if (!data.completion.hasPreferences) {
    return 1;
  }
  if (data.completion.photoCount === 0) {
    return 2;
  }
  return 3;
}

export default function OnboardingScreen({ data, onFinish }: { data: OwnProfileResponse; onFinish: () => void }) {
  const { colors } = useTheme();
  const [step, setStep] = useState(() => firstIncompleteStep(data));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [y, m, d] = (data.profile?.birthdate ?? "--").split("-");
  const [firstName, setFirstName] = useState(data.profile?.firstName ?? "");
  const [day, setDay] = useState(d ?? "");
  const [month, setMonth] = useState(m ?? "");
  const [year, setYear] = useState(y ?? "");
  const [gender, setGender] = useState<Gender | null>(data.profile?.gender ?? null);
  const [prefs, setPrefs] = useState<Preferences>(data.preferences);
  const [bio, setBio] = useState(data.profile?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(data.profile?.jobTitle ?? "");
  const [city, setCity] = useState(data.profile?.city ?? "");
  const [interests, setInterests] = useState<string[]>(data.interests.map((i) => i.slug));

  const birthdate = useMemo(() => toIsoDate(day, month, year), [day, month, year]);

  const profileInput = () => ({
    firstName: firstName.trim(),
    birthdate: birthdate ?? "",
    gender: gender as Gender,
    bio,
    jobTitle,
    city,
    interests
  });

  async function save(action: () => Promise<OwnProfileResponse | void>) {
    setSaving(true);
    setError(null);
    try {
      const result = await action();
      if (result) {
        setOwnProfile(result);
      }
      return true;
    } catch (e) {
      setError(errorMessage(e));
      return false;
    } finally {
      setSaving(false);
    }
  }

  async function next() {
    if (step === 0) {
      const err = validateFirstName(firstName) ?? validateBirthdate(birthdate);
      if (err) {
        setError(err);
        return;
      }
      setError(null);
      setStep(1);
      return;
    }
    if (step === 1) {
      if (!gender) {
        setError("Indiquez votre genre.");
        return;
      }
      if (prefs.interestedIn.length === 0) {
        setError("Choisissez au moins une option.");
        return;
      }
      const ok = await save(async () => {
        await profileApi.update(profileInput());
        return profileApi.updatePreferences(prefs);
      });
      if (ok) {
        setStep(2);
      }
      return;
    }
    if (step === 2) {
      if (data.photos.length === 0) {
        setError("Ajoutez au moins une photo.");
        return;
      }
      setError(null);
      setStep(3);
      return;
    }
    if (step === 3) {
      if (await save(() => profileApi.update(profileInput()))) {
        setStep(4);
      }
      return;
    }
    onFinish();
  }

  async function enableLocation() {
    const ok = await save(async () => {
      const pos = await getApproximatePosition();
      return profileApi.updateLocation(pos.latitude, pos.longitude);
    });
    if (ok) {
      showToast("Position approximative enregistrée.", "success");
      onFinish();
    }
  }

  const footer =
    step === 4 ? (
      <>
        <Button
          icon="location-outline"
          label="Utiliser ma position"
          loading={saving}
          onPress={enableLocation}
          testID="onboarding-location"
        />
        <Button label="Plus tard" onPress={onFinish} testID="onboarding-skip-location" variant="ghost" />
      </>
    ) : (
      <View style={styles.footerRow}>
        {step > 0 ? <Button label="Retour" onPress={() => setStep(step - 1)} style={styles.back} variant="secondary" /> : null}
        <Button
          disabled={step === 2 && data.photos.length === 0}
          label="Continuer"
          loading={saving}
          onPress={next}
          style={styles.flex}
          testID="onboarding-next"
        />
      </View>
    );

  return (
    <Screen footer={footer} scroll testID={`onboarding-step-${step}`}>
      <View accessibilityLabel={`Étape ${step + 1} sur ${STEPS.length}`} style={styles.progress}>
        {STEPS.map((label, i) => (
          <View key={label} style={[styles.bar, { backgroundColor: i <= step ? colors.primary : colors.border }]} />
        ))}
      </View>
      <Text tone="primary" variant="label">
        Étape {step + 1}/{STEPS.length} · {STEPS[step]}
      </Text>

      {step === 0 ? (
        <>
          <Text variant="title">Faisons connaissance</Text>
          <TextField
            autoComplete="given-name"
            label="Prénom"
            onChangeText={setFirstName}
            testID="onboarding-firstname"
            value={firstName}
          />
          <Text tone="muted" variant="label">
            Date de naissance
          </Text>
          <View style={styles.dateRow}>
            <TextField
              inputMode="numeric"
              label="Jour"
              maxLength={2}
              onChangeText={setDay}
              placeholder="JJ"
              style={styles.dateInput}
              testID="onboarding-day"
              value={day}
            />
            <TextField
              inputMode="numeric"
              label="Mois"
              maxLength={2}
              onChangeText={setMonth}
              placeholder="MM"
              style={styles.dateInput}
              testID="onboarding-month"
              value={month}
            />
            <TextField
              inputMode="numeric"
              label="Année"
              maxLength={4}
              onChangeText={setYear}
              placeholder="AAAA"
              style={styles.yearInput}
              testID="onboarding-year"
              value={year}
            />
          </View>
          <Text tone="subtle" variant="caption">
            Seul votre âge est affiché, jamais votre date de naissance.
          </Text>
        </>
      ) : null}

      {step === 1 ? (
        <>
          <Text variant="title">Ce que vous cherchez</Text>
          <Text variant="label">Je suis</Text>
          <View style={styles.chips}>
            {GENDERS.map((g) => (
              <Chip
                key={g}
                label={GENDER_LABELS[g]}
                onPress={() => setGender(g)}
                selected={gender === g}
                testID={`gender-${g}`}
              />
            ))}
          </View>
          <PreferencesFields onChange={setPrefs} value={prefs} />
        </>
      ) : null}

      {step === 2 ? (
        <>
          <Text variant="title">Vos plus belles photos</Text>
          <Text tone="muted">
            Ajoutez au moins une photo où lâon voit bien votre visage. La première est votre photo principale.
          </Text>
          <PhotoManager photos={data.photos} />
        </>
      ) : null}

      {step === 3 ? (
        <>
          <Text variant="title">Un peu plus sur vous</Text>
          <TextField
            hint={`${bio.length}/${MAX_BIO}`}
            label="Bio"
            maxLength={MAX_BIO}
            multiline
            onChangeText={setBio}
            placeholder="Ce qui vous fait sourire, ce que vous aimez partager…"
            testID="onboarding-bio"
            value={bio}
          />
          <TextField label="Métier (facultatif)" maxLength={80} onChangeText={setJobTitle} value={jobTitle} />
          <TextField label="Ville (facultatif)" maxLength={80} onChangeText={setCity} value={city} />
          <Text variant="label">Centres dâintérêt</Text>
          <InterestPicker onChange={setInterests} value={interests} />
        </>
      ) : null}

      {step === 4 ? (
        <>
          <Text variant="title">Rencontrer près de chez vous</Text>
          <Text tone="muted">
            Lueur utilise votre position uniquement quand vous le demandez, lâarrondit à environ 1 km avant de lâenregistrer et
            nâaffiche aux autres quâune distance approximative. Votre adresse et vos coordonnées ne sont jamais montrées.
          </Text>
        </>
      ) : null}

      {error ? (
        <View style={[styles.error, { backgroundColor: colors.dangerSoft }]}>
          <Text accessibilityRole="alert" tone="danger">
            {error}
          </Text>
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: spacing.xxs },
  bar: { flex: 1, height: 4, borderRadius: 2 },
  dateRow: { flexDirection: "row", gap: spacing.xs },
  dateInput: { width: 72, textAlign: "center" },
  yearInput: { width: 100, textAlign: "center" },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  footerRow: { flexDirection: "row", gap: spacing.sm },
  back: { minWidth: 110 },
  flex: { flex: 1 },
  error: { padding: spacing.sm, borderRadius: radii.sm }
});
