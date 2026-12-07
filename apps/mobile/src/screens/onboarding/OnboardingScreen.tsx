import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/endpoints";
import type { Gender, MyProfile, Photo, RelationshipGoal } from "../../api/types";
import { AgeRange, DistanceStepper, GenderPicker, GoalPicker, InterestedInPicker, InterestPicker } from "../../components/Pickers";
import { PhotoGrid } from "../../components/PhotoGrid";
import { errorMessage } from "../../lib/errors";
import { getCoarseLocation } from "../../lib/location";
import { isoToFrench, maskDate, parseFrenchDate, validateBirthdate, validateFirstName } from "../../lib/validation";
import { queryClient, useAuth } from "../../state/AuthProvider";
import { keys, useInterests } from "../../state/queries";
import { useTheme } from "../../theme/ThemeProvider";
import { Banner, Button, Header, Screen, Text, TextField } from "../../ui";

type Step = "basics" | "preferences" | "photos" | "about" | "location";
const steps: Step[] = ["basics", "preferences", "photos", "about", "location"];

/**
 * Guided profile creation. The profile row is created after the first step
 * so photos can be uploaded; the member only reaches discovery once at least
 * one photo exists (server-enforced as well).
 */
export function OnboardingScreen({ initial, onDone }: { initial: MyProfile | null; onDone: () => void }) {
  const { spacing, colors } = useTheme();
  const { signOut } = useAuth();
  const interests = useInterests();

  const [step, setStep] = useState<Step>(initial ? (initial.photos.length > 0 ? "about" : "preferences") : "basics");
  const [firstName, setFirstName] = useState(initial?.firstName ?? "");
  const [birthdate, setBirthdate] = useState(initial ? isoToFrench(initial.birthdate) : "");
  const [gender, setGender] = useState<Gender | null>(initial?.gender ?? null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>([]);
  const [ages, setAges] = useState({ min: 18, max: 45 });
  const [distance, setDistance] = useState(50);
  const [photos, setPhotos] = useState<Photo[]>(initial?.photos ?? []);
  const [bio, setBio] = useState(initial?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(initial?.jobTitle ?? "");
  const [city, setCity] = useState(initial?.city ?? "");
  const [goal, setGoal] = useState<RelationshipGoal>(initial?.relationshipGoal ?? "unsure");
  const [interestIds, setInterestIds] = useState<number[]>(initial?.interests.map((i) => i.id) ?? []);
  const [touched, setTouched] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const index = steps.indexOf(step);
  const go = (next: Step) => {
    setTouched(false);
    setError(null);
    setStep(next);
  };

  const attempt = async (action: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const profilePayload = () => ({
    firstName: firstName.trim(),
    birthdate: parseFrenchDate(birthdate) ?? "",
    gender: gender as Gender,
    bio,
    jobTitle,
    city,
    relationshipGoal: goal,
    interestIds
  });

  const next = () => {
    setTouched(true);
    switch (step) {
      case "basics":
        if (validateFirstName(firstName) || validateBirthdate(birthdate) || !gender) return;
        void attempt(async () => {
          await profileApi.save(profilePayload());
          go("preferences");
        });
        return;
      case "preferences":
        if (interestedIn.length === 0) return;
        void attempt(async () => {
          await profileApi.savePreferences({
            interestedIn,
            minAge: ages.min,
            maxAge: ages.max,
            maxDistanceKm: distance,
            notifyMatches: true,
            notifyMessages: true
          });
          go(photos.length > 0 ? "about" : "photos");
        });
        return;
      case "photos":
        if (photos.length === 0) return;
        go("about");
        return;
      case "about":
        void attempt(async () => {
          await profileApi.save(profilePayload());
          go("location");
        });
        return;
      case "location":
        return;
    }
  };

  const finish = async (withLocation: boolean) => {
    await attempt(async () => {
      if (withLocation) {
        const loc = await getCoarseLocation();
        if (loc === "denied") {
          setError("Localisation refusée : vous pourrez l'activer plus tard dans vos préférences.");
          return;
        }
        if (loc !== "unavailable") {
          await profileApi.setLocation(loc.latitude, loc.longitude);
        }
      }
      // Ensure the server agrees the profile is complete before leaving.
      const profile = await profileApi.get();
      queryClient.setQueryData(keys.profile, profile);
      if (!profile.isComplete) {
        go("photos");
        return;
      }
      onDone();
    });
  };

  return (
    <Screen scroll keyboard testID="onboarding-screen">
      <Header
        onBack={index > 0 ? () => go(steps[index - 1]) : undefined}
        title={`Étape ${index + 1} sur ${steps.length}`}
        right={<Button label="Déconnexion" variant="ghost" size="md" onPress={signOut} />}
      />
      <View style={[styles.progress, { backgroundColor: colors.surfaceAlt }]}>
        <View style={[styles.progressFill, { width: `${((index + 1) / steps.length) * 100}%`, backgroundColor: colors.primary }]} />
      </View>
      <View style={[styles.body, { gap: spacing.lg }]}>
        {error ? <Banner message={error} /> : null}

        {step === "basics" ? (
          <>
            <Text variant="title">Faisons connaissance</Text>
            <TextField
              testID="onboarding-first-name"
              label="Prénom"
              value={firstName}
              onChangeText={setFirstName}
              autoComplete="given-name"
              maxLength={40}
              error={touched ? validateFirstName(firstName) : null}
              hint="C'est ainsi que vous apparaîtrez."
            />
            <TextField
              testID="onboarding-birthdate"
              label="Date de naissance"
              value={birthdate}
              onChangeText={(v) => setBirthdate(maskDate(v))}
              placeholder="JJ/MM/AAAA"
              keyboardType="number-pad"
              error={touched ? validateBirthdate(birthdate) : null}
              hint="Seul votre âge sera affiché. Il ne pourra plus être modifié."
            />
            <View style={styles.field}>
              <Text variant="label" tone="muted">
                Je suis
              </Text>
              <GenderPicker value={gender} onChange={setGender} />
              {touched && !gender ? (
                <Text variant="caption" tone="danger">
                  Choisissez une option.
                </Text>
              ) : null}
            </View>
          </>
        ) : null}

        {step === "preferences" ? (
          <>
            <Text variant="title">Qui souhaitez-vous rencontrer ?</Text>
            <View style={styles.field}>
              <Text variant="label" tone="muted">
                Je souhaite rencontrer
              </Text>
              <InterestedInPicker value={interestedIn} onChange={setInterestedIn} />
              {touched && interestedIn.length === 0 ? (
                <Text variant="caption" tone="danger">
                  Choisissez au moins une option.
                </Text>
              ) : null}
            </View>
            <AgeRange min={ages.min} max={ages.max} onChange={(min, max) => setAges({ min, max })} />
            <DistanceStepper value={distance} onChange={setDistance} />
          </>
        ) : null}

        {step === "photos" ? (
          <>
            <Text variant="title">Ajoutez vos photos</Text>
            <Text tone="muted">
              Au moins une photo, jusqu’à six. La première est votre photo principale. Les métadonnées (dont la position GPS) sont
              supprimées.
            </Text>
            <PhotoGrid photos={photos} onChange={setPhotos} />
            {touched && photos.length === 0 ? (
              <Text variant="caption" tone="danger">
                Ajoutez au moins une photo pour continuer.
              </Text>
            ) : null}
          </>
        ) : null}

        {step === "about" ? (
          <>
            <Text variant="title">Parlez un peu de vous</Text>
            <TextField
              testID="onboarding-bio"
              label="Bio"
              value={bio}
              onChangeText={setBio}
              multiline
              maxLength={500}
              maxLengthCounter={500}
              placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
            />
            <TextField label="Profession (facultatif)" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
            <TextField
              label="Ville (facultatif)"
              value={city}
              onChangeText={setCity}
              maxLength={80}
              autoComplete="postal-address-locality"
            />
            <View style={styles.field}>
              <Text variant="label" tone="muted">
                Je recherche
              </Text>
              <GoalPicker value={goal} onChange={setGoal} />
            </View>
            <View style={styles.field}>
              <Text variant="label" tone="muted">
                Centres d’intérêt
              </Text>
              <InterestPicker all={interests.data ?? []} value={interestIds} onChange={setInterestIds} />
            </View>
          </>
        ) : null}

        {step === "location" ? (
          <>
            <Text variant="title">Trouver des personnes près de vous</Text>
            <Text tone="muted">
              Votre position est arrondie à environ 1 km sur votre téléphone avant d’être envoyée. Les autres membres ne voient qu’une
              distance approximative, jamais votre position.
            </Text>
            <Button
              label="Activer la localisation"
              icon="location-outline"
              loading={busy}
              onPress={() => void finish(true)}
              testID="onboarding-location"
            />
            <Button
              label="Plus tard"
              variant="secondary"
              disabled={busy}
              onPress={() => void finish(false)}
              testID="onboarding-skip-location"
            />
          </>
        ) : (
          <Button label="Continuer" loading={busy} onPress={next} testID="onboarding-next" />
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { height: 4, borderRadius: 2, overflow: "hidden" },
  progressFill: { height: 4 },
  body: { paddingTop: 20, maxWidth: 560, width: "100%", alignSelf: "center" },
  field: { gap: 10 }
});
