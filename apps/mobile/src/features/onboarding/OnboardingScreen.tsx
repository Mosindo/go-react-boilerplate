import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import type { Gender, LookingFor, MyProfile } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { keys, useInterests, usePhotos, useSaveProfile } from "../../hooks/queries";
import { radii, spacing, useTheme } from "../../theme";
import { Button, IconButton, Screen, Text, TextField, showToast } from "../../ui";
import { firstNameError, parseBirthDate, splitIsoDate, type BirthDateParts } from "../../utils/validation";
import { shareApproximateLocation } from "../profile/location";
import { PhotoGrid } from "../profile/PhotoGrid";
import { BirthDateField, GenderPicker, InterestedInPicker, InterestPicker, LookingForPicker } from "../profile/ProfileFields";

const STEPS = ["identity", "gender", "about", "interests", "location", "photos"] as const;

export function OnboardingScreen({ existing }: { existing: MyProfile | null }) {
  const { colors } = useTheme();
  const client = useQueryClient();
  const { signOut } = useAuth();
  const save = useSaveProfile();
  const interests = useInterests();
  const photos = usePhotos();

  const [step, setStep] = useState(existing ? 4 : 0);
  const [firstName, setFirstName] = useState(existing?.firstName ?? "");
  const [birth, setBirth] = useState<BirthDateParts>(
    existing ? splitIsoDate(existing.birthDate) : { day: "", month: "", year: "" }
  );
  const [gender, setGender] = useState<Gender | null>(existing?.gender ?? null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>(existing?.interestedIn ?? []);
  const [lookingFor, setLookingFor] = useState<LookingFor>(existing?.lookingFor ?? "unsure");
  const [bio, setBio] = useState(existing?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(existing?.jobTitle ?? "");
  const [city, setCity] = useState(existing?.city ?? "");
  const [selectedInterests, setSelectedInterests] = useState<string[]>(existing?.interests.map((i) => i.slug) ?? []);
  const [error, setError] = useState<string | null>(null);
  const [locating, setLocating] = useState(false);

  const current = STEPS[step];

  const validate = (): string | null => {
    switch (current) {
      case "identity":
        return firstNameError(firstName) ?? parseBirthDate(birth).error ?? null;
      case "gender":
        if (!gender) {
          return "Choisissez votre genre.";
        }
        return interestedIn.length === 0 ? "Indiquez qui vous souhaitez rencontrer." : null;
      default:
        return null;
    }
  };

  const next = async () => {
    const problem = validate();
    setError(problem);
    if (problem) {
      return;
    }
    if (current === "interests") {
      const birthDate = parseBirthDate(birth).iso;
      if (!birthDate || !gender) {
        setStep(0);
        return;
      }
      try {
        await save.mutateAsync({
          firstName: firstName.trim(),
          birthDate,
          gender,
          bio,
          jobTitle,
          city,
          lookingFor,
          interestedIn,
          ageMin: existing?.ageMin ?? 18,
          ageMax: existing?.ageMax ?? 99,
          maxDistanceKm: existing?.maxDistanceKm ?? 50,
          interests: selectedInterests
        });
      } catch (e) {
        setError(errorMessage(e));
        return;
      }
    }
    setStep((s) => Math.min(s + 1, STEPS.length - 1));
  };

  const back = () => {
    setError(null);
    setStep((s) => Math.max(0, s - 1));
  };

  const locate = async () => {
    setLocating(true);
    setError(null);
    try {
      await shareApproximateLocation();
      showToast("Position approximative enregistrée.", "success");
      setStep(5);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLocating(false);
    }
  };

  const finish = async () => {
    if ((photos.data?.length ?? 0) === 0) {
      setError("Ajoutez au moins une photo pour continuer.");
      return;
    }
    await client.invalidateQueries({ queryKey: keys.myProfile });
  };

  const titles: Record<(typeof STEPS)[number], { title: string; subtitle: string }> = {
    identity: { title: "Faisons connaissance", subtitle: "Votre prénom et votre âge apparaîtront sur votre profil." },
    gender: { title: "Vous et vos envies", subtitle: "Vous pourrez modifier ces choix à tout moment." },
    about: { title: "Parlez de vous", subtitle: "Tout est facultatif, mais un profil complet attire plus de matchs." },
    interests: { title: "Vos centres d'intérêt", subtitle: "Ils aident à trouver des personnes qui vous ressemblent." },
    location: {
      title: "Trouver des personnes proches",
      subtitle: "Nous utilisons une position approximative (à 1 km près). Votre position exacte n'est jamais partagée."
    },
    photos: {
      title: "Ajoutez vos photos",
      subtitle: "Une photo au minimum, six au maximum. La première est votre photo principale."
    }
  };

  return (
    <Screen scroll keyboard edges={["top", "bottom", "left", "right"]}>
      <View style={styles.top}>
        {step > 0 && step !== 4 ? (
          <IconButton icon="chevron-back" label="Étape précédente" onPress={back} size={40} />
        ) : (
          <IconButton icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} size={40} />
        )}
        <View style={styles.progress} accessibilityLabel={`Étape ${step + 1} sur ${STEPS.length}`}>
          {STEPS.map((s, i) => (
            <View key={s} style={[styles.bar, { backgroundColor: i <= step ? colors.primary : colors.surfaceRaised }]} />
          ))}
        </View>
      </View>

      <View style={styles.intro}>
        <Text variant="title" accessibilityRole="header">
          {titles[current].title}
        </Text>
        <Text tone="muted">{titles[current].subtitle}</Text>
      </View>

      <View style={styles.body}>
        {current === "identity" ? (
          <>
            <TextField
              testID="onboarding-firstname"
              label="Prénom"
              value={firstName}
              onChangeText={setFirstName}
              autoComplete="given-name"
              textContentType="givenName"
              maxLength={40}
            />
            <BirthDateField value={birth} onChange={setBirth} />
          </>
        ) : null}

        {current === "gender" ? (
          <>
            <Text variant="heading">Je suis</Text>
            <GenderPicker value={gender} onChange={setGender} />
            <Text variant="heading">Je souhaite rencontrer</Text>
            <InterestedInPicker value={interestedIn} onChange={setInterestedIn} />
          </>
        ) : null}

        {current === "about" ? (
          <>
            <Text variant="heading">Je cherche</Text>
            <LookingForPicker value={lookingFor} onChange={setLookingFor} />
            <TextField
              testID="onboarding-bio"
              label="Bio"
              value={bio}
              onChangeText={setBio}
              multiline
              maxLength={500}
              counter
              placeholder="Ce qui vous fait vibrer, votre dimanche idéal…"
            />
            <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
            <TextField
              label="Ville ou quartier"
              value={city}
              onChangeText={setCity}
              maxLength={60}
              hint="Affiché tel quel sur votre profil."
            />
          </>
        ) : null}

        {current === "interests" ? (
          interests.data ? (
            <InterestPicker interests={interests.data} selected={selectedInterests} onChange={setSelectedInterests} />
          ) : (
            <Text tone="muted">Chargement des centres d’intérêt…</Text>
          )
        ) : null}

        {current === "location" ? (
          <View style={[styles.card, { backgroundColor: colors.surface, borderColor: colors.border }]}>
            <Text>📍 Distance affichée, jamais d’adresse.</Text>
            <Text>🔒 Position arrondie à environ 1 km avant d’être enregistrée.</Text>
            <Text>⏸️ Vous pouvez la retirer à tout moment dans les réglages.</Text>
          </View>
        ) : null}

        {current === "photos" ? <PhotoGrid syncProfile={false} onChanged={() => setError(null)} /> : null}
      </View>

      {error ? (
        <Text tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : null}

      <View style={styles.actions}>
        {current === "location" ? (
          <>
            <Button testID="onboarding-locate" label="Utiliser ma position" icon="navigate" onPress={locate} loading={locating} />
            <Button testID="onboarding-skip-location" label="Plus tard" variant="ghost" onPress={() => setStep(5)} />
          </>
        ) : current === "photos" ? (
          <Button
            testID="onboarding-finish"
            label="Découvrir des profils"
            onPress={finish}
            disabled={(photos.data?.length ?? 0) === 0}
          />
        ) : (
          <Button testID="onboarding-next" label="Continuer" onPress={next} loading={save.isPending} />
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  top: { flexDirection: "row", alignItems: "center", gap: spacing.md },
  progress: { flex: 1, flexDirection: "row", gap: 6 },
  bar: { flex: 1, height: 4, borderRadius: 2 },
  intro: { gap: spacing.xs },
  body: { gap: spacing.md },
  card: { borderWidth: 1, borderRadius: radii.lg, padding: spacing.lg, gap: spacing.sm },
  actions: { gap: spacing.xs, marginTop: spacing.sm }
});
