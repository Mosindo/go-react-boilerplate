import React, { useEffect, useRef, useState } from "react";
import { Animated, Platform, Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { MyProfile } from "../../api/types";
import { AboutFields, BasicsFields, PreferencesFields, type AboutValue, type BasicsErrors, type BasicsValue, type PreferencesValue } from "../../features/profile/ProfileFields";
import { LocationControl } from "../../features/profile/LocationControl";
import { PhotoManager } from "../../features/profile/PhotoManager";
import { useInterests, useMyProfile, usePhotoMutations, useSavePreferences, useSaveProfile } from "../../hooks/useProfile";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Button, ErrorState, InlineError, Loading, Screen, Text } from "../../shared/ui";
import { ageOn, clamp, parseBirthdate, validateAgeRange, validateBirthdate, validateFirstName } from "../../utils/validation";

const STEPS = ["basics", "preferences", "about", "photos", "location"] as const;
type Step = (typeof STEPS)[number];

const stepCopy: Record<Step, { title: string; subtitle: string }> = {
  basics: { title: "First, the basics", subtitle: "This is how you'll appear to others." },
  preferences: { title: "Who would you like to meet?", subtitle: "You can change this anytime." },
  about: { title: "A little about you", subtitle: "A few honest lines go a long way." },
  photos: { title: "Add your photos", subtitle: "At least one, up to six. The first one is your main photo." },
  location: { title: "Find people nearby", subtitle: "Optional — we only ever show an approximate distance." }
};

function defaultPreferences(birthdate: string): PreferencesValue {
  const date = parseBirthdate(birthdate);
  const age = date ? ageOn(date) : 30;
  return {
    interestedIn: [],
    minAge: clamp(age - 6, 18, 100),
    maxAge: clamp(age + 6, 18, 100),
    maxDistanceKm: 50
  };
}

/** Generates a 400x400 PNG on web so Playwright can finish onboarding without a file dialog. */
function E2EPhotoHelper() {
  const { upload } = usePhotoMutations();
  if (process.env.EXPO_PUBLIC_E2E !== "1" || Platform.OS !== "web" || typeof document === "undefined") {
    return null;
  }
  return (
    <Pressable
      testID="onboarding-e2e-photo-button"
      accessibilityLabel="Upload generated test photo"
      style={styles.e2e}
      onPress={() => {
        const canvas = document.createElement("canvas");
        canvas.width = 400;
        canvas.height = 400;
        const context = canvas.getContext("2d");
        if (context) {
          context.fillStyle = "#D9654B";
          context.fillRect(0, 0, 400, 400);
        }
        upload.mutate({ uri: canvas.toDataURL("image/png"), mimeType: "image/png", fileName: "e2e.png" });
      }}
    />
  );
}

