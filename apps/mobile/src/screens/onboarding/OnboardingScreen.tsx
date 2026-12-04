import React, { useEffect, useState } from "react";
import { Platform, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { savePreferences, saveProfile } from "../../api/profile";
import type { Preferences } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import {
  AboutFields,
  BasicsFields,
  initialProfileForm,
  toProfileInput,
  validateAbout,
  validateBasics,
  type ProfileErrors,
  type ProfileFormState
} from "../../features/profile/ProfileForm";
import { PhotoManager } from "../../features/profile/PhotoManager";
import { PreferencesFields } from "../../features/profile/PreferencesFields";
import { useMyProfile, useProfileMutation } from "../../features/profile/hooks";
import { shareApproximateLocation } from "../../features/profile/location";
import { useTheme } from "../../theme";
import { Button, ErrorState, LoadingState, Screen, Text, useToast } from "../../ui";

const steps = [
  { title: "Faisons connaissance", subtitle: "Ces informations apparaissent sur votre profil." },
  { title: "Parlez de vous", subtitle: "Une bio sincère et quelques passions font la différence." },
  { title: "Vos photos", subtitle: "Ajoutez au moins une photo (6 maximum). La première sera votre photo principale." },
  { title: "Vos préférences", subtitle: "Qui souhaitez-vous rencontrer ? Modifiable à tout moment." },
  { title: "Autour de vous", subtitle: "Pour vous proposer des personnes proches." }
];

export default function OnboardingScreen() {
  const { colors, radii } = useTheme();
  const { reloadUser, signOut } = useAuth();
  const toast = useToast();
  const myProfile = useMyProfile();
  const [step, setStep] = useState<number | null>(null);
  const [form, setForm] = useState<ProfileFormState>(initialProfileForm(null));
  const [errors, setErrors] = useState<ProfileErrors>({});
  const [prefs, setPrefs] = useState<Preferences | null>(null);
  const [locating, setLocating] = useState(false);
  const [locationError, setLocationError] = useState<string | null>(null);
  const profileMutation = useProfileMutation(saveProfile);
  const prefsMutation = useProfileMutation(savePreferences);

  // Resume where the user left off.
  useEffect(() => {
    if (!myProfile.data || step !== null) return;
    const { profile, preferences } = myProfile.data;
    setForm(initialProfileForm(profile));
    setPrefs(preferences);
    if (!profile) setStep(0);
    else if (profile.photos.length === 0) setStep(2);
    else setStep(3);
  }, [myProfile.data, step]);

  if (myProfile.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(myProfile.error)} onRetry={() => void myProfile.refetch()} />
      </Screen>
    );
  }
  if (step === null || !prefs) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }

  const photos = myProfile.data?.profile?.photos ?? [];
  const update = (patch: Partial<ProfileFormState>) => setForm((f) => ({ ...f, ...patch }));

  const next = async () => {
    if (step === 0) {
      const e = validateBasics(form);
      setErrors(e);
      if (!Object.keys(e).length) setStep(1);
      return;
    }
    if (step === 1) {
      const e = validateAbout(form);
      setErrors(e);
      if (Object.keys(e).length) return;
      try {
        await profileMutation.mutateAsync(toProfileInput(form));
        setStep(2);
      } catch (err) {
        toast.show(errorMessage(err), "error");
      }
      return;
    }
    if (step === 2) {
      if (photos.length > 0) setStep(3);
      return;
    }
    if (step === 3) {
      try {
        await prefsMutation.mutateAsync(prefs);
        setStep(4);
      } catch (err) {
        toast.show(errorMessage(err), "error");
      }
    }
  };

  const locate = async () => {
    setLocating(true);
    setLocationError(null);
    try {
      await shareApproximateLocation();
      const me = await reloadUser();
      if (!me?.profileComplete) {
        setLocationError("Il manque encore une étape à votre profil.");
      }
    } catch (err) {
      setLocationError(
        err instanceof Error && err.name === "LocationPermissionError" ? err.message : errorMessage(err)
      );
    } finally {
      setLocating(false);
    }
  };

  const { title, subtitle } = steps[step];
  const busy = profileMutation.isPending || prefsMutation.isPending;

  const footer =
    step < 4 ? (
      <View style={[styles.footer, { borderColor: colors.border, backgroundColor: colors.background }]}>
        {step > 0 && step !== 3 ? (
          <Button label="Retour" variant="secondary" onPress={() => setStep(step - 1)} style={styles.flex} />
        ) : null}
        <Button
          label="Continuer"
          onPress={() => void next()}
          loading={busy}
          disabled={step === 2 && photos.length === 0}
          style={styles.flex2}
          testID="onboarding-next"
        />
      </View>
    ) : null;

  return (
    <Screen scroll keyboard footer={footer} edges={["top", "left", "right", "bottom"]} contentStyle={styles.content}>
      <View style={styles.topBar}>
        <View style={[styles.progressTrack, { backgroundColor: colors.surfaceMuted, borderRadius: radii.pill }]}>
          <View
            style={[
              styles.progressFill,
              {
                width: `${((step + 1) / steps.length) * 100}%`,
                backgroundColor: colors.primary,
                borderRadius: radii.pill
              }
            ]}
          />
        </View>
        <Button label="Déconnexion" variant="ghost" compact onPress={() => void signOut()} />
      </View>
      <View style={styles.header}>
        <Text variant="caption" tone="primary" weight="600">
          Étape {step + 1} sur {steps.length}
        </Text>
        <Text variant="title">{title}</Text>
        <Text tone="muted">{subtitle}</Text>
      </View>

      {step === 0 ? <BasicsFields form={form} errors={errors} onChange={update} /> : null}
      {step === 1 ? <AboutFields form={form} errors={errors} onChange={update} /> : null}
      {step === 2 ? <PhotoManager photos={photos} /> : null}
      {step === 3 ? <PreferencesFields value={prefs} onChange={setPrefs} /> : null}
      {step === 4 ? (
        <View style={styles.locationStep}>
          <View style={[styles.locationIcon, { backgroundColor: colors.primarySoft }]}>
            <Ionicons name="navigate" size={40} color={colors.primary} />
          </View>
          <Text tone="muted" align="center">
            Votre position est arrondie à environ 1 km avant d’être enregistrée. Les autres membres ne voient qu’une
            distance approximative, jamais votre adresse.
          </Text>
          {locationError ? (
            <Text tone="danger" align="center">
              {locationError}
            </Text>
          ) : null}
          <Button
            label="Partager ma position approximative"
            icon="location"
            onPress={() => void locate()}
            loading={locating}
            testID="share-location"
          />
          {Platform.OS === "web" ? (
            <Text variant="caption" tone="subtle" align="center">
              Votre navigateur vous demandera l’autorisation.
            </Text>
          ) : null}
          <Button label="Retour" variant="ghost" onPress={() => setStep(3)} />
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { gap: 20, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" },
  topBar: { flexDirection: "row", alignItems: "center", gap: 12 },
  progressTrack: { flex: 1, height: 6, overflow: "hidden" },
  progressFill: { height: 6 },
  header: { gap: 6 },
  footer: { flexDirection: "row", gap: 12, padding: 16, borderTopWidth: StyleSheet.hairlineWidth },
  flex: { flex: 1 },
  flex2: { flex: 2 },
  locationStep: { alignItems: "stretch", gap: 18, paddingTop: 12 },
  locationIcon: {
    alignSelf: "center",
    width: 96,
    height: 96,
    borderRadius: 48,
    alignItems: "center",
    justifyContent: "center"
  }
});
