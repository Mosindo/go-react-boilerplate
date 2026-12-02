import { Ionicons } from "@expo/vector-icons";
import React, { useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { ApiError, errorMessage } from "../../api/client";
import { profileApi } from "../../api/lueur";
import type { Gender } from "../../api/types";
import { birthdateProblem, firstNameProblem, isoToFrenchDate, parseFrenchDate } from "../../lib/validation";
import { useAuth } from "../../state/AuthProvider";
import { useInterests, useMyProfile } from "../../state/queries";
import { queryClient, keys } from "../../state/queryClient";
import { radii, spacing, useTheme } from "../../theme";
import { Button, ErrorState, LoadingState, Screen, Text, showToast } from "../../ui";
import { AboutFields, BasicsFields, PreferencesFields } from "../profile/components/ProfileFields";
import { PhotoGrid } from "../profile/components/PhotoGrid";
import { shareApproximateLocation } from "../profile/location";

const STEPS = ["Vous", "Vos envies", "À propos", "Photos", "Localisation"] as const;

type Draft = {
  firstName: string;
  birthdate: string;
  gender: Gender | null;
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  bio: string;
  city: string;
  interestIds: number[];
};

const EMPTY: Draft = {
  firstName: "",
  birthdate: "",
  gender: null,
  interestedIn: [],
  ageMin: 18,
  ageMax: 45,
  maxDistanceKm: 50,
  bio: "",
  city: "",
  interestIds: []
};

export function OnboardingScreen() {
  const { colors } = useTheme();
  const { reloadUser, signOut } = useAuth();
  const profile = useMyProfile();
  const interests = useInterests();
  const [step, setStep] = useState(0);
  const [draft, setDraft] = useState<Draft>(EMPTY);
  const [showErrors, setShowErrors] = useState(false);
  const [busy, setBusy] = useState(false);
  const hydrated = useRef(false);

  // Resume where the member left off (profile saved, photos uploaded, ...).
  useEffect(() => {
    if (hydrated.current || profile.isLoading) return;
    hydrated.current = true;
    const p = profile.data;
    if (!p) return;
    setDraft({
      firstName: p.firstName,
      birthdate: isoToFrenchDate(p.birthdate),
      gender: p.gender,
      interestedIn: p.preferences?.interestedIn ?? [],
      ageMin: p.preferences?.ageMin ?? 18,
      ageMax: p.preferences?.ageMax ?? 45,
      maxDistanceKm: p.preferences?.maxDistanceKm ?? 50,
      bio: p.bio,
      city: p.city,
      interestIds: p.interests.map((i) => i.id)
    });
    setStep(!p.preferences ? 1 : p.photos.length === 0 ? 3 : 4);
  }, [profile.isLoading, profile.data]);

  const patch = (p: Partial<Draft>) => setDraft((d) => ({ ...d, ...p }));
  const photos = profile.data?.photos ?? [];

  const basicsErrors = {
    firstName: firstNameProblem(draft.firstName),
    birthdate: birthdateProblem(draft.birthdate),
    gender: draft.gender ? null : "Choisissez une option."
  };

  const saveProfile = async () => {
    const birthdate = parseFrenchDate(draft.birthdate);
    if (!birthdate || !draft.gender) return;
    const saved = await profileApi.update({
      firstName: draft.firstName,
      birthdate,
      gender: draft.gender,
      bio: draft.bio,
      city: draft.city,
      interestIds: draft.interestIds
    });
    queryClient.setQueryData(keys.profile, saved);
  };

  const next = async () => {
    setShowErrors(true);
    try {
      setBusy(true);
      if (step === 0) {
        if (basicsErrors.firstName || basicsErrors.birthdate || basicsErrors.gender) return;
        await saveProfile();
      } else if (step === 1) {
        if (draft.interestedIn.length === 0) return;
        const saved = await profileApi.updatePreferences({
          interestedIn: draft.interestedIn,
          ageMin: draft.ageMin,
          ageMax: draft.ageMax,
          maxDistanceKm: draft.maxDistanceKm
        });
        queryClient.setQueryData(keys.profile, saved);
      } else if (step === 2) {
        await saveProfile();
      } else if (step === 3) {
        if (photos.length === 0) return;
      }
      setShowErrors(false);
      setStep((s) => s + 1);
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setBusy(false);
    }
  };

  const finish = async (withLocation: boolean) => {
    setBusy(true);
    try {
      if (withLocation) await shareApproximateLocation();
      await reloadUser();
    } catch (error) {
      showToast(errorMessage(error), "error");
      if (!withLocation) setBusy(false);
      return;
    }
    setBusy(false);
  };

  if (profile.isLoading || interests.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (profile.isError && !(profile.error instanceof ApiError && profile.error.status === 404)) {
    return (
      <Screen>
        <ErrorState onAction={() => void profile.refetch()} />
      </Screen>
    );
  }

  const footer =
    step < 4 ? (
      <View style={styles.footerRow}>
        {step > 0 ? (
          <Button label="Retour" variant="ghost" fullWidth={false} onPress={() => setStep((s) => s - 1)} />
        ) : (
          <Button label="Quitter" variant="ghost" fullWidth={false} onPress={() => void signOut()} />
        )}
        <Button
          label="Continuer"
          onPress={() => void next()}
          loading={busy}
          style={styles.flex}
          disabled={step === 3 && photos.length === 0}
          testID="onboarding-next"
        />
      </View>
    ) : (
      <View style={styles.footerCol}>
        <Button label="Partager ma position approximative" onPress={() => void finish(true)} loading={busy} testID="onboarding-location" />
        <Button label="Plus tard" variant="ghost" onPress={() => void finish(false)} disabled={busy} testID="onboarding-skip-location" />
      </View>
    );

  return (
    <Screen scroll footer={footer} testID="onboarding-screen">
      <View style={styles.progress} accessibilityLabel={`Étape ${step + 1} sur ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View key={s} style={[styles.bar, { backgroundColor: i <= step ? colors.primary : colors.border }]} />
        ))}
      </View>
      <Text variant="label" tone="primary">
        Étape {step + 1} sur {STEPS.length} · {STEPS[step]}
      </Text>

      {step === 0 ? (
        <View style={styles.section}>
          <Text variant="title">Faisons connaissance</Text>
          <BasicsFields
            firstName={draft.firstName}
            birthdate={draft.birthdate}
            gender={draft.gender}
            onChange={patch}
            errors={showErrors ? basicsErrors : {}}
          />
        </View>
      ) : null}

      {step === 1 ? (
        <View style={styles.section}>
          <Text variant="title">Qui aimeriez-vous rencontrer ?</Text>
          <PreferencesFields
            interestedIn={draft.interestedIn}
            ageMin={draft.ageMin}
            ageMax={draft.ageMax}
            maxDistanceKm={draft.maxDistanceKm}
            onChange={patch}
            error={showErrors && draft.interestedIn.length === 0 ? "Choisissez au moins une option." : null}
          />
        </View>
      ) : null}

      {step === 2 ? (
        <View style={styles.section}>
          <Text variant="title">Ce qui vous rend unique</Text>
          <AboutFields bio={draft.bio} city={draft.city} interestIds={draft.interestIds} catalog={interests.data ?? []} onChange={patch} />
        </View>
      ) : null}

      {step === 3 ? (
        <View style={styles.section}>
          <Text variant="title">Vos plus belles photos</Text>
          <Text tone="muted">De 1 à 6 photos. La première sera votre photo principale.</Text>
          <PhotoGrid photos={photos} />
        </View>
      ) : null}

      {step === 4 ? (
        <View style={[styles.section, styles.center]}>
          <View style={[styles.locIcon, { backgroundColor: colors.accentSoft }]}>
            <Ionicons name="location-outline" size={36} color={colors.accent} />
          </View>
          <Text variant="title" align="center">
            Rencontrer près de chez vous
          </Text>
          <Text tone="muted" align="center">
            Nous arrondissons votre position à environ 1 km sur votre téléphone avant de l’envoyer. Les autres membres ne voient qu’une distance approximative,
            jamais votre position.
          </Text>
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row", gap: 6, marginTop: spacing.md, marginBottom: spacing.sm },
  bar: { flex: 1, height: 4, borderRadius: radii.pill },
  section: { gap: spacing.md, marginTop: spacing.md },
  center: { alignItems: "center", marginTop: spacing.xxl },
  locIcon: { width: 80, height: 80, borderRadius: 40, alignItems: "center", justifyContent: "center" },
  footerRow: { flexDirection: "row", gap: spacing.sm, alignItems: "center" },
  footerCol: { gap: spacing.xs },
  flex: { flex: 1 }
});
