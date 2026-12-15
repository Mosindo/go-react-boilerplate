import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "../../api/queries";
import type { OwnProfile, Photo } from "../../api/types";
import { Button, Header, Screen, Text } from "../../components";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { LocationPanel, PhotoManager, PreferencesForm, ProfileDetailsForm } from "../profile/forms";

type Step = "basics" | "about" | "preferences" | "location" | "photos";
const STEPS: Step[] = ["basics", "about", "preferences", "location", "photos"];

const COPY: Record<Step, { title: string; subtitle: string }> = {
  basics: { title: "Faisons connaissance", subtitle: "Ces informations apparaissent sur votre profil." },
  about: { title: "Parlez de vous", subtitle: "Une bio sincère et quelques passions font toute la différence." },
  preferences: { title: "Vos préférences", subtitle: "Vous pourrez les changer à tout moment." },
  location: { title: "Près de chez vous", subtitle: "Facultatif, mais utile pour trouver des personnes proches." },
  photos: { title: "Vos photos", subtitle: "Ajoutez au moins une photo où l'on voit bien votre visage." }
};

function firstIncompleteStep(profile: OwnProfile | null): Step {
  if (!profile) return "basics";
  if (!profile.preferences?.interestedIn?.length) return "preferences";
  return "photos";
}

export function OnboardingScreen({ profile }: { profile: OwnProfile | null }) {
  const { spacing, colors } = useTheme();
  const queryClient = useQueryClient();
  const { signOut } = useSession();
  const [step, setStep] = useState<Step>(() => firstIncompleteStep(profile));
  const [current, setCurrent] = useState<OwnProfile | null>(profile);
  const [photos, setPhotos] = useState<Photo[]>(profile?.photos ?? []);
  const index = STEPS.indexOf(step);

  const next = (updated?: OwnProfile) => {
    if (updated) setCurrent(updated);
    setStep(STEPS[Math.min(index + 1, STEPS.length - 1)]);
  };

  const finish = () => {
    if (!current) return;
    // Switching the cached profile to "complete" moves the app to the main UI.
    queryClient.setQueryData<OwnProfile>(queryKeys.myProfile, { ...current, photos, isComplete: photos.length > 0 });
    void queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
  };

  return (
    <Screen scroll testID={`onboarding-${step}`}>
      <Header
        title=""
        onBack={index > 0 ? () => setStep(STEPS[index - 1]) : undefined}
        right={<Button label="Déconnexion" variant="ghost" compact onPress={() => void signOut()} />}
      />
      <View style={styles.progress} accessibilityLabel={`Étape ${index + 1} sur ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View
            key={s}
            style={[
              styles.progressDot,
              { backgroundColor: i <= index ? colors.primary : colors.border, marginRight: spacing.xxs }
            ]}
          />
        ))}
      </View>
      <Text variant="title" style={{ marginTop: spacing.lg }}>
        {COPY[step].title}
      </Text>
      <Text color="textMuted" style={{ marginTop: spacing.xs, marginBottom: spacing.lg }}>
        {COPY[step].subtitle}
      </Text>

      {step === "basics" ? (
        <ProfileDetailsForm profile={current} section="basics" submitLabel="Continuer" onSaved={next} />
      ) : null}
      {step === "about" ? <ProfileDetailsForm profile={current} section="about" submitLabel="Continuer" onSaved={next} /> : null}
      {step === "preferences" ? <PreferencesForm initial={current?.preferences} submitLabel="Continuer" onSaved={next} /> : null}
      {step === "location" ? (
        <View>
          <LocationPanel hasLocation={!!current?.hasLocation} onSaved={(p) => next(p)} />
          <Button
            label="Plus tard"
            variant="ghost"
            onPress={() => next()}
            style={{ marginTop: spacing.sm }}
            testID="location-skip"
          />
        </View>
      ) : null}
      {step === "photos" ? (
        <View>
          <PhotoManager photos={photos} onChange={setPhotos} />
          <Button
            label="Découvrir des profils"
            onPress={finish}
            disabled={photos.length === 0}
            style={{ marginTop: spacing.lg }}
            testID="onboarding-finish"
          />
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  progress: { flexDirection: "row" },
  progressDot: { flex: 1, height: 4, borderRadius: 2 }
});
