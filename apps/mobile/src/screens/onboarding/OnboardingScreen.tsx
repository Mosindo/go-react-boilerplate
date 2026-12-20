import React, { useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { savePreferences, saveProfile } from "../../api/profile";
import type { Preferences } from "../../api/types";
import { PhotoManager } from "../../components/PhotoManager";
import {
  DEFAULT_PREFERENCES,
  PreferencesFields,
  validatePreferences
} from "../../components/PreferencesFields";
import {
  AboutFields,
  BasicsFields,
  draftFromProfile,
  draftToInput,
  validateAbout,
  validateBasics,
  type DraftErrors,
  type ProfileDraft
} from "../../components/ProfileFields";
import { queryKeys } from "../../hooks/queryClient";
import { useOwnProfile, usePreferences } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import { useLocationActions } from "../../hooks/useLocationActions";
import { useTheme } from "../../theme";
import { Button, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { translateFieldErrors } from "../../utils/validation";

const STEPS = [
  { title: "Faisons connaissance", subtitle: "Ces informations apparaissent sur votre profil." },
  { title: "Qui aimeriez-vous rencontrer ?", subtitle: "Vous pourrez changer d'avis à tout moment." },
  { title: "Vos photos", subtitle: "Ajoutez au moins une photo où l'on voit bien votre visage." },
  { title: "Un peu plus sur vous", subtitle: "Tout est facultatif, mais un profil complet inspire confiance." },
  { title: "Les personnes autour de vous", subtitle: "Partagez une position approximative pour voir les distances." }
] as const;

type Props = { onFinished: () => void };

export default function OnboardingScreen({ onFinished }: Props) {
  const theme = useTheme();
  const client = useQueryClient();
  const { signOut } = useAuth();
  const profileQuery = useOwnProfile();
  const preferencesQuery = usePreferences();
  const location = useLocationActions();
  const initialized = useRef(false);

  const [step, setStep] = useState(0);
  const [draft, setDraft] = useState<ProfileDraft>(draftFromProfile(null));
  const [errors, setErrors] = useState<DraftErrors>({});
  const [preferences, setPreferences] = useState<Preferences>(DEFAULT_PREFERENCES);
  const [preferencesError, setPreferencesError] = useState<string | null>(null);

  useEffect(() => {
    if (initialized.current || profileQuery.isLoading || preferencesQuery.isLoading) return;
    if (profileQuery.isError) return;
    initialized.current = true;
    const profile = profileQuery.data ?? null;
    setDraft(draftFromProfile(profile));
    if (preferencesQuery.data) {
      setPreferences(preferencesQuery.data);
    }
    if (profile && profile.photos.length === 0) {
      setStep(2);
    }
  }, [profileQuery.isLoading, profileQuery.isError, profileQuery.data, preferencesQuery.isLoading, preferencesQuery.data]);

  const saveProfileMutation = useMutation({
    mutationFn: () => saveProfile(draftToInput(draft)),
    onSuccess: (profile) => {
      client.setQueryData(queryKeys.ownProfile, profile);
      setStep((current) => current + 1);
    },
    onError: (error) => {
      if (error instanceof ApiError && Object.keys(error.fields).length > 0) {
        setErrors(translateFieldErrors(error.fields));
      }
      showToast(errorMessage(error), "error");
    }
  });

  const savePreferencesMutation = useMutation({
    mutationFn: () => savePreferences(preferences),
    onSuccess: (saved) => {
      client.setQueryData(queryKeys.preferences, saved);
      setStep(2);
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const finish = async () => {
    await client.invalidateQueries({ queryKey: queryKeys.me });
    await client.invalidateQueries({ queryKey: queryKeys.ownProfile });
    onFinished();
  };

  if (profileQuery.isLoading || preferencesQuery.isLoading) {
    return (
      <Screen>
        <LoadingState label="Préparation de votre profil…" />
      </Screen>
    );
  }
  if (profileQuery.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profileQuery.error)} onRetry={() => void profileQuery.refetch()} />
      </Screen>
    );
  }

  const photos = profileQuery.data?.photos ?? [];

  const next = () => {
    if (step === 0) {
      const validation = validateBasics(draft);
      setErrors(validation);
      if (Object.keys(validation).length === 0) saveProfileMutation.mutate();
    } else if (step === 1) {
      const validation = validatePreferences(preferences);
      setPreferencesError(validation);
      if (!validation) savePreferencesMutation.mutate();
    } else if (step === 2) {
      if (photos.length === 0) {
        showToast("Ajoutez au moins une photo pour continuer.", "error");
        return;
      }
      setStep(3);
    } else if (step === 3) {
      const validation = { ...validateBasics(draft), ...validateAbout(draft) };
      setErrors(validation);
      if (Object.keys(validation).length === 0) saveProfileMutation.mutate();
    }
  };

  const pending = saveProfileMutation.isPending || savePreferencesMutation.isPending;
  const current = STEPS[step];

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={
        step < 4 ? (
          <View style={styles.footerRow}>
            {step > 0 ? (
              <Button label="Retour" onPress={() => setStep(step - 1)} style={styles.back} variant="ghost" />
            ) : (
              <Button label="Déconnexion" onPress={() => void signOut()} style={styles.back} variant="ghost" />
            )}
            <Button
              disabled={step === 2 && photos.length === 0}
              label="Continuer"
              loading={pending}
              onPress={next}
              style={styles.flex}
              testID="onboarding-next"
            />
          </View>
        ) : (
          <>
            <Button
              icon="location-outline"
              label="Utiliser ma position approximative"
              loading={location.share.isPending}
              onPress={() => location.share.mutate(undefined, { onSuccess: () => void finish() })}
              testID="onboarding-location"
            />
            <Button label="Plus tard" onPress={() => void finish()} testID="onboarding-finish" variant="ghost" />
          </>
        )
      }
      scroll
      testID="onboarding-screen"
    >
      <View style={styles.progress} accessibilityLabel={`Étape ${step + 1} sur ${STEPS.length}`}>
        {STEPS.map((item, index) => (
          <View
            key={item.title}
            style={[
              styles.progressItem,
              { backgroundColor: index <= step ? theme.colors.accent : theme.colors.border }
            ]}
          />
        ))}
      </View>
      <Text color="accent" variant="eyebrow">
        Étape {step + 1} sur {STEPS.length}
      </Text>
      <Text variant="title">{current.title}</Text>
      <Text color="textMuted">{current.subtitle}</Text>
      <View style={styles.body}>
        {step === 0 ? <BasicsFields draft={draft} errors={errors} onChange={setDraft} /> : null}
        {step === 1 ? (
          <PreferencesFields error={preferencesError} onChange={setPreferences} value={preferences} />
        ) : null}
        {step === 2 ? <PhotoManager photos={photos} /> : null}
        {step === 3 ? <AboutFields draft={draft} errors={errors} onChange={setDraft} /> : null}
        {step === 4 ? (
          <View style={[styles.privacy, { backgroundColor: theme.colors.surface, borderColor: theme.colors.border, borderRadius: theme.radii.lg }]}>
            <Text variant="bodyStrong">Votre vie privée d&apos;abord</Text>
            <Text color="textMuted">
              Nous arrondissons votre position à environ 1 km avant de l&apos;enregistrer. Les autres voient seulement
              une distance approximative, jamais votre adresse ni vos coordonnées. Vous pouvez la supprimer à tout
              moment dans Confidentialité.
            </Text>
          </View>
        ) : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: 6 },
  progressItem: { flex: 1, height: 4, borderRadius: 2 },
  body: { marginTop: 8 },
  footerRow: { flexDirection: "row", gap: 10, alignItems: "center" },
  back: { minWidth: 110 },
  flex: { flex: 1 },
  privacy: { padding: 18, gap: 8, borderWidth: 1 }
});
