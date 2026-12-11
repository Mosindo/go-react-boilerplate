import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { profileApi } from "../api/dating";
import type { MyProfile, ProfileInput } from "../api/types";
import { PhotoManager } from "../features/profile/PhotoManager";
import { PreferencesForm } from "../features/profile/PreferencesForm";
import { ProfileForm } from "../features/profile/ProfileForm";
import { useShareLocation } from "../features/location/useShareLocation";
import { useAuth } from "../hooks/useAuth";
import { queryKeys } from "../lib/queryClient";
import { FormScreen } from "../shared/layout";
import { Button, Card, Notice, Text, colors, radii, spacing } from "../shared/ui";

const STEPS = ["Vous", "À propos", "Photos", "Préférences", "Position"] as const;

function initialStep(profile: MyProfile): number {
  if (!profile.onboarding.profile) return 0;
  if (!profile.onboarding.photos) return 2;
  return 4;
}

export default function OnboardingScreen({ profile }: { profile: MyProfile }) {
  const queryClient = useQueryClient();
  const { signOut } = useAuth();
  const [step, setStep] = useState(() => initialStep(profile));
  const location = useShareLocation();

  const saveProfile = async (input: ProfileInput, next: number) => {
    const updated = await profileApi.save(input);
    queryClient.setQueryData(queryKeys.myProfile, updated);
    setStep(next);
  };

  return (
    <FormScreen testID="onboarding-screen" topInset>
      <View style={styles.progress}>
        {STEPS.map((label, index) => (
          <View key={label} style={[styles.progressBar, index <= step ? styles.progressActive : null]} />
        ))}
      </View>
      <Text tone="muted" variant="eyebrow" weight="bold">
        Étape {step + 1} sur {STEPS.length} · {STEPS[step]}
      </Text>

      {step === 0 ? (
        <>
          <Text variant="title" weight="bold">
            Faisons connaissance
          </Text>
          <ProfileForm initial={profile} onSubmit={(input) => saveProfile(input, 1)} section="basics" submitLabel="Continuer" />
        </>
      ) : null}

      {step === 1 ? (
        <>
          <Text variant="title" weight="bold">
            Parlez un peu de vous
          </Text>
          <Text tone="muted">Une bio et quelques centres d’intérêt aident à lancer la conversation. Tout est modifiable plus tard.</Text>
          <ProfileForm initial={profile} key="about" onSubmit={(input) => saveProfile(input, 2)} section="about" submitLabel="Continuer" />
        </>
      ) : null}

      {step === 2 ? (
        <>
          <Text variant="title" weight="bold">
            Ajoutez vos photos
          </Text>
          <Text tone="muted">Au moins une photo est nécessaire. Choisissez des photos récentes où l’on voit bien votre visage.</Text>
          <PhotoManager photos={profile.photos} />
          <Button disabled={profile.photos.length === 0} fullWidth label="Continuer" onPress={() => setStep(3)} size="lg" testID="photos-continue" />
        </>
      ) : null}

      {step === 3 ? (
        <>
          <Text variant="title" weight="bold">
            Qui souhaitez-vous rencontrer ?
          </Text>
          <PreferencesForm initial={profile.preferences} onSaved={() => setStep(4)} submitLabel="Continuer" />
        </>
      ) : null}

      {step === 4 ? (
        <>
          <Text variant="title" weight="bold">
            Rencontrer près de chez vous
          </Text>
          <Card style={styles.card}>
            <Text>Lueur utilise votre position approximative (à environ 1 km près) uniquement pour vous proposer des profils proches.</Text>
            <Text tone="muted">
              Les autres membres ne voient qu’une distance arrondie, jamais votre adresse ni vos coordonnées. Vous pourrez mettre votre
              position à jour depuis votre profil.
            </Text>
          </Card>
          {location.error ? <Notice title={location.error} tone="danger" /> : null}
          <Button fullWidth label="Partager ma position approximative" loading={location.pending} onPress={() => void location.share()} size="lg" testID="share-location" />
        </>
      ) : null}

      <View style={styles.footer}>
        {step > 0 ? <Button label="Retour" onPress={() => setStep((s) => Math.max(0, s - 1))} variant="ghost" /> : <View />}
        <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
      </View>
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  progress: {
    flexDirection: "row",
    gap: spacing.xs
  },
  progressBar: {
    flex: 1,
    height: 4,
    borderRadius: radii.pill,
    backgroundColor: colors.surfaceSubtle
  },
  progressActive: {
    backgroundColor: colors.primary
  },
  card: {
    gap: spacing.sm
  },
  footer: {
    flexDirection: "row",
    justifyContent: "space-between"
  }
});
