import React, { useState } from "react";
import { View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../api/hooks";
import { profileApi } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Gender, MyProfile, RelationshipGoal } from "../../api/types";
import { BirthdateField } from "../../components/BirthdateField";
import { InterestPicker } from "../../components/InterestPicker";
import { LocationControl } from "../../components/LocationControl";
import { OptionGroup } from "../../components/OptionGroup";
import { genderLabels, goalLabels } from "../../lib/format";
import { parseBirthdate, splitIsoDate } from "../../lib/validation";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, ErrorState, LoadingState, Screen, Text, TextField, toast } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "EditProfile">;

export function EditProfileScreen(props: Props) {
  const profile = useMyProfile();
  if (profile.isLoading) {
    return <LoadingState />;
  }
  if (!profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  return <EditProfileForm {...props} profile={profile.data} />;
}

function EditProfileForm({ navigation, profile }: Props & { profile: MyProfile }) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [birth, setBirth] = useState(splitIsoDate(profile.birthdate));
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [height, setHeight] = useState(profile.heightCm ? String(profile.heightCm) : "");
  const [goal, setGoal] = useState<RelationshipGoal | null>(profile.relationshipGoal);
  const [interestIds, setInterestIds] = useState(profile.interests.map((i) => i.id));
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const save = async () => {
    const parsed = parseBirthdate(birth.day, birth.month, birth.year);
    if (!firstName.trim()) {
      return setError("Your first name is required.");
    }
    if (!parsed.ok) {
      return setError(parsed.error);
    }
    if (!gender) {
      return setError("Choose how you identify.");
    }
    const heightCm = height ? Number(height) : null;
    if (heightCm !== null && (!Number.isInteger(heightCm) || heightCm < 120 || heightCm > 230)) {
      return setError("Height must be between 120 and 230 cm.");
    }
    setBusy(true);
    setError(null);
    try {
      await Promise.all([
        profileApi.update({
          firstName: firstName.trim(),
          birthdate: parsed.iso,
          gender,
          bio: bio.trim(),
          jobTitle: jobTitle.trim(),
          heightCm,
          relationshipGoal: goal,
          city: city.trim()
        }),
        profileApi.setInterests(interestIds)
      ]);
      await queryClient.invalidateQueries({ queryKey: queryKeys.profile });
      toast("Profile saved.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]} footer={<Button label="Save" onPress={save} loading={busy} testID="edit-profile-save" />}>
      <View style={{ gap: t.spacing.lg, paddingTop: t.spacing.md }}>
        <TextField label="First name" value={firstName} onChangeText={setFirstName} maxLength={30} />
        <BirthdateField {...birth} onChange={setBirth} />
        <OptionGroup
          label="I am a"
          options={(["woman", "man", "nonbinary"] as Gender[]).map((g) => ({ value: g, label: genderLabels[g] }))}
          selected={gender ? [gender] : []}
          onToggle={setGender}
        />
        <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter />
        <TextField label="Job title" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
        <TextField label="City" value={city} onChangeText={setCity} maxLength={60} />
        <TextField
          label="Height (cm)"
          value={height}
          onChangeText={(v) => setHeight(v.replace(/\D/g, "").slice(0, 3))}
          keyboardType="number-pad"
          placeholder="Optional"
        />
        <OptionGroup
          label="Looking for"
          options={(Object.keys(goalLabels) as RelationshipGoal[]).map((g) => ({ value: g, label: goalLabels[g] }))}
          selected={goal ? [goal] : []}
          onToggle={(g) => setGoal((cur) => (cur === g ? null : g))}
        />
        <Text variant="label" tone="muted">
          Interests
        </Text>
        <InterestPicker selected={interestIds} onChange={setInterestIds} />
        <Text variant="label" tone="muted">
          Location
        </Text>
        <LocationControl hasLocation={profile.hasLocation} />
        {error ? <Text tone="danger">{error}</Text> : null}
      </View>
    </Screen>
  );
}
