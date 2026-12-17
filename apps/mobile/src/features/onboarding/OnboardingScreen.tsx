import { Ionicons } from "@expo/vector-icons";
import React, { useEffect, useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Preferences } from "../../api/types";
import { useAuth } from "../../hooks/useAuth";
import { useInterests, useMe, useSetMe } from "../../hooks/queries";
import { firstNameProblem, parseBirthdate } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Header, Screen, Text, TextField, toast } from "../../ui";
import { AboutFields, GenderPicker, InterestsPicker, PreferencesFields, draftToInput, type AboutDraft } from "../profile/fields";
import { PhotoGrid } from "../profile/PhotoGrid";
import { useLocationUpdate } from "../profile/useLocation";

const STEPS = ["basics", "about", "interests", "photos", "location", "preferences"] as const;
type Step = (typeof STEPS)[number];

const titles: Record<Step, [string, string]> = {
  basics: ["Faisons connaissance", "Ton prénom et ton âge seront visibles sur ton profil."],
  about: ["Parle un peu de toi", "Une bio sincère donne envie d'engager la conversation."],
  interests: ["Ce qui te passionne", "Choisis jusqu'à 10 centres d'intérêt."],
  photos: ["Tes photos", "Ajoute au moins une photo où l'on te reconnaît."],
  location: ["Autour de toi", "Ta position sert uniquement à calculer une distance approximative. Elle n'est jamais affichée."],
  preferences: ["Qui veux-tu rencontrer ?", "Tu pourras changer ces critères à tout moment."]
};

