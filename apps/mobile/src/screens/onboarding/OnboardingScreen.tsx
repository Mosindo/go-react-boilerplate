import React, { useMemo, useState } from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/profile";
import type { Gender, MissingField, MyProfile } from "../../api/types";
import { InterestPicker } from "../../components/InterestPicker";
import { PhotoManager } from "../../components/PhotoManager";
import { useAuth } from "../../state/auth";
import { useSetMyProfile } from "../../state/queries";
import { Button, ChoiceList, Screen, Text, TextField, colors, radii, spacing } from "../../ui";
import { genderLabels, interestedInLabels } from "../../utils/format";
import { locate } from "../../utils/media";
import { isValidFirstName, isoToFrench, maskBirthdate, parseBirthdate } from "../../utils/validation";

type Step = "name" | "birthdate" | "gender" | "interestedIn" | "photos" | "about" | "location";

const steps: Step[] = ["name", "birthdate", "gender", "interestedIn", "photos", "about", "location"];
const requiredFor: Partial<Record<Step, MissingField>> = {
  name: "firstName",
  birthdate: "birthdate",
  gender: "gender",
  interestedIn: "interestedIn",
  photos: "photos",
  location: "location"
};

const genderOptions = (Object.keys(genderLabels) as Gender[]).map((value) => ({ value, label: genderLabels[value] }));
const interestedOptions = (Object.keys(interestedInLabels) as Gender[]).map((value) => ({ value, label: interestedInLabels[value] }));

function firstStep(profile: MyProfile): number {
  const index = steps.findIndex((step) => {
    const field = requiredFor[step];
    return field ? profile.missing.includes(field) : false;
  });
  return index === -1 ? steps.length - 1 : index;
}

