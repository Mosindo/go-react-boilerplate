import React, { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { savePreferences, saveProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Gender, MyProfile, RelationshipGoal } from "../../api/types";
import { checkBirthdate, isValidFirstName } from "../../lib/validation";
import { useAuth } from "../../state/auth";
import { useOnboardingDone } from "../../navigation/onboardingGate";
import { useMyProfile } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Card, LoadingState, Screen, Text, TextField, showToast } from "../../ui";
import { shareApproximateLocation } from "../profile/location";
import { PhotoManager } from "../profile/PhotoManager";
import {
  BirthdateFields,
  GenderSelect,
  GoalSelect,
  InterestPicker,
  InterestedInSelect
} from "../profile/ProfileFields";

const STEPS = ["identity", "gender", "looking", "about", "photos", "location"] as const;
type Step = (typeof STEPS)[number];

const TITLES: Record<Step, { title: string; subtitle: string }> = {
  identity: { title: "Faisons connaissance", subtitle: "Votre prénom et votre âge apparaîtront sur votre profil." },
  gender: { title: "Vous êtes…", subtitle: "Cela nous aide à vous présenter aux bonnes personnes." },
  looking: { title: "Vous aimeriez rencontrer…", subtitle: "Vous pourrez changer d'avis à tout moment." },
  about: {
    title: "Parlez un peu de vous",
    subtitle: "Quelques mots et centres d'intérêt suffisent pour lancer la conversation."
  },
  photos: {
    title: "Ajoutez vos photos",
    subtitle: "Au moins une photo, jusqu'à six. La première sera votre photo principale."
  },
  location: {
    title: "Rencontres à proximité",
    subtitle: "Votre position exacte n'est jamais partagée : seule une distance approximative est affichée."
  }
};