export function OnboardingScreen() {
  const { spacing, colors } = useTheme();
  const { signOut } = useAuth();
  const me = useMe();
  const setMe = useSetMe();
  const interests = useInterests();
  const location = useLocationUpdate(setMe);

  const completion = me.data?.completion;
  const initialStep: Step = !completion?.hasProfile ? "basics" : !completion.hasPhoto ? "photos" : !completion.hasLocation ? "location" : "preferences";
  const [step, setStep] = useState<Step>(initialStep);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [day, setDay] = useState("");
  const [month, setMonth] = useState("");
  const [year, setYear] = useState("");
  const [draft, setDraft] = useState<AboutDraft>({
    firstName: "",
    gender: null,
    bio: "",
    jobTitle: "",
    height: "",
    relationshipGoal: "unsure",
    city: "",
    interests: []
  });
  const [prefs, setPrefs] = useState<Preferences>({ interestedIn: [], ageMin: 18, ageMax: 45, maxDistanceKm: 50 });

  useEffect(() => {
    // Sensible default: suggest the "usual" preference, the user can change it.
    if (prefs.interestedIn.length === 0 && me.data?.profile) {
      const g = me.data.profile.gender;
      setPrefs((p) => ({ ...p, interestedIn: g === "man" ? ["woman"] : g === "woman" ? ["man"] : ["woman", "man", "nonbinary"] }));
    }
  }, [me.data?.profile, prefs.interestedIn.length]);

  const index = STEPS.indexOf(step);
  const goNext = () => {
    setError(null);
    setStep(STEPS[Math.min(index + 1, STEPS.length - 1)]);
  };

  const birth = parseBirthdate(day, month, year);

  const next = async () => {
    setError(null);
    if (step === "basics") {
      const nameError = firstNameProblem(draft.firstName);
      if (nameError) return setError(nameError);
      if ("error" in birth) return setError(birth.error);
      if (!draft.gender) return setError("Indique ton genre.");
      return goNext();
    }
    if (step === "about") {
      return goNext();
    }
    if (step === "interests") {
      if ("error" in birth) return setStep("basics");
      setBusy(true);
      try {
        setMe(await profileApi.update(draftToInput(draft, birth.iso)));
        goNext();
      } catch (e) {
        setError(errorMessage(e));
      } finally {
        setBusy(false);
      }
      return;
    }
    if (step === "photos") {
      if ((me.data?.photos.length ?? 0) === 0) return setError("Ajoute au moins une photo.");
      return goNext();
    }
    if (step === "location") {
      if (!me.data?.completion.hasLocation) {
        const ok = await location.update();
        if (!ok) return;
      }
      return goNext();
    }
    if (prefs.interestedIn.length === 0) return setError("Choisis au moins une option.");
    setBusy(true);
    try {
      setMe(await profileApi.updatePreferences(prefs));
      toast("Bienvenue sur Lueur !", "success");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  const canGoBack = index > 0 && !(completion?.hasProfile && index <= 3);
  const [title, subtitle] = titles[step];

  return (
    <Screen
      scroll
      footer={
        <View style={{ gap: spacing.xs }}>
          {error ? (
            <Text tone="danger" center accessibilityLiveRegion="polite">
              {error}
            </Text>
          ) : null}
          <Button
            testID="onboarding-next"
            label={step === "location" && !me.data?.completion.hasLocation ? "Utiliser ma position" : step === "preferences" ? "Commencer" : "Continuer"}
            icon={step === "location" && !me.data?.completion.hasLocation ? "navigate" : undefined}
            loading={busy || location.busy}
            onPress={next}
          />
        </View>
      }
    >
      <Header
        onBack={canGoBack ? () => setStep(STEPS[index - 1]) : undefined}
        right={<Button label="Déconnexion" variant="ghost" size="md" onPress={() => void signOut()} />}
      />
      <View style={{ flexDirection: "row", gap: 6, marginBottom: spacing.lg }} accessibilityLabel={`Étape ${index + 1} sur ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View key={s} style={{ flex: 1, height: 4, borderRadius: 2, backgroundColor: i <= index ? colors.primary : colors.border }} />
        ))}
      </View>
      <View style={{ gap: spacing.xs, marginBottom: spacing.xl }}>
        <Text variant="title" accessibilityRole="header">
          {title}
        </Text>
        <Text tone="muted">{subtitle}</Text>
      </View>

      {step === "basics" ? (
        <View style={{ gap: spacing.lg }}>
          <TextField
            label="Prénom"
            testID="onboarding-firstname"
            value={draft.firstName}
            onChangeText={(firstName) => setDraft((d) => ({ ...d, firstName }))}
            autoComplete="given-name"
            maxLength={40}
          />
          <View style={{ gap: spacing.xs }}>
            <Text variant="label" tone="muted">
              Date de naissance
            </Text>
            <View style={{ flexDirection: "row", gap: spacing.xs }}>
              <View style={{ flex: 1 }}>
                <TextField
                  label="Jour"
                  testID="birth-day"
                  value={day}
                  onChangeText={(v) => setDay(v.replace(/\D/g, "").slice(0, 2))}
                  keyboardType="number-pad"
                  placeholder="JJ"
                  maxLength={2}
                />
              </View>
              <View style={{ flex: 1 }}>
                <TextField
                  label="Mois"
                  testID="birth-month"
                  value={month}
                  onChangeText={(v) => setMonth(v.replace(/\D/g, "").slice(0, 2))}
                  keyboardType="number-pad"
                  placeholder="MM"
                  maxLength={2}
                />
              </View>
              <View style={{ flex: 1.4 }}>
                <TextField
                  label="Année"
                  testID="birth-year"
                  value={year}
                  onChangeText={(v) => setYear(v.replace(/\D/g, "").slice(0, 4))}
                  keyboardType="number-pad"
                  placeholder="AAAA"
                  maxLength={4}
                />
              </View>
            </View>
            <View style={{ flexDirection: "row", gap: 6, alignItems: "center" }}>
              <Ionicons name="lock-closed-outline" size={14} color={colors.textSubtle} />
              <Text variant="caption" tone="subtle" style={{ flex: 1 }}>
                Seul ton âge est affiché. La date ne pourra plus être modifiée.
              </Text>
            </View>
          </View>
          <GenderPicker value={draft.gender} onChange={(gender) => setDraft((d) => ({ ...d, gender }))} />
        </View>
      ) : null}

      {step === "about" ? <AboutFields draft={draft} onChange={(patch) => setDraft((d) => ({ ...d, ...patch }))} /> : null}

      {step === "interests" ? (
        <InterestsPicker catalog={interests.data} selected={draft.interests} onChange={(slugs) => setDraft((d) => ({ ...d, interests: slugs }))} />
      ) : null}

      {step === "photos" ? (
        <PhotoGrid
          photos={me.data?.photos ?? []}
          onChange={(photos) => me.data && setMe({ ...me.data, photos, completion: { ...me.data.completion, hasPhoto: photos.length > 0 } })}
        />
      ) : null}

      {step === "location" ? (
        <View style={{ alignItems: "center", gap: spacing.md, paddingVertical: spacing.xl }}>
          <View style={{ width: 96, height: 96, borderRadius: 48, backgroundColor: colors.primarySoft, alignItems: "center", justifyContent: "center" }}>
            <Ionicons name={me.data?.completion.hasLocation ? "checkmark" : "location-outline"} size={44} color={colors.primary} />
          </View>
          <Text tone="muted" center>
            {me.data?.completion.hasLocation
              ? `Position enregistrée${me.data.profile?.city ? ` (${me.data.profile.city})` : ""}.`
              : "Nous arrondissons ta position à environ 1 km avant de l'enregistrer, et seule une distance approximative est affichée."}
          </Text>
        </View>
      ) : null}

      {step === "preferences" ? <PreferencesFields value={prefs} onChange={setPrefs} /> : null}
    </Screen>
  );
}
