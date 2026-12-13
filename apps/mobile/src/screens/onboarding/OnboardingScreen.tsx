import { useQuery, useQueryClient } from "@tanstack/react-query";
import React, { useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, OwnProfile, RelationshipGoal } from "../../api/types";
import { InterestPicker } from "../../components/InterestPicker";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useAuth } from "../../hooks/useAuth";
import { keys } from "../../hooks/queryClient";
import { useInterests } from "../../hooks/queries";
import { useTheme } from "../../theme";
import { Button, Chip, IconButton, LoadingState, ProgressBar, Screen, Text, TextField, showToast } from "../../ui";
import { genderLabels, goalLabels, interestedInLabels } from "../../utils/format";
import { getApproximateLocation } from "../../utils/location";
import { firstNameProblem, parseBirthdate, splitIsoDate } from "../../utils/validation";

const STEPS = 5;
const genders: Gender[] = ["woman", "man", "nonbinary"];
const goals: RelationshipGoal[] = ["serious", "casual", "friendship", "unsure"];

function defaultInterestedIn(gender: Gender): Gender[] {
  if (gender === "woman") return ["man"];
  if (gender === "man") return ["woman"];
  return ["woman", "man", "nonbinary"];
}

export default function OnboardingScreen() {
  const { me, refreshMe, signOut } = useAuth();
  const { spacing } = useTheme();
  const client = useQueryClient();
  const interests = useInterests();

  const existing = useQuery({ queryKey: keys.profile, queryFn: profileApi.getOwn, enabled: !!me?.hasProfile });
  const profile = existing.data;
  const hydrated = useRef(false);

  const [step, setStep] = useState(0);
  const [firstName, setFirstName] = useState("");
  const [day, setDay] = useState("");
  const [month, setMonth] = useState("");
  const [year, setYear] = useState("");
  const [gender, setGender] = useState<Gender | null>(null);
  const [interestedIn, setInterestedIn] = useState<Gender[]>([]);
  const [goal, setGoal] = useState<RelationshipGoal>("unsure");
  const [bio, setBio] = useState("");
  const [jobTitle, setJobTitle] = useState("");
  const [selectedInterests, setSelectedInterests] = useState<string[]>([]);
  const [city, setCity] = useState("");
  const [hasLocation, setHasLocation] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  // Resume an interrupted onboarding from the saved profile.
  useEffect(() => {
    if (!profile || hydrated.current) return;
    hydrated.current = true;
    const parts = splitIsoDate(profile.birthdate);
    setFirstName(profile.firstName);
    setDay(parts.day);
    setMonth(parts.month);
    setYear(parts.year);
    setGender(profile.gender);
    setInterestedIn(profile.preferences.interestedIn);
    setGoal(profile.relationshipGoal);
    setBio(profile.bio);
    setJobTitle(profile.jobTitle);
    setSelectedInterests(profile.interests.map((i) => i.slug));
    setCity(profile.city);
    setHasLocation(profile.hasLocation);
    setStep(2);
  }, [profile]);

  if (me?.hasProfile && existing.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }

  const setProfile = (p: OwnProfile) => client.setQueryData(keys.profile, p);

  const profileInput = () => {
    const birth = parseBirthdate(day, month, year);
    return {
      firstName: firstName.trim(),
      birthdate: birth.ok ? birth.iso : "",
      gender: gender ?? "woman",
      bio,
      jobTitle,
      relationshipGoal: goal,
      city
    };
  };

  const save = async (action: () => Promise<void>) => {
    setSaving(true);
    setError(null);
    try {
      await action();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  const next = async () => {
    setError(null);
    if (step === 0) {
      const nameProblem = firstNameProblem(firstName);
      const birth = parseBirthdate(day, month, year);
      if (nameProblem) return setError(nameProblem);
      if (!birth.ok) return setError(birth.error);
      return setStep(1);
    }
    if (step === 1) {
      if (!gender) return setError("Choisissez votre genre.");
      if (interestedIn.length === 0) return setError("Choisissez qui vous souhaitez rencontrer.");
      return save(async () => {
        const birth = parseBirthdate(day, month, year);
        const age = birth.ok ? birth.age : 25;
        await profileApi.upsert(profileInput());
        setProfile(
          await profileApi.updatePreferences({
            interestedIn,
            ageMin: Math.max(18, age - 8),
            ageMax: Math.min(99, age + 8),
            maxDistanceKm: 50
          })
        );
        await refreshMe();
        setStep(2);
      });
    }
    if (step === 2) {
      const photos = client.getQueryData<OwnProfile>(keys.profile)?.photos ?? [];
      if (photos.length === 0) return setError("Ajoutez au moins une photo de vous.");
      return setStep(3);
    }
    if (step === 3) {
      return save(async () => {
        await profileApi.upsert(profileInput());
        setProfile(await profileApi.updateInterests(selectedInterests));
        setStep(4);
      });
    }
    return save(async () => {
      setProfile(await profileApi.upsert(profileInput()));
      const updated = await refreshMe();
      if (!updated?.profileComplete) {
        setError("Ajoutez au moins une photo pour terminer.");
        setStep(2);
        return;
      }
      showToast(`Bienvenue ${firstName.trim()} !`, "success");
    });
  };

  const useLocation = async () => {
    setSaving(true);
    const result = await getApproximateLocation();
    try {
      if (result.kind === "ok") {
        const updated = await profileApi.updateLocation(result.latitude, result.longitude, result.city);
        setProfile(updated);
        setHasLocation(true);
        if (result.city) setCity(result.city);
        showToast("Position approximative enregistrée.", "success");
      } else if (result.kind === "denied") {
        showToast("Localisation refusée. Vous pourrez l'activer plus tard.", "error");
      } else {
        showToast("Position indisponible pour le moment.", "error");
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setSaving(false);
    }
  };

  const toggleInterestedIn = (g: Gender) =>
    setInterestedIn((current) => (current.includes(g) ? current.filter((x) => x !== g) : [...current, g]));

  const currentPhotos = profile?.photos ?? [];

  return (
    <Screen
      scroll
      keyboard
      testID="onboarding-screen"
      footer={
        <View style={{ gap: spacing.xs }}>
          {error ? (
            <Text tone="danger" align="center" accessibilityLiveRegion="polite" testID="onboarding-error">
              {error}
            </Text>
          ) : null}
          <Button
            label={step === STEPS - 1 ? "Commencer les rencontres" : "Continuer"}
            onPress={next}
            loading={saving}
            size="lg"
            testID="onboarding-next"
          />
        </View>
      }
    >
      <View style={styles.header}>
        {step > 0 ? (
          <IconButton icon="chevron-back" label="Étape précédente" onPress={() => setStep((s) => Math.max(0, s - 1))} />
        ) : (
          <IconButton icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} />
        )}
        <View style={styles.progress}>
          <ProgressBar value={(step + 1) / STEPS} />
        </View>
        <Text variant="caption" tone="muted">
          {step + 1}/{STEPS}
        </Text>
      </View>

      {step === 0 ? (
        <View style={styles.section}>
          <Text variant="title">Faisons connaissance</Text>
          <Text tone="muted">Votre prénom et votre âge seront visibles. Votre date de naissance, elle, reste privée.</Text>
          <TextField
            label="Prénom"
            value={firstName}
            onChangeText={setFirstName}
            autoComplete="given-name"
            maxLength={40}
            testID="onboarding-firstname"
          />
          <Text variant="label" weight="semibold">
            Date de naissance
          </Text>
          <View style={styles.dateRow}>
            <View style={styles.dateSmall}>
              <TextField
                placeholder="JJ"
                value={day}
                onChangeText={(v) => setDay(v.replace(/\D/g, "").slice(0, 2))}
                keyboardType="number-pad"
                accessibilityLabel="Jour de naissance"
                testID="onboarding-day"
              />
            </View>
            <View style={styles.dateSmall}>
              <TextField
                placeholder="MM"
                value={month}
                onChangeText={(v) => setMonth(v.replace(/\D/g, "").slice(0, 2))}
                keyboardType="number-pad"
                accessibilityLabel="Mois de naissance"
                testID="onboarding-month"
              />
            </View>
            <View style={styles.dateLarge}>
              <TextField
                placeholder="AAAA"
                value={year}
                onChangeText={(v) => setYear(v.replace(/\D/g, "").slice(0, 4))}
                keyboardType="number-pad"
                accessibilityLabel="Année de naissance"
                testID="onboarding-year"
              />
            </View>
          </View>
          <Text variant="caption" tone="muted">
            Meetsme est réservé aux personnes majeures.
          </Text>
        </View>
      ) : null}

      {step === 1 ? (
        <View style={styles.section}>
          <Text variant="title">Vous et vos envies</Text>
          <Text variant="label" weight="semibold">
            Je suis
          </Text>
          <View style={styles.chips}>
            {genders.map((g) => (
              <Chip
                key={g}
                label={genderLabels[g]}
                selected={gender === g}
                onPress={() => {
                  setGender(g);
                  if (interestedIn.length === 0) setInterestedIn(defaultInterestedIn(g));
                }}
                testID={`gender-${g}`}
              />
            ))}
          </View>
          <Text variant="label" weight="semibold">
            Je souhaite rencontrer
          </Text>
          <View style={styles.chips}>
            {genders.map((g) => (
              <Chip
                key={g}
                label={interestedInLabels[g]}
                selected={interestedIn.includes(g)}
                onPress={() => toggleInterestedIn(g)}
                testID={`interested-${g}`}
              />
            ))}
          </View>
          <Text variant="label" weight="semibold">
            Je cherche
          </Text>
          <View style={styles.chips}>
            {goals.map((g) => (
              <Chip key={g} label={goalLabels[g]} selected={goal === g} onPress={() => setGoal(g)} testID={`goal-${g}`} />
            ))}
          </View>
        </View>
      ) : null}

      {step === 2 ? (
        <View style={styles.section}>
          <Text variant="title">Vos photos</Text>
          <Text tone="muted">Ajoutez au moins une photo où l’on voit bien votre visage. La première sera votre photo principale.</Text>
          <PhotoGrid photos={currentPhotos} />
          <Text variant="caption" tone="muted">
            Les métadonnées (dont la position GPS) sont supprimées de vos photos à l’envoi.
          </Text>
        </View>
      ) : null}

      {step === 3 ? (
        <View style={styles.section}>
          <Text variant="title">Ce qui vous anime</Text>
          <TextField
            label="Quelques mots sur vous"
            value={bio}
            onChangeText={setBio}
            multiline
            maxLength={500}
            counter
            placeholder="Ce qui vous fait rire, vos week-ends idéaux…"
            testID="onboarding-bio"
          />
          <TextField label="Métier (facultatif)" value={jobTitle} onChangeText={setJobTitle} maxLength={80} />
          <Text variant="label" weight="semibold">
            Centres d’intérêt
          </Text>
          {interests.data ? (
            <InterestPicker catalog={interests.data} selected={selectedInterests} onChange={setSelectedInterests} />
          ) : (
            <LoadingState />
          )}
        </View>
      ) : null}

      {step === 4 ? (
        <View style={styles.section}>
          <Text variant="title">Près de chez vous</Text>
          <Text tone="muted">
            Nous utilisons une position approximative (à environ 1 km près) pour vous proposer des personnes proches. Les autres membres
            voient seulement une distance arrondie, jamais votre position.
          </Text>
          <Button
            label={hasLocation ? "Position enregistrée ✓" : "Utiliser ma position"}
            icon="location-outline"
            variant={hasLocation ? "secondary" : "accent"}
            onPress={useLocation}
            loading={saving}
            testID="onboarding-location"
          />
          <TextField
            label="Ville affichée (facultatif)"
            value={city}
            onChangeText={setCity}
            maxLength={80}
            placeholder="Ex. Lyon"
            testID="onboarding-city"
          />
          <Text variant="caption" tone="muted">
            Sans position, nous vous montrerons des profils sans filtre de distance.
          </Text>
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 8 },
  progress: { flex: 1 },
  section: { gap: 14, paddingTop: 12 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  dateRow: { flexDirection: "row", gap: 10 },
  dateSmall: { flex: 1 },
  dateLarge: { flex: 1.6 }
});
