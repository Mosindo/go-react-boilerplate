import React, { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { MyProfile, Preferences } from "../../api/types";
import {
  AboutFields,
  BasicsFields,
  draftFromProfile,
  draftToInput,
  validateBasics,
  type DraftErrors
} from "../../components/ProfileFields";
import { LocationCard } from "../../components/LocationCard";
import { PhotoGrid } from "../../components/PhotoGrid";
import { DEFAULT_PREFERENCES, PreferencesForm } from "../../components/PreferencesForm";
import { useInterests, useMyProfile, useSetMyProfile } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import { useOnboardingGate } from "../../navigation/OnboardingGate";
import { colors } from "../../theme/tokens";
import { Button, LoadingState, Screen, Text, showToast } from "../../ui";

const STEPS = ["basics", "about", "preferences", "location", "photos"] as const;
type Step = (typeof STEPS)[number];

const TITLES: Record<Step, { title: string; subtitle: string }> = {
  basics: { title: "Faisons connaissance", subtitle: "Votre prénom et votre âge seront visibles." },
  about: { title: "Parlez de vous", subtitle: "Une bio sincère fait toute la différence." },
  preferences: { title: "Qui cherchez-vous ?", subtitle: "Modifiable à tout moment." },
  location: { title: "Près de chez vous", subtitle: "Facultatif, mais bien plus pertinent." },
  photos: { title: "Vos photos", subtitle: "Au moins une photo, jusqu'à six." }
};

function firstIncompleteStep(profile: MyProfile): Step {
  if (!profile.onboarding.hasProfile) {
    return "basics";
  }
  if (!profile.onboarding.hasPreferences) {
    return "preferences";
  }
  return "photos";
}

export default function OnboardingScreen() {
  const { signOut } = useAuth();
  const { finish } = useOnboardingGate();
  const profileQuery = useMyProfile();
  const interests = useInterests();
  const setProfile = useSetMyProfile();
  const [step, setStep] = useState<Step | null>(null);
  const [draft, setDraft] = useState(draftFromProfile(null));
  const [errors, setErrors] = useState<DraftErrors>({});
  const [prefs, setPrefs] = useState<Preferences>(DEFAULT_PREFERENCES);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (profileQuery.data && step === null) {
      setStep(firstIncompleteStep(profileQuery.data));
      setDraft(draftFromProfile(profileQuery.data.profile));
      if (profileQuery.data.preferences) {
        setPrefs(profileQuery.data.preferences);
      }
    }
  }, [profileQuery.data, step]);

  if (!profileQuery.data || step === null) {
    return <LoadingState label="Préparation de votre profil…" />;
  }
  const profile = profileQuery.data;
  const index = STEPS.indexOf(step);
  const back = index > 0 ? () => setStep(STEPS[index - 1]) : undefined;

  const save = async (action: () => Promise<MyProfile>, next: Step) => {
    setSaving(true);
    try {
      setProfile(await action());
      setStep(next);
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setSaving(false);
    }
  };

  const onNext = () => {
    switch (step) {
      case "basics": {
        const found = validateBasics(draft);
        setErrors(found);
        if (Object.keys(found).length === 0) {
          setStep("about");
        }
        return;
      }
      case "about": {
        const input = draftToInput(draft);
        if (input) {
          void save(() => profileApi.save(input), "preferences");
        }
        return;
      }
      case "preferences":
        if (prefs.interestedIn.length === 0) {
          showToast("Choisissez au moins une option.", "error");
          return;
        }
        void save(() => profileApi.savePreferences(prefs), "location");
        return;
      case "location":
        setStep("photos");
        return;
      case "photos":
        finish();
        return;
    }
  };

  const nextLabel = step === "photos" ? "Commencer à découvrir" : step === "location" ? "Continuer" : "Suivant";
  const nextDisabled = step === "photos" && profile.photos.length === 0;

  return (
    <Screen
      title={TITLES[step].title}
      subtitle={TITLES[step].subtitle}
      onBack={back}
      scroll
      testID={`onboarding-${step}`}
      right={index === 0 ? <Button label="Quitter" variant="ghost" onPress={signOut} /> : undefined}
      footer={
        <Button label={nextLabel} onPress={onNext} loading={saving} disabled={nextDisabled} testID="onboarding-next" />
      }
    >
      <View style={styles.progress} accessibilityLabel={`Étape ${index + 1} sur ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View key={s} style={[styles.bar, i <= index ? styles.barActive : null]} />
        ))}
      </View>
      {step === "basics" ? (
        <BasicsFields
          draft={draft}
          onChange={setDraft}
          errors={errors}
          birthdateLocked={profile.onboarding.hasProfile}
        />
      ) : null}
      {step === "about" ? <AboutFields draft={draft} onChange={setDraft} interests={interests.data ?? []} /> : null}
      {step === "preferences" ? <PreferencesForm value={prefs} onChange={setPrefs} /> : null}
      {step === "location" ? <LocationCard hasLocation={profile.profile?.hasLocation ?? false} /> : null}
      {step === "photos" ? (
        <>
          <PhotoGrid photos={profile.photos} />
          <Text variant="caption" tone="subtle">
            Les photos sont recompressées et leurs métadonnées (dont la localisation GPS) sont supprimées.
          </Text>
        </>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: 6 },
  bar: { flex: 1, height: 4, borderRadius: 2, backgroundColor: colors.border },
  barActive: { backgroundColor: colors.accent }
});
