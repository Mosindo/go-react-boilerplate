import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import * as Location from "expo-location";
import { useMutation } from "@tanstack/react-query";
import { saveLocation, savePreferences, saveProfile } from "../../api/profile";
import type { Gender, MyProfile } from "../../api/types";
import { BirthdateInput } from "../../components/BirthdateInput";
import { GenderMultiSelect, GenderSelect } from "../../components/GenderPicker";
import { InterestPicker } from "../../components/InterestPicker";
import { PhotoGrid } from "../../components/PhotoGrid";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import { useAuth } from "../../hooks/useAuth";
import { showToast } from "../../shared/feedback";
import { Button, Input, Notice, Screen, Text, colors, radii, spacing } from "../../shared/ui";
import { genderLabels, interestedInLabels } from "../../utils/format";
import { parseBirthdate, splitBirthdate, validateFirstName, type BirthdateParts } from "../../utils/validation";

type Step = "identity" | "about" | "photos" | "location";
const STEPS: Step[] = ["identity", "about", "photos", "location"];

export default function OnboardingScreen({ profile, onFinish }: { profile: MyProfile | null; onFinish: () => void }) {
  const { signOut } = useAuth();
  const [step, setStep] = useState<Step>(profile ? "photos" : "identity");
  const [firstName, setFirstName] = useState(profile?.firstName ?? "");
  const [birth, setBirth] = useState<BirthdateParts>(
    profile ? splitBirthdate(profile.birthdate) : { day: "", month: "", year: "" }
  );
  const [gender, setGender] = useState<Gender | null>(profile?.gender ?? null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>(profile?.preferences.interestedIn ?? []);
  const [bio, setBio] = useState(profile?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(profile?.jobTitle ?? "");
  const [city, setCity] = useState(profile?.city ?? "");
  const [interestIds, setInterestIds] = useState<number[]>(profile?.interests.map((i) => i.id) ?? []);
  const [errors, setErrors] = useState<Record<string, string | null>>({});
  const [locating, setLocating] = useState(false);

  const save = useMutation({
    mutationFn: async () => {
      const birthdate = parseBirthdate(birth).iso as string;
      await saveProfile({ firstName, birthdate, gender: gender as Gender, bio, jobTitle, city, interestIds });
      return savePreferences({ interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 50 });
    },
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.myProfile, saved);
      setStep("photos");
    },
    onError: (err: Error) => setErrors({ form: err.message })
  });

  const photos = profile?.photos ?? [];

  function nextFromIdentity() {
    const nameError = validateFirstName(firstName);
    const birthResult = parseBirthdate(birth);
    const next = {
      firstName: nameError,
      birth: birthResult.error ?? null,
      gender: gender ? null : "Choisissez une option.",
      interestedIn: interestedIn.length ? null : "Choisissez au moins une option."
    };
    setErrors(next);
    if (!Object.values(next).some(Boolean)) {
      setStep("about");
    }
  }

  async function useMyLocation() {
    setLocating(true);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        showToast("Sans localisation, les distances ne seront pas affichées. Vous pourrez l'activer plus tard.", "info");
        return;
      }
      // Low accuracy is enough: the server rounds coordinates to ~1 km anyway.
      const pos = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
      const saved = await saveLocation({ latitude: pos.coords.latitude, longitude: pos.coords.longitude });
      queryClient.setQueryData(queryKeys.myProfile, saved);
      finish();
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Localisation indisponible.", "danger");
    } finally {
      setLocating(false);
    }
  }

  function finish() {
    void queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
    onFinish();
  }

  const index = STEPS.indexOf(step);
  return (
    <Screen
      footer={
        <View style={styles.footer}>
          {step === "identity" ? <Button label="Continuer" onPress={nextFromIdentity} testID="onboarding-next" /> : null}
          {step === "about" ? (
            <>
              <Button
                label="Enregistrer et continuer"
                loading={save.isPending}
                onPress={() => save.mutate()}
                testID="onboarding-save"
              />
              <Button label="Retour" onPress={() => setStep("identity")} variant="ghost" />
            </>
          ) : null}
          {step === "photos" ? (
            <Button
              disabled={photos.length === 0}
              label={photos.length === 0 ? "Ajoutez au moins une photo" : "Continuer"}
              onPress={() => setStep("location")}
              testID="onboarding-photos-next"
            />
          ) : null}
          {step === "location" ? (
            <>
              <Button
                icon="navigate"
                label="Utiliser ma position approximative"
                loading={locating}
                onPress={useMyLocation}
                testID="onboarding-locate"
              />
              <Button label="Plus tard" onPress={finish} testID="onboarding-skip-location" variant="ghost" />
            </>
          ) : null}
        </View>
      }
      scroll
      testID="onboarding-screen"
    >
      <View style={styles.progress}>
        {STEPS.map((s, i) => (
          <View key={s} style={[styles.dot, i <= index ? styles.dotActive : null]} />
        ))}
      </View>

      {step === "identity" ? (
        <>
          <Text variant="title">Faisons connaissance</Text>
          <Text tone="muted">Ces informations composent votre profil. Vous pourrez les modifier à tout moment.</Text>
          <Input
            autoCapitalize="words"
            error={errors.firstName}
            label="Prénom"
            maxLength={40}
            onChangeText={setFirstName}
            testID="onboarding-firstname"
            value={firstName}
          />
          <BirthdateInput error={errors.birth} onChange={setBirth} value={birth} />
          <GenderSelect label="Je suis" labels={genderLabels} onChange={setGender} testIDPrefix="gender" value={gender} />
          {errors.gender ? (
            <Text tone="danger" variant="caption">
              {errors.gender}
            </Text>
          ) : null}
          <GenderMultiSelect
            label="Je souhaite rencontrer"
            labels={interestedInLabels}
            onChange={setInterestedIn}
            testIDPrefix="interested"
            value={interestedIn}
          />
          {errors.interestedIn ? (
            <Text tone="danger" variant="caption">
              {errors.interestedIn}
            </Text>
          ) : null}
        </>
      ) : null}

      {step === "about" ? (
        <>
          <Text variant="title">Parlez un peu de vous</Text>
          {errors.form ? <Notice message={errors.form} tone="danger" /> : null}
          <Input
            hint={`${bio.length}/500`}
            label="Bio"
            maxLength={500}
            multiline
            onChangeText={setBio}
            placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
            testID="onboarding-bio"
            value={bio}
          />
          <Input label="Métier (facultatif)" maxLength={80} onChangeText={setJobTitle} value={jobTitle} />
          <Input
            label="Ville ou quartier (facultatif)"
            maxLength={80}
            onChangeText={setCity}
            testID="onboarding-city"
            value={city}
          />
          <Text variant="heading">Centres d’intérêt</Text>
          <InterestPicker onChange={setInterestIds} value={interestIds} />
        </>
      ) : null}

      {step === "photos" ? (
        <>
          <Text variant="title">Vos photos</Text>
          <Text tone="muted">
            Ajoutez de 1 à 6 photos. La première est votre photo principale. Les métadonnées (dont la position GPS) sont
            supprimées automatiquement.
          </Text>
          <PhotoGrid photos={photos} />
        </>
      ) : null}

      {step === "location" ? (
        <>
          <Text variant="title">Des rencontres près de vous</Text>
          <View style={styles.privacy}>
            <Text tone="muted">
              Votre position sert uniquement à calculer des distances approximatives. Elle est arrondie à environ 1 km et n’est
              jamais montrée aux autres membres : ils voient seulement « À 5 km ».
            </Text>
          </View>
        </>
      ) : null}

      <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: spacing.xs },
  dot: { flex: 1, height: 4, borderRadius: 2, backgroundColor: colors.surfaceSubtle },
  dotActive: { backgroundColor: colors.primary },
  footer: { width: "100%", maxWidth: 560, gap: spacing.xs },
  privacy: {
    backgroundColor: colors.sageSoft,
    borderRadius: radii.md,
    padding: spacing.lg
  }
});