export default function OnboardingScreen({ profile }: { profile: MyProfile }) {
  const setProfile = useSetMyProfile();
  const { signOut } = useAuth();
  const [index, setIndex] = useState(() => firstStep(profile));
  const [firstName, setFirstName] = useState(profile.firstName);
  const [birthdate, setBirthdate] = useState(isoToFrench(profile.birthdate));
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [interestedIn, setInterestedIn] = useState<Gender[]>(profile.preferences.interestedIn);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [interestIds, setInterestIds] = useState<number[]>(profile.interests.map((i) => i.id));
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const step = steps[index];
  const parsedBirthdate = useMemo(() => parseBirthdate(birthdate), [birthdate]);

  const save = async (task: () => Promise<MyProfile>) => {
    setBusy(true);
    setError(null);
    try {
      const updated = await task();
      setProfile(updated);
      if (index < steps.length - 1) setIndex(index + 1);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const next = () => {
    switch (step) {
      case "name":
        if (!isValidFirstName(firstName)) return setError("Indiquez votre prénom (lettres uniquement).");
        return save(() => profileApi.update({ firstName: firstName.trim() }));
      case "birthdate":
        if (!parsedBirthdate.ok) return setError(parsedBirthdate.error);
        return save(() => profileApi.update({ birthdate: parsedBirthdate.iso }));
      case "gender":
        if (!gender) return setError("Choisissez une option.");
        return save(() => profileApi.update({ gender }));
      case "interestedIn":
        if (interestedIn.length === 0) return setError("Choisissez au moins une option.");
        return save(() => profileApi.updatePreferences({ ...profile.preferences, interestedIn }));
      case "photos":
        if (profile.photos.length === 0) return setError("Ajoutez au moins une photo.");
        setError(null);
        return setIndex(index + 1);
      case "about":
        return save(() => profileApi.update({ bio, jobTitle, city, interestIds }));
      case "location":
        return (async () => {
          setBusy(true);
          setError(null);
          const position = await locate();
          if ("error" in position) {
            setError(position.error);
            setBusy(false);
            return;
          }
          await save(() => profileApi.updateLocation(position.latitude, position.longitude));
        })();
    }
  };

  const toggleInterested = (value: Gender) =>
    setInterestedIn((current) => (current.includes(value) ? current.filter((v) => v !== value) : [...current, value]));

  return (
    <Screen
      scroll
      testID={`onboarding-step-${step}`}
      footer={
        <View style={styles.footer}>
          {error ? (
            <Text tone="danger" accessibilityLiveRegion="polite" testID="onboarding-error">
              {error}
            </Text>
          ) : null}
          <Button
            label={step === "location" ? "Partager ma position approximative" : step === "about" ? "Enregistrer et continuer" : "Continuer"}
            onPress={next}
            loading={busy}
            testID="onboarding-next"
          />
          <View style={styles.secondaryRow}>
            {index > 0 ? <Button label="Retour" variant="ghost" compact onPress={() => setIndex(index - 1)} /> : <View />}
            {index === 0 ? <Button label="Se déconnecter" variant="ghost" compact onPress={() => void signOut()} /> : null}
          </View>
        </View>
      }
    >
      <View style={styles.progressTrack} accessibilityLabel={`Étape ${index + 1} sur ${steps.length}`}>
        <View style={[styles.progressFill, { width: `${((index + 1) / steps.length) * 100}%` }]} />
      </View>
      <View style={styles.body}>
        {step === "name" ? (
          <>
            <Text variant="title">Comment vous appelez-vous ?</Text>
            <Text tone="muted">Seul votre prénom sera affiché.</Text>
            <TextField
              label="Prénom"
              value={firstName}
              onChangeText={setFirstName}
              maxLength={40}
              autoComplete="given-name"
              testID="onboarding-firstname"
            />
          </>
        ) : null}
        {step === "birthdate" ? (
          <>
            <Text variant="title">Votre date de naissance</Text>
            <Text tone="muted">Braise est réservé aux personnes majeures. Seul votre âge sera visible, jamais votre date de naissance.</Text>
            <TextField
              label="Date de naissance"
              placeholder="JJ/MM/AAAA"
              value={birthdate}
              onChangeText={(v) => setBirthdate(maskBirthdate(v))}
              keyboardType="number-pad"
              maxLength={10}
              testID="onboarding-birthdate"
              hint={parsedBirthdate.ok ? `Vous avez ${parsedBirthdate.age} ans.` : undefined}
            />
          </>
        ) : null}
        {step === "gender" ? (
          <>
            <Text variant="title">Vous êtes…</Text>
            <ChoiceList options={genderOptions} selected={gender ? [gender] : []} onToggle={setGender} testIDPrefix="gender" />
          </>
        ) : null}
        {step === "interestedIn" ? (
          <>
            <Text variant="title">Vous souhaitez rencontrer…</Text>
            <Text tone="muted">Plusieurs choix possibles. Modifiable à tout moment.</Text>
            <ChoiceList options={interestedOptions} selected={interestedIn} onToggle={toggleInterested} multiple testIDPrefix="interested" />
          </>
        ) : null}
        {step === "photos" ? (
          <>
            <Text variant="title">Vos photos</Text>
            <Text tone="muted">Ajoutez au moins une photo où l’on voit bien votre visage. La première est votre photo principale.</Text>
            <PhotoManager photos={profile.photos} />
          </>
        ) : null}
        {step === "about" ? (
          <>
            <Text variant="title">Parlez un peu de vous</Text>
            <Text tone="muted">Facultatif, mais un profil complet attire des conversations plus sincères.</Text>
            <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter testID="onboarding-bio" />
            <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
            <TextField label="Ville ou quartier (affiché tel quel)" value={city} onChangeText={setCity} maxLength={60} />
            <Text variant="heading">Centres d’intérêt</Text>
            <InterestPicker selected={interestIds} onChange={setInterestIds} />
          </>
        ) : null}
        {step === "location" ? (
          <>
            <View style={styles.locationIcon}>
              <Ionicons name="navigate-outline" size={36} color={colors.primary} />
            </View>
            <Text variant="title">Qui est près de vous ?</Text>
            <Text tone="muted">
              Votre position sert uniquement à calculer des distances. Elle est arrondie à environ 1 km avant d’être enregistrée et les autres membres
              ne voient qu’une distance approximative, jamais votre position.
            </Text>
          </>
        ) : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  progressTrack: { height: 4, borderRadius: 2, backgroundColor: colors.surfaceMuted, marginTop: spacing.md, overflow: "hidden" },
  progressFill: { height: 4, backgroundColor: colors.primary, borderRadius: 2 },
  body: { gap: spacing.md, paddingTop: spacing.xl, paddingBottom: spacing.lg },
  footer: { gap: spacing.xs },
  secondaryRow: { flexDirection: "row", justifyContent: "space-between" },
  locationIcon: {
    width: 76,
    height: 76,
    borderRadius: radii.pill,
    backgroundColor: colors.primarySoft,
    alignItems: "center",
    justifyContent: "center"
  }
});
