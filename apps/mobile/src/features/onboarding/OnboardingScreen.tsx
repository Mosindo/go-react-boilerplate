import React, { useEffect, useMemo, useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Gender, Preferences, ProfileInput, RelationshipGoal } from "../../api/types";
import { genderLabels, genders, goalLabels, relationshipGoals } from "../../lib/labels";
import { getApproximatePosition } from "../../lib/location";
import { parseBirthdate, splitIsoDate, validateFirstName, type BirthdateParts } from "../../lib/validation";
import { useMyProfile, useSavePreferences, useSaveProfile, useSetLocation } from "../../state/profile";
import { signOut } from "../../state/session";
import { useTheme } from "../../theme";
import { Button, Chip, ChipRow, Icon, IconButton, ProgressBar, Screen, SectionTitle, Text, TextField, showToast } from "../../ui";
import { BirthdateInput } from "../profile/BirthdateInput";
import { InterestPicker } from "../profile/InterestPicker";
import { PhotoGrid } from "../profile/PhotoGrid";
import { PreferencesForm, defaultPreferences } from "../settings/PreferencesForm";

type Step = "name" | "birthdate" | "gender" | "preferences" | "photos" | "about" | "location";
const steps: Step[] = ["name", "birthdate", "gender", "preferences", "photos", "about", "location"];

const titles: Record<Step, { title: string; subtitle: string }> = {
  name: { title: "Comment vous appelez-vous ?", subtitle: "Seul votre prénom sera visible." },
  birthdate: { title: "Votre date de naissance", subtitle: "Seul votre âge est affiché. Hearth est réservé aux majeurs." },
  gender: { title: "Vous êtes…", subtitle: "Pour vous présenter aux bonnes personnes." },
  preferences: { title: "Qui souhaitez-vous rencontrer ?", subtitle: "Vous pourrez changer cela à tout moment." },
  photos: { title: "Ajoutez vos photos", subtitle: "Au moins une, où l'on voit bien votre visage. La première est votre photo principale." },
  about: { title: "Parlez un peu de vous", subtitle: "Une bio courte et quelques centres d'intérêt aident à briser la glace." },
  location: { title: "Rencontrez près de chez vous", subtitle: "Votre position exacte n'est jamais partagée : les autres voient seulement une distance arrondie." }
};

/**
 * Guided profile creation. Progress is saved on the server at each step, so
 * the flow resumes where the user left off after a restart.
 */
