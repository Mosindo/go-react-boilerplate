import React, { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { profileApi } from "../../api/endpoints";
import type { MyProfile } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { errorCode, errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { firstNameError, parseBirthdate } from "../../lib/validation";
import { useTheme } from "../../theme";
import { Button, Loading, Screen, Text, useFeedback } from "../../ui";
import { draftFromProfile, draftToInput, emptyDraft, type ProfileDraft } from "../profile/draft";
import { shareApproximateLocation } from "../profile/media";
import { PhotoGrid } from "../profile/PhotoGrid";
import { AboutFields, BasicsFields, InterestsPicker, PreferencesFields, Section } from "../profile/ProfileFields";

const STEPS = ["Vous", "Vos envies", "Votre personnalité", "Vos photos", "Autour de vous"] as const;

export function OnboardingScreen() {
  const { colors } = useTheme();
  const { refreshUser, signOut } = useAuth();
  const { toast } = useFeedback();
  const client = useQueryClient();
  const [step, setStep] = useState(0);
  const [draft, setDraft] = useState<ProfileDraft>(emptyDraft);
  const [errors, setErrors] = useState<Partial<Record<"firstName" | "birthdate" | "gender", string | null>>>({});
  const [initialised, setInitialised] = useState(false);

  // Resume an interrupted onboarding.
  const existing = useQuery({
    queryKey: queryKeys.profile,
    queryFn: profileApi.mine,
    retry: false
  });
  useEffect(() => {
    if (initialised) return;
    if (existing.data) {
      setDraft(draftFromProfile(existing.data));
      setStep(3);
      setInitialised(true);
    } else if (existing.isError) {
      setInitialised(true);
    }
  }, [existing.data, existing.isError, initialised]);

  const update = (patch: Partial<ProfileDraft>) => setDraft((d) => ({ ...d, ...patch }));

  const save = useMutation({
    mutationFn: (birthdate: string) => profileApi.save(draftToInput(draft, birthdate)),
    onSuccess: (profile) => {
      client.setQueryData<MyProfile>(queryKeys.profile, profile);
      setStep(3);
    },
    onError: (err) => {
      if (errorCode(err) === "underage") {
        setErrors({ birthdate: errorMessage(err) });
        setStep(0);
      }
      toast(errorMessage(err), "danger");
    }
  });

  const finish = useMutation({
    mutationFn: async (withLocation: boolean) => {
      if (withLocation) {
        await shareApproximateLocation();
      }
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: queryKeys.profile });
      await refreshUser();
    },
    onError: (err) => toast(err instanceof Error && !("code" in err) ? err.message : errorMessage(err), "danger")
  });

  if (!initialised) {
    return <Loading label="Préparation de votre profil…" />;
  }

  const birth = parseBirthdate(draft.day, draft.month, draft.year);
  const photos = existing.data?.photos ?? client.getQueryData<MyProfile>(queryKeys.profile)?.photos ?? [];

  const next = () => {
    if (step === 0) {
      const nextErrors = {
        firstName: firstNameError(draft.firstName),
        birthdate: birth.error ?? null,
        gender: draft.gender ? null : "Choisissez une option."
      };
      setErrors(nextErrors);
      if (!nextErrors.firstName && !nextErrors.birthdate && !nextErrors.gender) setStep(1);
    } else if (step === 1) {
      if (draft.interestedIn.length === 0) {
        toast("Choisissez au moins une option.", "danger");
        return;
      }
      setStep(2);
    } else if (step === 2 && birth.value) {
      save.mutate(birth.value);
    } else if (step === 3) {
      if (photos.length === 0) {
        toast("Ajoutez au moins une photo pour être visible.", "danger");
        return;
      }
      setStep(4);
    }
  };

  return (
    <Screen edges={["top", "bottom", "left", "right"]} keyboard scroll testID="onboarding-screen">
      <View style={styles.top}>
        <View style={styles.progress}>
          {STEPS.map((label, i) => (
            <View
              accessibilityLabel={`Étape ${i + 1} sur ${STEPS.length} : ${label}`}
              key={label}
              style={[styles.bar, { backgroundColor: i <= step ? colors.primary : colors.border }]}
            />
          ))}
        </View>
        <Text tone="muted" variant="label">
          Étape {step + 1}/{STEPS.length} · {STEPS[step]}
        </Text>
      </View>

      <View style={styles.body}>
        {step === 0 ? (
          <Section subtitle="Ces informations apparaîtront sur votre profil." title="Faisons connaissance">
            <BasicsFields draft={draft} errors={errors} update={update} />
          </Section>
        ) : null}
        {step === 1 ? (
          <Section subtitle="Vous pourrez les modifier à tout moment." title="Qui aimeriez-vous rencontrer ?">
            <PreferencesFields draft={draft} update={update} />
          </Section>
        ) : null}
        {step === 2 ? (
          <Section subtitle="Une bio et quelques passions donnent envie d'engager la conversation." title="Racontez-vous">
            <AboutFields draft={draft} update={update} />
            <InterestsPicker draft={draft} update={update} />
          </Section>
        ) : null}
        {step === 3 ? (
          <Section subtitle="Au moins une photo, jusqu'à six. Touchez une photo pour la gérer." title="Montrez-vous">
            <PhotoGrid photos={photos} />
          </Section>
        ) : null}
        {step === 4 ? (
          <Section
            subtitle="Votre position est arrondie à environ 1 km sur votre appareil. Les autres membres ne voient qu'une distance approximative, jamais votre adresse."
            title="Trouver des personnes près de vous"
          >
            <Button
              icon="navigate"
              label="Partager ma position approximative"
              loading={finish.isPending && finish.variables === true}
              onPress={() => finish.mutate(true)}
              testID="onboarding-location"
            />
            <Button
              disabled={finish.isPending}
              label="Plus tard"
              onPress={() => finish.mutate(false)}
              testID="onboarding-skip-location"
              variant="ghost"
            />
          </Section>
        ) : null}
      </View>

      {step < 4 ? (
        <View style={styles.actions}>
          <Button
            label={step === 2 ? "Enregistrer mon profil" : "Continuer"}
            loading={save.isPending}
            onPress={next}
            testID="onboarding-next"
          />
          {step > 0 && step !== 3 ? <Button label="Retour" onPress={() => setStep(step - 1)} variant="ghost" /> : null}
          {step === 0 ? <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" /> : null}
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  top: {
    gap: 10,
    paddingTop: 12,
    paddingBottom: 8
  },
  progress: {
    flexDirection: "row",
    gap: 6
  },
  bar: {
    flex: 1,
    height: 4,
    borderRadius: 2
  },
  body: {
    paddingVertical: 16
  },
  actions: {
    gap: 8,
    paddingTop: 8
  }
});
