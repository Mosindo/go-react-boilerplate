import React, { useState } from "react";
import { View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../api/hooks";
import { profileApi } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Gender, MyProfile, ProfileUpdate } from "../../api/types";
import { BirthdateField } from "../../components/BirthdateField";
import { InterestPicker } from "../../components/InterestPicker";
import { LocationControl } from "../../components/LocationControl";
import { OptionGroup } from "../../components/OptionGroup";
import { PhotoManager } from "../../components/PhotoManager";
import { genderLabels, genderPluralLabels } from "../../lib/format";
import { parseBirthdate, splitIsoDate } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Screen, Text, TextField } from "../../ui";

const STEPS = ["basics", "lookingFor", "photos", "about", "location"] as const;
type Step = (typeof STEPS)[number];

const genders: Gender[] = ["woman", "man", "nonbinary"];

type Props = {
  profile: MyProfile;
  onFinish: () => void;
};

export function OnboardingScreen({ profile, onFinish }: Props) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const [step, setStep] = useState<Step>("basics");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [firstName, setFirstName] = useState(profile.firstName);
  const [birth, setBirth] = useState(splitIsoDate(profile.birthdate));
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [interestedIn, setInterestedIn] = useState<Gender[]>(
    profile.preferences.interestedIn.length < 3 ? profile.preferences.interestedIn : []
  );
  const [bio, setBio] = useState(profile.bio);
  const [city, setCity] = useState(profile.city);
  const [interestIds, setInterestIds] = useState<number[]>(profile.interests.map((i) => i.id));

  const live = useMyProfile().data ?? profile;
  const index = STEPS.indexOf(step);
  const next = () => {
    setError(null);
    if (index < STEPS.length - 1) {
      setStep(STEPS[index + 1]);
    }
  };
  const back = () => {
    setError(null);
    if (index > 0) {
      setStep(STEPS[index - 1]);
    }
  };

  const buildUpdate = (): ProfileUpdate | null => {
    const parsed = parseBirthdate(birth.day, birth.month, birth.year);
    if (!firstName.trim()) {
      setError("Tell us your first name.");
      return null;
    }
    if (!parsed.ok) {
      setError(parsed.error);
      return null;
    }
    if (!gender) {
      setError("Choose how you identify.");
      return null;
    }
    return {
      firstName: firstName.trim(),
      birthdate: parsed.iso,
      gender,
      bio: bio.trim(),
      jobTitle: profile.jobTitle,
      heightCm: profile.heightCm,
      relationshipGoal: profile.relationshipGoal,
      city: city.trim()
    };
  };

  const save = async (action: () => Promise<unknown>) => {
    setBusy(true);
    setError(null);
    try {
      await action();
      await queryClient.invalidateQueries({ queryKey: queryKeys.profile });
      return true;
    } catch (e) {
      setError(errorMessage(e));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const submitBasics = async () => {
    const update = buildUpdate();
    if (update && (await save(() => profileApi.update(update)))) {
      next();
    }
  };

  const submitLookingFor = async () => {
    if (interestedIn.length === 0) {
      setError("Choose at least one option.");
      return;
    }
    const prefs = { ...profile.preferences, interestedIn };
    if (await save(() => profileApi.updatePreferences(prefs))) {
      next();
    }
  };

  const submitAbout = async () => {
    const update = buildUpdate();
    if (update && (await save(() => Promise.all([profileApi.update(update), profileApi.setInterests(interestIds)])))) {
      next();
    }
  };

  const finish = async () => {
    const update = buildUpdate();
    if (update && (await save(() => profileApi.update(update)))) {
      onFinish();
    }
  };

  const photos = live.photos;

  const titles: Record<Step, { title: string; subtitle: string }> = {
    basics: { title: "Let's start with you", subtitle: "Your first name and age appear on your profile." },
    lookingFor: { title: "Who would you like to meet?", subtitle: "You can change this anytime in your settings." },
    photos: { title: "Add your photos", subtitle: "At least one photo is required. Clear, recent photos of you work best." },
    about: { title: "A few words about you", subtitle: "Optional, but profiles with a bio and interests get more matches." },
    location: { title: "Where are you?", subtitle: "Used to suggest people nearby. Only an approximate distance is shown." }
  };

  const footer = (
    <View style={{ flexDirection: "row", gap: t.spacing.sm }}>
      {index > 0 ? <Button label="Back" variant="secondary" onPress={back} style={{ flex: 1 }} disabled={busy} /> : null}
      {step === "basics" ? (
        <Button label="Continue" onPress={submitBasics} loading={busy} style={{ flex: 2 }} testID="onboarding-next" />
      ) : null}
      {step === "lookingFor" ? (
        <Button label="Continue" onPress={submitLookingFor} loading={busy} style={{ flex: 2 }} testID="onboarding-next" />
      ) : null}
      {step === "photos" ? (
        <Button label="Continue" onPress={next} disabled={photos.length === 0} style={{ flex: 2 }} testID="onboarding-next" />
      ) : null}
      {step === "about" ? (
        <Button label="Continue" onPress={submitAbout} loading={busy} style={{ flex: 2 }} testID="onboarding-next" />
      ) : null}
      {step === "location" ? (
        <Button label="Start discovering" onPress={finish} loading={busy} style={{ flex: 2 }} testID="onboarding-finish" />
      ) : null}
    </View>
  );

  return (
    <Screen scroll edges={["top", "bottom"]} footer={footer}>
      <View style={{ flexDirection: "row", gap: 6, marginTop: t.spacing.md }} accessibilityLabel={`Step ${index + 1} of ${STEPS.length}`}>
        {STEPS.map((s, i) => (
          <View key={s} style={{ flex: 1, height: 4, borderRadius: 2, backgroundColor: i <= index ? t.colors.primary : t.colors.border }} />
        ))}
      </View>
      <View style={{ gap: t.spacing.xs, marginTop: t.spacing.xl, marginBottom: t.spacing.lg }}>
        <Text variant="title">{titles[step].title}</Text>
        <Text tone="muted">{titles[step].subtitle}</Text>
      </View>

      <View style={{ gap: t.spacing.lg }}>
        {step === "basics" ? (
          <>
            <TextField
              label="First name"
              value={firstName}
              onChangeText={setFirstName}
              maxLength={30}
              autoComplete="given-name"
              testID="onboarding-name"
            />
            <BirthdateField {...birth} onChange={setBirth} />
            <OptionGroup
              label="I am a"
              options={genders.map((g) => ({ value: g, label: genderLabels[g] }))}
              selected={gender ? [gender] : []}
              onToggle={setGender}
              testIDPrefix="gender"
            />
          </>
        ) : null}

        {step === "lookingFor" ? (
          <OptionGroup
            label="Show me"
            options={genders.map((g) => ({ value: g, label: genderPluralLabels[g] }))}
            selected={interestedIn}
            onToggle={(g) => setInterestedIn((cur) => (cur.includes(g) ? cur.filter((x) => x !== g) : [...cur, g]))}
            hint="Select all that apply."
            testIDPrefix="interested"
          />
        ) : null}

        {step === "photos" ? <PhotoManager photos={photos} /> : null}

        {step === "about" ? (
          <>
            <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter placeholder="What makes you, you?" />
            <Text variant="label" tone="muted">
              Interests
            </Text>
            <InterestPicker selected={interestIds} onChange={setInterestIds} />
          </>
        ) : null}

        {step === "location" ? (
          <>
            <TextField label="City" value={city} onChangeText={setCity} maxLength={60} placeholder="e.g. Lyon" testID="onboarding-city" />
            <LocationControl hasLocation={live.hasLocation} />
          </>
        ) : null}

        {error ? (
          <Text tone="danger" accessibilityLiveRegion="polite">
            {error}
          </Text>
        ) : null}
      </View>
    </Screen>
  );
}