export default function OnboardingScreen({ onDone }: { onDone: () => void }) {
  const { spacing } = useTheme();
  const profile = useMyProfile();
  const saveProfile = useSaveProfile();
  const savePreferences = useSavePreferences();
  const setLocation = useSetLocation();
  const state = profile.data;

  const initialStep = useMemo<Step>(() => {
    if (!state?.completion.hasProfile) return "name";
    if (!state.completion.hasPreferences) return "preferences";
    if (!state.completion.hasPhoto) return "photos";
    return "about";
  }, [state?.completion.hasProfile, state?.completion.hasPreferences, state?.completion.hasPhoto]);

  const [step, setStep] = useState<Step>(initialStep);
  const [firstName, setFirstName] = useState(state?.profile?.firstName ?? "");
  const [birth, setBirth] = useState<BirthdateParts>(
    state?.profile ? splitIsoDate(state.profile.birthdate) : { day: "", month: "", year: "" }
  );
  const [gender, setGender] = useState<Gender | null>(state?.profile?.gender ?? null);
  const [prefs, setPrefs] = useState<Preferences>(state?.preferences ?? defaultPreferences);
  const [bio, setBio] = useState(state?.profile?.bio ?? "");
  const [goal, setGoal] = useState<RelationshipGoal | null>(state?.profile?.relationshipGoal ?? null);
  const [interestIds, setInterestIds] = useState<number[]>(state?.profile?.interests.map((i) => i.id) ?? []);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => setError(null), [step]);

  const birthResult = parseBirthdate(birth);
  const index = steps.indexOf(step);
  const photos = state?.photos ?? [];

  function profileInput(): ProfileInput | null {
    if ("error" in birthResult || !gender) return null;
    return {
      firstName: firstName.trim(),
      birthdate: birthResult.iso,
      gender,
      bio,
      jobTitle: state?.profile?.jobTitle ?? "",
      education: state?.profile?.education ?? "",
      city: state?.profile?.city ?? "",
      heightCm: state?.profile?.heightCm ?? null,
      relationshipGoal: goal,
      interestIds
    };
  }

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  }

  const go = (next: Step) => setStep(next);

  async function next() {
    switch (step) {
      case "name": {
        const invalid = validateFirstName(firstName);
        if (invalid) return setError(invalid);
        return go("birthdate");
      }
      case "birthdate":
        if ("error" in birthResult) return setError(birthResult.error);
        return go("gender");
      case "gender":
        if (!gender) return setError("Choisissez une option.");
        return go("preferences");
      case "preferences":
        if (prefs.interestedIn.length === 0) return setError("Choisissez au moins une option.");
        return run(async () => {
          const input = profileInput();
          if (!input) throw new Error("Vérifiez vos informations.");
          await saveProfile.mutateAsync(input);
          await savePreferences.mutateAsync(prefs);
          go("photos");
        });
      case "photos":
        if (photos.length === 0) return setError("Ajoutez au moins une photo pour continuer.");
        return go("about");
      case "about":
        return run(async () => {
          const input = profileInput();
          if (!input) throw new Error("Vérifiez vos informations.");
          await saveProfile.mutateAsync(input);
          go("location");
        });
      case "location":
        return run(async () => {
          const coords = await getApproximatePosition();
          await setLocation.mutateAsync(coords);
          showToast("Profil prêt. Bienvenue sur Hearth !", "success");
          onDone();
        });
    }
  }

  function skipLocation() {
    showToast("Profil prêt. Activez la localisation quand vous voulez découvrir des profils.", "info");
    onDone();
  }

  const back = () => {
    if (index > 0) go(steps[index - 1]);
  };

  return (
    <Screen
      scroll
      keyboard
      testID={`onboarding-${step}`}
      footer={
        <View style={{ gap: 8 }}>
          {error ? (
            <Text variant="caption" tone="danger" align="center" accessibilityLiveRegion="polite" testID="onboarding-error">
              {error}
            </Text>
          ) : null}
          <Button
            label={step === "location" ? "Activer la localisation" : "Continuer"}
            icon={step === "location" ? "navigate" : undefined}
            onPress={() => void next()}
            loading={busy}
            testID="onboarding-next"
          />
          {step === "location" ? (
            <Button label="Plus tard" variant="ghost" onPress={skipLocation} disabled={busy} testID="onboarding-skip" />
          ) : null}
        </View>
      }
    >
      <View style={[styles.top, { gap: spacing.sm, paddingTop: spacing.xs }]}>
        <View style={styles.topRow}>
          {index > 0 ? (
            <IconButton icon="chevron-back" label="Étape précédente" onPress={back} />
          ) : (
            <IconButton icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} />
          )}
          <Text variant="caption" tone="muted">
            Étape {index + 1} sur {steps.length}
          </Text>
          <View style={{ width: 44 }} />
        </View>
        <ProgressBar progress={(index + 1) / steps.length} />
      </View>

      <View style={[styles.body, { gap: spacing.lg }]}>
        <View style={{ gap: 6 }}>
          <Text variant="title" accessibilityRole="header">
            {titles[step].title}
          </Text>
          <Text tone="muted">{titles[step].subtitle}</Text>
        </View>

        {step === "name" ? (
          <TextField
            label="Prénom"
            value={firstName}
            onChangeText={setFirstName}
            autoCapitalize="words"
            autoComplete="given-name"
            maxLength={40}
            returnKeyType="next"
            onSubmitEditing={() => void next()}
            testID="onboarding-firstname"
          />
        ) : null}

        {step === "birthdate" ? (
          <View style={{ gap: 12 }}>
            <BirthdateInput value={birth} onChange={setBirth} />
            {"age" in birthResult ? (
              <Text variant="subheading" tone="accent">
                {birthResult.age} ans
              </Text>
            ) : null}
          </View>
        ) : null}

        {step === "gender" ? (
          <View style={{ gap: 10 }}>
            {genders.map((g) => (
              <Button
                key={g}
                label={genderLabels[g]}
                variant={gender === g ? "primary" : "secondary"}
                onPress={() => setGender(g)}
                testID={`gender-${g}`}
              />
            ))}
          </View>
        ) : null}

        {step === "preferences" ? <PreferencesForm value={prefs} onChange={setPrefs} /> : null}

        {step === "photos" ? <PhotoGrid photos={photos} /> : null}

        {step === "about" ? (
          <View>
            <TextField
              label="Bio (facultatif)"
              value={bio}
              onChangeText={setBio}
              multiline
              maxLength={500}
              counter
              placeholder="Ce qui vous fait sourire, votre dimanche idéal…"
              testID="onboarding-bio"
            />
            <SectionTitle>Ce que je recherche</SectionTitle>
            <ChipRow>
              {relationshipGoals.map((g) => (
                <Chip key={g} label={goalLabels[g]} selected={goal === g} onPress={() => setGoal(goal === g ? null : g)} />
              ))}
            </ChipRow>
            <SectionTitle>Centres d’intérêt</SectionTitle>
            <InterestPicker selected={interestIds} onChange={setInterestIds} />
          </View>
        ) : null}

        {step === "location" ? (
          <View style={styles.locationIllustration}>
            <Icon name="location-outline" size={64} />
            <Text tone="muted" align="center">
              Nous enregistrons une position arrondie à environ 1 km, uniquement pour calculer des distances. Vous pouvez la
              supprimer à tout moment dans les réglages.
            </Text>
          </View>
        ) : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  top: { maxWidth: 560, width: "100%", alignSelf: "center" },
  topRow: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  body: { maxWidth: 560, width: "100%", alignSelf: "center", paddingTop: 20 },
  locationIllustration: { alignItems: "center", gap: 16, paddingVertical: 24 }
});