export default function OnboardingScreen() {
  const { spacing, colors, radii } = useTheme();
  const { refreshMe, signOut } = useSession();
  const profileQuery = useMyProfile();
  const interestsQuery = useInterests();
  const saveProfile = useSaveProfile();
  const savePreferences = useSavePreferences();

  const [step, setStep] = useState<Step>("basics");
  const [basics, setBasics] = useState<BasicsValue>({ firstName: "", birthdate: "", gender: null });
  const [basicsErrors, setBasicsErrors] = useState<BasicsErrors>({});
  const [preferences, setPreferences] = useState<PreferencesValue | null>(null);
  const [preferencesError, setPreferencesError] = useState<string | null>(null);
  const [about, setAbout] = useState<AboutValue>({ bio: "", city: "", interestIds: [] });
  const [finishing, setFinishing] = useState(false);
  const hydrated = useRef(false);
  const fade = useRef(new Animated.Value(1)).current;

  // Resume where the user left off when a profile already exists.
  useEffect(() => {
    const existing: MyProfile | null | undefined = profileQuery.data;
    if (hydrated.current || profileQuery.isPending) {
      return;
    }
    hydrated.current = true;
    if (existing) {
      setBasics({ firstName: existing.firstName, birthdate: existing.birthdate, gender: existing.gender });
      setPreferences(existing.preferences);
      setAbout({ bio: existing.bio, city: existing.city, interestIds: existing.interests.map((interest) => interest.id) });
      setStep("photos");
    }
  }, [profileQuery.data, profileQuery.isPending]);

  useEffect(() => {
    fade.setValue(0);
    Animated.timing(fade, { toValue: 1, duration: 220, useNativeDriver: true }).start();
  }, [fade, step]);

  if (profileQuery.isPending) {
    return <Loading label="Getting things ready…" />;
  }
  if (profileQuery.isError) {
    return <ErrorState message={errorMessage(profileQuery.error)} onRetry={() => void profileQuery.refetch()} />;
  }

  const profile = profileQuery.data;
  const photos = profile?.photos ?? [];
  const stepIndex = STEPS.indexOf(step);
  const currentPreferences = preferences ?? defaultPreferences(basics.birthdate);

  async function finish() {
    setFinishing(true);
    try {
      await refreshMe();
    } finally {
      setFinishing(false);
    }
  }

  async function next() {
    if (step === "basics") {
      const errors: BasicsErrors = {
        firstName: validateFirstName(basics.firstName),
        birthdate: validateBirthdate(basics.birthdate),
        gender: basics.gender ? null : "Choose the option that fits you best."
      };
      setBasicsErrors(errors);
      if (!errors.firstName && !errors.birthdate && !errors.gender) {
        if (!preferences) {
          setPreferences(defaultPreferences(basics.birthdate));
        }
        setStep("preferences");
      }
      return;
    }
    if (step === "preferences") {
      const error =
        currentPreferences.interestedIn.length === 0
          ? "Choose at least one option."
          : validateAgeRange(currentPreferences.minAge, currentPreferences.maxAge);
      setPreferencesError(error);
      if (!error) {
        setPreferences(currentPreferences);
        setStep("about");
      }
      return;
    }
    if (step === "about") {
      if (!basics.gender) {
        setStep("basics");
        return;
      }
      try {
        await saveProfile.mutateAsync({
          firstName: basics.firstName.trim(),
          birthdate: basics.birthdate.trim(),
          gender: basics.gender,
          bio: about.bio.trim(),
          city: about.city.trim(),
          interestIds: about.interestIds
        });
        await savePreferences.mutateAsync(currentPreferences);
        setStep("photos");
      } catch {
        // Errors are rendered from the mutation state below.
      }
      return;
    }
    if (step === "photos") {
      setStep("location");
    }
  }

  const saving = saveProfile.isPending || savePreferences.isPending;
  const saveError = saveProfile.error ?? savePreferences.error;
  const canGoBack = stepIndex > 0;

  const footer =
    step === "location" ? (
      <View style={{ gap: spacing.sm }}>
        <Button label="Start discovering" fullWidth loading={finishing} onPress={finish} testID="onboarding-finish-button" />
        <Button label="Not now" variant="ghost" onPress={finish} disabled={finishing} testID="onboarding-skip-location-button" />
      </View>
    ) : (
      <View style={styles.footerRow}>
        {canGoBack ? (
          <Button label="Back" variant="secondary" onPress={() => setStep(STEPS[stepIndex - 1])} style={styles.back} />
        ) : null}
        <Button
          label={step === "photos" ? "Continue" : "Next"}
          onPress={next}
          loading={saving}
          disabled={step === "photos" && photos.length === 0}
          style={styles.flex}
          testID="onboarding-next-button"
        />
      </View>
    );

  return (
    <Screen scroll edges={["top", "bottom"]} footer={footer} testID="onboarding-screen">
      <View style={[styles.progress, { marginTop: spacing.md, marginBottom: spacing.xl }]} accessibilityLabel={`Step ${stepIndex + 1} of ${STEPS.length}`}>
        {STEPS.map((item, index) => (
          <View
            key={item}
            style={[styles.progressBar, { backgroundColor: index <= stepIndex ? colors.accent : colors.border, borderRadius: radii.pill }]}
          />
        ))}
      </View>
      <Animated.View style={{ opacity: fade }}>
        <Text variant="title">{stepCopy[step].title}</Text>
        <Text tone="muted" style={{ marginTop: spacing.xs, marginBottom: spacing.xl }}>
          {stepCopy[step].subtitle}
        </Text>
        {step === "basics" ? <BasicsFields value={basics} errors={basicsErrors} onChange={setBasics} /> : null}
        {step === "preferences" ? (
          <PreferencesFields value={currentPreferences} error={preferencesError} onChange={setPreferences} />
        ) : null}
        {step === "about" ? (
          <AboutFields value={about} interests={interestsQuery.data} interestsLoading={interestsQuery.isPending} onChange={setAbout} />
        ) : null}
        {step === "photos" ? (
          <>
            <PhotoManager photos={photos} addButtonTestID="onboarding-add-photo-button" />
            <E2EPhotoHelper />
          </>
        ) : null}
        {step === "location" ? <LocationControl hasLocation={profile?.hasLocation ?? false} testID="onboarding-location-button" /> : null}
        <InlineError message={saveError ? errorMessage(saveError) : null} />
      </Animated.View>
      <Button label="Sign out" variant="ghost" onPress={() => void signOut()} style={{ marginTop: spacing.xxl }} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: 6 },
  progressBar: { flex: 1, height: 4 },
  footerRow: { flexDirection: "row", gap: 10 },
  back: { minWidth: 100 },
  flex: { flex: 1 },
  e2e: { width: 8, height: 8, opacity: 0.01 }
});