export function OnboardingScreen() {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const { signOut } = useAuth();
  const profileQuery = useMyProfile();
  const onboardingDone = useOnboardingDone();

  const [step, setStep] = useState<Step>("identity");
  const [firstName, setFirstName] = useState("");
  const [birth, setBirth] = useState({ day: "", month: "", year: "" });
  const [gender, setGender] = useState<Gender | null>(null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>([]);
  const [goal, setGoal] = useState<RelationshipGoal>("unsure");
  const [bio, setBio] = useState("");
  const [occupation, setOccupation] = useState("");
  const [city, setCity] = useState("");
  const [interests, setInterests] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [prefilled, setPrefilled] = useState(false);

  // Resume where the member left off (profile saved but no photo yet).
  useEffect(() => {
    const data = profileQuery.data;
    if (!data || prefilled) return;
    setPrefilled(true);
    const p = data.profile;
    if (p) {
      // Resuming: the member already chose who they want to meet.
      setInterestedIn(data.preferences.interestedIn);
      const [y, m, d] = p.birthdate.split("-");
      setFirstName(p.firstName);
      setBirth({ day: d, month: m, year: y });
      setGender(p.gender);
      setGoal(p.relationshipGoal);
      setBio(p.bio);
      setOccupation(p.occupation);
      setCity(p.city);
      setInterests(p.interests.map((i) => i.slug));
      setStep("photos");
    }
  }, [profileQuery.data, prefilled]);

  if (profileQuery.isLoading || !profileQuery.data) {
    return <LoadingState label="Préparation de votre profil…" />;
  }
  const photos = profileQuery.data.profile?.photos ?? [];
  const index = STEPS.indexOf(step);
  const birthCheck = checkBirthdate(birth.day, birth.month, birth.year);

  const go = (next: Step) => {
    setError(null);
    setStep(next);
  };

  const saveAll = async () => {
    if (!birthCheck.ok || !gender) return;
    setBusy(true);
    setError(null);
    try {
      const saved = await saveProfile({
        firstName: firstName.trim(),
        birthdate: birthCheck.iso,
        gender,
        bio,
        occupation,
        relationshipGoal: goal,
        city,
        interests
      });
      const prefs = await savePreferences({
        ...saved.preferences,
        interestedIn,
        minAge: Math.max(18, birthCheck.age - 8),
        maxAge: Math.min(99, birthCheck.age + 8)
      });
      queryClient.setQueryData<MyProfile>(queryKeys.myProfile, { ...saved, preferences: prefs });
      go("photos");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const finish = async (withLocation: boolean) => {
    setBusy(true);
    try {
      if (withLocation) {
        await shareApproximateLocation();
        showToast("Position approximative enregistrée.", "success");
      }
    } catch (err) {
      showToast(errorMessage(err), "error");
    } finally {
      setBusy(false);
      await queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
      onboardingDone();
    }
  };

  const next = () => {
    switch (step) {
      case "identity":
        if (!isValidFirstName(firstName)) {
          setError("Indiquez votre prénom (lettres uniquement).");
          return;
        }
        if (!birthCheck.ok) {
          setError(birthCheck.error);
          return;
        }
        go("gender");
        return;
      case "gender":
        if (!gender) {
          setError("Choisissez une option.");
          return;
        }
        go("looking");
        return;
      case "looking":
        if (interestedIn.length === 0) {
          setError("Choisissez au moins une option.");
          return;
        }
        go("about");
        return;
      case "about":
        void saveAll();
        return;
      case "photos":
        if (photos.length === 0) {
          setError("Ajoutez au moins une photo pour continuer.");
          return;
        }
        go("location");
        return;
      case "location":
        void finish(true);
        return;
    }
  };

  const back = () => {
    if (index > 0 && step !== "photos") {
      go(STEPS[index - 1]);
    }
  };

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={
        <View style={styles.footer}>
          {error ? (
            <Text accessibilityLiveRegion="polite" color="danger" testID="onboarding-error">
              {error}
            </Text>
          ) : null}
          <Button
            label={
              step === "location"
                ? "Partager ma position approximative"
                : step === "about"
                  ? "Enregistrer et continuer"
                  : "Continuer"
            }
            loading={busy}
            onPress={next}
            testID="onboarding-next"
          />
          {step === "location" ? (
            <Button
              label="Plus tard"
              onPress={() => void finish(false)}
              testID="onboarding-skip-location"
              variant="ghost"
            />
          ) : index > 0 && step !== "photos" ? (
            <Button label="Retour" onPress={back} variant="ghost" />
          ) : step === "identity" ? (
            <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
          ) : null}
        </View>
      }
      scroll
      testID={`onboarding-${step}`}
    >
      <View style={styles.progress} accessibilityLabel={`Étape ${index + 1} sur ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View key={s} style={[styles.bar, i <= index ? styles.barActive : null]} />
        ))}
      </View>
      <Text accessibilityRole="header" variant="title">
        {TITLES[step].title}
      </Text>
      <Text color="textMuted">{TITLES[step].subtitle}</Text>

      {step === "identity" ? (
        <>
          <TextField
            autoCapitalize="words"
            autoComplete="given-name"
            label="Prénom"
            maxLength={40}
            onChangeText={setFirstName}
            testID="onboarding-firstname"
            value={firstName}
          />
          <BirthdateFields
            day={birth.day}
            month={birth.month}
            onChange={(part, value) => setBirth((b) => ({ ...b, [part]: value }))}
            year={birth.year}
          />
        </>
      ) : null}
      {step === "gender" ? <GenderSelect onChange={setGender} value={gender} /> : null}
      {step === "looking" ? (
        <>
          <InterestedInSelect onChange={setInterestedIn} value={interestedIn} />
          <Text style={styles.section} variant="heading">
            Ce que vous recherchez
          </Text>
          <GoalSelect onChange={setGoal} value={goal} />
        </>
      ) : null}
      {step === "about" ? (
        <>
          <TextField
            counter
            label="Bio"
            maxLength={500}
            multiline
            onChangeText={setBio}
            placeholder="Ce qui vous fait sourire, ce que vous aimez partager…"
            testID="onboarding-bio"
            value={bio}
          />
          <TextField label="Métier (facultatif)" maxLength={80} onChangeText={setOccupation} value={occupation} />
          <TextField label="Ville (facultatif)" maxLength={80} onChangeText={setCity} value={city} />
          <Text style={styles.section} variant="heading">
            Centres d’intérêt
          </Text>
          <InterestPicker onChange={setInterests} value={interests} />
        </>
      ) : null}
      {step === "photos" ? <PhotoManager photos={photos} testID="photo-manager" /> : null}
      {step === "location" ? (
        <Card style={styles.privacy}>
          {[
            "Votre position est arrondie à environ 1 km avant d’être enregistrée.",
            "Les autres membres ne voient qu’une distance approximative, jamais votre adresse.",
            "Vous pouvez la supprimer ou masquer votre distance à tout moment dans les réglages."
          ].map((line) => (
            <View key={line} style={styles.privacyRow}>
              <Ionicons color={theme.colors.accent} name="shield-checkmark-outline" size={20} />
              <Text style={styles.flex}>{line}</Text>
            </View>
          ))}
        </Card>
      ) : null}
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    progress: { flexDirection: "row", gap: 6, marginBottom: t.spacing.xs },
    bar: { flex: 1, height: 4, borderRadius: 2, backgroundColor: t.colors.border },
    barActive: { backgroundColor: t.colors.primary },
    section: { marginTop: t.spacing.sm },
    footer: { gap: t.spacing.xxs },
    privacy: { marginTop: t.spacing.md },
    privacyRow: { flexDirection: "row", gap: t.spacing.sm, alignItems: "flex-start" },
    flex: { flex: 1 }
  });
