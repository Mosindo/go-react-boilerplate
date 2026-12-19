import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/profile";
import { errorMessage } from "../../api/errors";
import type { Gender, OwnProfile } from "../../api/types";
import { GenderPicker, InterestPicker, InterestedInPicker } from "../../components/Pickers";
import { LocationCard } from "../../components/LocationCard";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useInterests, useProfileMutation } from "../../hooks/queries";
import { BIO_MAX, MAX_INTERESTS, firstNameProblem, parseBirthdate } from "../../lib/validation";
import { useSession } from "../../session/SessionProvider";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Header, Input, Screen, Text, showToast } from "../../ui";

type Props = { profile: OwnProfile; onDone: () => void };

const STEPS = ["Vous", "Rencontres", "Photos", "À propos", "Position"] as const;

function initialStep(p: OwnProfile): number {
  if (!p.firstName || !p.birthdate) return 0;
  if (!p.gender) return 1;
  if (p.photos.length === 0) return 2;
  return 3;
}

export default function OnboardingScreen({ profile, onDone }: Props) {
  const { colors } = useTheme();
  const { signOut } = useSession();
  const [step, setStep] = useState(() => initialStep(profile));
  const [error, setError] = useState<string | null>(null);
  const update = useProfileMutation(profileApi.update);
  const updatePrefs = useProfileMutation(profileApi.updatePreferences);
  const interests = useInterests();

  const [firstName, setFirstName] = useState(profile.firstName);
  const [bd] = useState(() => profile.birthdate?.split("-") ?? ["", "", ""]);
  const [day, setDay] = useState(bd[2] ?? "");
  const [month, setMonth] = useState(bd[1] ?? "");
  const [year, setYear] = useState(bd[0] ?? "");
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [interestedIn, setInterestedIn] = useState<Gender[]>(profile.preferences.interestedIn);
  const [bio, setBio] = useState(profile.bio);
  const [interestIds, setInterestIds] = useState<number[]>(profile.interests.map((i) => i.id));

  const busy = update.isPending || updatePrefs.isPending;

  const next = async () => {
    setError(null);
    try {
      if (step === 0) {
        const nameProblem = firstNameProblem(firstName);
        if (nameProblem) return setError(nameProblem);
        const birth = parseBirthdate(day, month, year);
        if (!birth.ok) return setError(birth.error);
        await update.mutateAsync({ firstName, birthdate: birth.iso });
      } else if (step === 1) {
        if (!gender) return setError("Choisissez votre genre.");
        if (interestedIn.length === 0) return setError("Choisissez au moins une option.");
        await update.mutateAsync({ gender });
        await updatePrefs.mutateAsync({ ...profile.preferences, interestedIn });
      } else if (step === 2) {
        if (profile.photos.length === 0) return setError("Ajoutez au moins une photo.");
      } else if (step === 3) {
        await update.mutateAsync({ bio, interestIds });
      } else {
        showToast("Bienvenue sur Lueur !", "success");
        onDone();
        return;
      }
      setStep((s) => s + 1);
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <Screen
      scroll
      testID="onboarding-screen"
      header={
        <Header
          onBack={step > 0 ? () => setStep((s) => s - 1) : undefined}
          title={`${step + 1} / ${STEPS.length}`}
          right={<Button label="Quitter" variant="ghost" size="md" style={styles.quit} onPress={signOut} />}
        />
      }
      footer={
        <Button
          label={step === STEPS.length - 1 ? "Commencer" : "Continuer"}
          testID="onboarding-next"
          loading={busy}
          onPress={next}
        />
      }
    >
      <View style={styles.progress}>
        {STEPS.map((s, i) => (
          <View key={s} style={[styles.segment, { backgroundColor: i <= step ? colors.primary : colors.border }]} />
        ))}
      </View>

      {step === 0 ? (
        <View style={styles.body}>
          <Text variant="title">Faisons connaissance</Text>
          <Input
            label="Prénom"
            testID="onboarding-firstname"
            value={firstName}
            onChangeText={setFirstName}
            maxLength={40}
            autoComplete="given-name"
          />
          <Text variant="label" tone="muted">
            Date de naissance
          </Text>
          <View style={styles.dateRow}>
            <Input
              placeholder="JJ"
              testID="onboarding-day"
              value={day}
              onChangeText={setDay}
              keyboardType="number-pad"
              maxLength={2}
              style={styles.dateField}
            />
            <Input
              placeholder="MM"
              testID="onboarding-month"
              value={month}
              onChangeText={setMonth}
              keyboardType="number-pad"
              maxLength={2}
              style={styles.dateField}
            />
            <Input
              placeholder="AAAA"
              testID="onboarding-year"
              value={year}
              onChangeText={setYear}
              keyboardType="number-pad"
              maxLength={4}
              style={styles.yearField}
            />
          </View>
          <Text variant="caption" tone="subtle">
            Seul votre âge sera visible.
          </Text>
        </View>
      ) : null}

      {step === 1 ? (
        <View style={styles.body}>
          <Text variant="title">Je suis</Text>
          <GenderPicker value={gender} onChange={setGender} />
          <Text variant="title" style={styles.spaced}>
            Je souhaite rencontrer
          </Text>
          <InterestedInPicker value={interestedIn} onChange={setInterestedIn} />
        </View>
      ) : null}

      {step === 2 ? (
        <View style={styles.body}>
          <Text variant="title">Vos photos</Text>
          <Text tone="muted">Au moins une, jusqu&apos;à six. La première sera votre photo principale.</Text>
          <PhotoGrid photos={profile.photos} />
        </View>
      ) : null}

      {step === 3 ? (
        <View style={styles.body}>
          <Text variant="title">Un mot sur vous</Text>
          <Input
            label="Bio (facultatif)"
            value={bio}
            onChangeText={setBio}
            multiline
            maxLength={BIO_MAX}
            showCount
            placeholder="Ce qui vous fait sourire, vos dimanches idéaux…"
          />
          <Text variant="label" tone="muted">
            Centres d&apos;intérêt ({interestIds.length}/{MAX_INTERESTS})
          </Text>
          {interests.data ? (
            <InterestPicker catalog={interests.data} value={interestIds} onChange={setInterestIds} />
          ) : null}
        </View>
      ) : null}

      {step === 4 ? (
        <View style={styles.body}>
          <Text variant="title">Qui est près de vous ?</Text>
          <Text tone="muted">
            Facultatif : sans position, nous ne pouvons pas filtrer par distance. Vous pourrez la modifier à tout
            moment.
          </Text>
          <LocationCard hasLocation={profile.hasLocation} city={profile.city} />
        </View>
      ) : null}

      {error ? (
        <Text tone="danger" accessibilityLiveRegion="polite" style={styles.spaced}>
          {error}
        </Text>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: 6, marginBottom: spacing.lg },
  segment: { flex: 1, height: 4, borderRadius: radii.pill },
  body: { gap: spacing.md },
  spaced: { marginTop: spacing.md },
  dateRow: { flexDirection: "row", gap: spacing.sm },
  dateField: { width: 72, textAlign: "center" },
  yearField: { width: 104, textAlign: "center" },
  quit: { paddingHorizontal: spacing.xs }
});
