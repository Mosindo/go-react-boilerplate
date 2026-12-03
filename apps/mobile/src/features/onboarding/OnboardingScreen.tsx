import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { Me, Preferences } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { MAX_BIO, parseBirthdate } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Button, Screen, TextField, showToast } from "../../ui";
import { BasicsForm, basicsFromIso, validateBasics, type BasicsValue } from "../profile/BasicsForm";
import { InterestPicker } from "../profile/InterestPicker";
import { PhotoManager } from "../profile/PhotoManager";
import { DEFAULT_PREFERENCES, PreferencesForm } from "../profile/PreferencesForm";
import { useLocationUpdate } from "../profile/useLocationUpdate";

const STEPS = ["Vous", "Centres d'intérêt", "Vos critères", "Localisation", "Photos"] as const;

/** Resume where the member stopped if they left the app during onboarding. */
function initialStep(me: Me): number {
  if (!me.profile) {
    return 0;
  }
  if (!me.preferences) {
    return 2;
  }
  if (!me.profile.hasLocation && me.photos.length === 0) {
    return 3;
  }
  return 4;
}

export default function OnboardingScreen({ me, onFinish }: { me: Me; onFinish: () => void }) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const { signOut } = useAuth();
  const [step, setStep] = useState(() => initialStep(me));
  const [showErrors, setShowErrors] = useState(false);
  const [basics, setBasics] = useState<BasicsValue>(() =>
    me.profile
      ? basicsFromIso(me.profile.firstName, me.profile.birthdate, me.profile.gender, me.profile.bio)
      : { firstName: "", day: "", month: "", year: "", gender: null, bio: "" }
  );
  const [interests, setInterests] = useState<string[]>(me.profile?.interests.map((i) => i.slug) ?? []);
  const [prefs, setPrefs] = useState<Preferences>(me.preferences ?? DEFAULT_PREFERENCES);

  const saveProfile = useMutation({
    mutationFn: () => {
      const birth = parseBirthdate(basics.day, basics.month, basics.year);
      if (!birth.ok || !basics.gender) {
        throw new Error("invalid");
      }
      return profileApi.updateProfile({
        firstName: basics.firstName.trim(),
        birthdate: birth.iso,
        gender: basics.gender,
        bio: basics.bio,
        interests
      });
    },
    onSuccess: (next) => {
      queryClient.setQueryData(queryKeys.me, next);
      setStep(2);
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });

  const savePrefs = useMutation({
    mutationFn: () => profileApi.updatePreferences(prefs),
    onSuccess: (next) => {
      queryClient.setQueryData(queryKeys.me, next);
      setStep(3);
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });

  const location = useLocationUpdate(() => setStep(4));

  const next = () => {
    if (step === 0) {
      setShowErrors(true);
      const errors = validateBasics(basics);
      if (!errors.firstName && !errors.birthdate && !errors.gender) {
        setShowErrors(false);
        setStep(1);
      }
      return;
    }
    if (step === 1) {
      saveProfile.mutate();
      return;
    }
    if (step === 2) {
      if (prefs.interestedIn.length === 0) {
        showToast("Choisissez qui vous souhaitez rencontrer.", "error");
        return;
      }
      savePrefs.mutate();
    }
  };

  const photos = me.photos;

  return (
    <Screen edges={["top", "bottom"]} keyboard padded scroll testID="onboarding-screen">
      <View style={styles.top}>
        <View style={styles.progress}>
          {STEPS.map((label, i) => (
            <View
              accessibilityLabel={`Étape ${i + 1} sur ${STEPS.length} : ${label}`}
              key={label}
              style={[styles.bar, { backgroundColor: i <= step ? t.colors.primary : t.colors.surfaceRaised }]}
            />
          ))}
        </View>
        <Button compact label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
      </View>

      {step === 0 ? (
        <>
          <AppText variant="display">Faisons connaissance</AppText>
          <AppText tone="muted">
            Ces informations composent votre profil. Seuls votre prénom et votre âge sont visibles.
          </AppText>
          <BasicsForm onChange={setBasics} showBio={false} showErrors={showErrors} value={basics} />
        </>
      ) : null}

      {step === 1 ? (
        <>
          <AppText variant="display">Ce qui vous anime</AppText>
          <TextField
            hint="Quelques mots sur vous, ce que vous aimez, ce que vous cherchez."
            label="Bio (facultatif)"
            maxCount={MAX_BIO}
            maxLength={MAX_BIO}
            multiline
            onChangeText={(bio) => setBasics({ ...basics, bio })}
            testID="profile-bio"
            value={basics.bio}
          />
          <AppText variant="heading">Centres d’intérêt</AppText>
          <InterestPicker onChange={setInterests} value={interests} />
        </>
      ) : null}

      {step === 2 ? (
        <>
          <AppText variant="display">Vos critères</AppText>
          <AppText tone="muted">
            Vous ne verrez que des profils compatibles, et inversement. Modifiable à tout moment.
          </AppText>
          <PreferencesForm onChange={setPrefs} value={prefs} />
        </>
      ) : null}

      {step === 3 ? (
        <>
          <AppText variant="display">Près de chez vous</AppText>
          <AppText tone="muted">
            Votre position sert uniquement à calculer une distance approximative. Elle est arrondie à environ 1 km et
            n’est jamais montrée aux autres membres.
          </AppText>
          <Button
            icon="navigate"
            label="Utiliser ma position"
            loading={location.isPending}
            onPress={() => location.mutate()}
            testID="location-allow"
          />
          <Button label="Plus tard" onPress={() => setStep(4)} testID="location-skip" variant="ghost" />
        </>
      ) : null}

      {step === 4 ? (
        <>
          <AppText variant="display">Vos photos</AppText>
          <AppText tone="muted">Ajoutez de 1 à 6 photos. La première est votre photo principale.</AppText>
          <PhotoManager photos={photos} />
          <AppText tone="subtle" variant="caption">
            Les métadonnées (dont la position GPS) sont supprimées de vos photos avant leur enregistrement.
          </AppText>
          {photos.length > 0 ? (
            <Button label="Commencer à découvrir" onPress={onFinish} testID="onboarding-finish" />
          ) : null}
        </>
      ) : null}

      {step <= 2 ? (
        <View style={styles.footer}>
          {step > 0 ? <Button label="Retour" onPress={() => setStep(step - 1)} variant="secondary" /> : <View />}
          <Button
            label="Continuer"
            loading={saveProfile.isPending || savePrefs.isPending}
            onPress={next}
            style={styles.grow}
            testID="onboarding-next"
          />
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  top: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 12 },
  progress: { flexDirection: "row", gap: 6, flex: 1 },
  bar: { flex: 1, height: 4, borderRadius: 2 },
  footer: { flexDirection: "row", gap: 12, marginTop: 8 },
  grow: { flex: 1 }
});
