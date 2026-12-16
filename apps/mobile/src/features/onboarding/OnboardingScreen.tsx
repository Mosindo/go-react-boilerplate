import React, { useEffect, useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Gender, RelationshipGoal } from "../../api/types";
import { checkBirthdate, isValidFirstName } from "../../lib/validation";
import { useAuth } from "../../state/AuthProvider";
import { setOnboardingActive } from "../../state/onboarding";
import { useTheme } from "../../theme";
import { Button, Loading, Screen, Text, TextField } from "../../ui";
import { BirthdateField, GenderField, GoalField, InterestedInField, InterestsField, partsFromIso, type BirthdateParts } from "../profile/fields";
import { useInterests, useOwnProfile, useSaveProfile } from "../profile/hooks";
import { LocationCard } from "../profile/LocationCard";
import { PhotoGrid } from "../profile/PhotoGrid";

type Step = "identity" | "intentions" | "about" | "photos" | "location";
const STEPS: Step[] = ["identity", "intentions", "about", "photos", "location"];

const titles: Record<Step, { title: string; subtitle: string }> = {
  identity: { title: "Faisons connaissance", subtitle: "Votre prénom et votre âge seront visibles sur votre profil." },
  intentions: { title: "Vos envies", subtitle: "Vous pourrez les modifier à tout moment." },
  about: { title: "Parlez de vous", subtitle: "Quelques mots et passions aident à lancer la conversation." },
  photos: { title: "Vos photos", subtitle: "Ajoutez au moins une photo où l'on voit bien votre visage." },
  location: { title: "Près de chez vous", subtitle: "Facultatif, mais utile pour des rencontres à proximité." }
};

export function OnboardingScreen() {
  const { me, refreshMe, signOut } = useAuth();
  const { colors, spacing } = useTheme();
  const profileQuery = useOwnProfile(Boolean(me?.hasProfile));
  const interests = useInterests();
  const save = useSaveProfile();

  const [step, setStep] = useState<Step>(me?.hasProfile ? "photos" : "identity");
  const [firstName, setFirstName] = useState("");
  const [birth, setBirth] = useState<BirthdateParts>({ day: "", month: "", year: "" });
  const [gender, setGender] = useState<Gender | null>(null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>([]);
  const [goal, setGoal] = useState<RelationshipGoal>("unsure");
  const [bio, setBio] = useState("");
  const [occupation, setOccupation] = useState("");
  const [selectedInterests, setSelectedInterests] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [finishing, setFinishing] = useState(false);

  useEffect(() => {
    setOnboardingActive(true);
  }, []);

  const profile = profileQuery.data;
  useEffect(() => {
    if (profile) {
      setFirstName(profile.firstName);
      setBirth(partsFromIso(profile.birthdate));
      setGender(profile.gender);
      setInterestedIn(profile.preferences.interestedIn);
      setGoal(profile.relationshipGoal);
      setBio(profile.bio);
      setOccupation(profile.occupation);
      setSelectedInterests(profile.interests.map((i) => i.slug));
    }
  }, [profile]);

  if (me?.hasProfile && profileQuery.isLoading) {
    return <Loading />;
  }

  const birthCheck = checkBirthdate(birth.day, birth.month, birth.year);
  const index = STEPS.indexOf(step);
  const photos = profile?.photos ?? [];

  const validateStep = (): string | null => {
    if (step === "identity") {
      if (!isValidFirstName(firstName)) {
        return "Indiquez votre prénom (lettres uniquement).";
      }
      if (!birthCheck.ok) {
        return birthCheck.error;
      }
      if (!gender) {
        return "Indiquez votre genre.";
      }
    }
    if (step === "intentions" && interestedIn.length === 0) {
      return "Choisissez qui vous souhaitez rencontrer.";
    }
    if (step === "photos" && photos.length === 0) {
      return "Ajoutez au moins une photo pour continuer.";
    }
    return null;
  };

  const next = async () => {
    const problem = validateStep();
    setError(problem);
    if (problem) {
      return;
    }
    if (step === "about") {
      if (!birthCheck.ok || !gender) {
        setStep("identity");
        return;
      }
      try {
        await save.mutateAsync({
          firstName: firstName.trim(),
          birthdate: birthCheck.iso,
          gender,
          bio: bio.trim(),
          occupation: occupation.trim(),
          relationshipGoal: goal,
          interests: selectedInterests,
          interestedIn
        });
      } catch (e) {
        setError(errorMessage(e));
        return;
      }
    }
    if (step === "location") {
      setFinishing(true);
      await refreshMe();
      setOnboardingActive(false);
      return;
    }
    setStep(STEPS[index + 1]);
  };

  const back = () => {
    setError(null);
    if (index > 0 && !(step === "photos" && me?.hasProfile && !profile)) {
      setStep(STEPS[index - 1]);
    }
  };

  return (
    <Screen
      footer={
        <View style={{ gap: spacing.xs, maxWidth: 560, width: "100%", alignSelf: "center" }}>
          {error ? (
            <Text accessibilityLiveRegion="polite" align="center" tone="danger">
              {error}
            </Text>
          ) : null}
          <Button
            label={step === "location" ? "Commencer à découvrir" : "Continuer"}
            loading={save.isPending || finishing}
            onPress={next}
            testID="onboarding-next"
          />
          {index > 0 ? <Button label="Retour" onPress={back} variant="ghost" /> : <Button
              label="Se déconnecter"
              onPress={() => {
                setOnboardingActive(false);
                void signOut();
              }}
              variant="ghost"
            />}
        </View>
      }
      scroll
    >
      <View style={{ gap: spacing.lg, paddingTop: spacing.lg, maxWidth: 560, width: "100%", alignSelf: "center" }}>
        <View accessibilityLabel={`Étape ${index + 1} sur ${STEPS.length}`} style={{ flexDirection: "row", gap: 6 }}>
          {STEPS.map((s, i) => (
            <View key={s} style={{ flex: 1, height: 4, borderRadius: 2, backgroundColor: i <= index ? colors.primary : colors.border }} />
          ))}
        </View>
        <View style={{ gap: spacing.xs }}>
          <Text accessibilityRole="header" serif variant="title">
            {titles[step].title}
          </Text>
          <Text tone="muted">{titles[step].subtitle}</Text>
        </View>

        {step === "identity" ? (
          <>
            <TextField autoComplete="given-name" label="Prénom" maxLength={40} onChangeText={setFirstName} testID="onboarding-firstname" value={firstName} />
            <BirthdateField onChange={setBirth} value={birth} />
            <GenderField onChange={setGender} value={gender} />
          </>
        ) : null}

        {step === "intentions" ? (
          <>
            <InterestedInField onChange={setInterestedIn} value={interestedIn} />
            <GoalField onChange={setGoal} value={goal} />
          </>
        ) : null}

        {step === "about" ? (
          <>
            <TextField counter label="Bio" maxLength={500} multiline onChangeText={setBio} placeholder="Ce qui vous fait sourire, vos dimanches idéaux…" value={bio} />
            <TextField label="Profession (facultatif)" maxLength={60} onChangeText={setOccupation} value={occupation} />
            {interests.data ? <InterestsField catalog={interests.data} onChange={setSelectedInterests} value={selectedInterests} /> : <Loading />}
          </>
        ) : null}

        {step === "photos" ? (
          <>
            <PhotoGrid photos={photos} />
            <Text tone="subtle" variant="caption">
              Les photos sont recompressées et leurs métadonnées (dont la localisation GPS) sont supprimées.
            </Text>
          </>
        ) : null}

        {step === "location" ? <LocationCard profile={profile} /> : null}
      </View>
    </Screen>
  );
}
