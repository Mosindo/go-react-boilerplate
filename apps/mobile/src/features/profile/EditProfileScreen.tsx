import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Gender, RelationshipGoal } from "../../api/types";
import { genderLabels, genders, goalLabels, relationshipGoals } from "../../lib/labels";
import { parseBirthdate, splitIsoDate, validateFirstName, type BirthdateParts } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { useMyProfile, useSaveProfile } from "../../state/profile";
import { useTheme } from "../../theme";
import { Button, Chip, ChipRow, Header, LoadingState, Screen, SectionTitle, TextField, showToast } from "../../ui";
import { BirthdateInput } from "./BirthdateInput";
import { InterestPicker } from "./InterestPicker";
import { PhotoGrid } from "./PhotoGrid";

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const me = useMyProfile();
  const p = me.data?.profile;
  if (!me.data || !p) {
    return (
      <Screen>
        <Header back title="Modifier mon profil" />
        <LoadingState />
      </Screen>
    );
  }
  return <EditProfileForm key={p.birthdate} onSaved={() => navigation.goBack()} />;
}

function EditProfileForm({ onSaved }: { onSaved: () => void }) {
  const me = useMyProfile();
  const save = useSaveProfile();
  const { spacing } = useTheme();
  const p = me.data!.profile!;
  const [firstName, setFirstName] = useState(p.firstName);
  const [birth, setBirth] = useState<BirthdateParts>(splitIsoDate(p.birthdate));
  const [gender, setGender] = useState<Gender>(p.gender);
  const [bio, setBio] = useState(p.bio);
  const [jobTitle, setJobTitle] = useState(p.jobTitle);
  const [education, setEducation] = useState(p.education);
  const [city, setCity] = useState(p.city);
  const [height, setHeight] = useState(p.heightCm ? String(p.heightCm) : "");
  const [goal, setGoal] = useState<RelationshipGoal | null>(p.relationshipGoal);
  const [interestIds, setInterestIds] = useState(p.interests.map((i) => i.id));
  const [errors, setErrors] = useState<Record<string, string | null>>({});

  async function submit() {
    const birthResult = parseBirthdate(birth);
    const heightValue = height.trim() ? Number(height) : null;
    const next: Record<string, string | null> = {
      firstName: validateFirstName(firstName),
      birthdate: "error" in birthResult ? birthResult.error : null,
      height: heightValue !== null && (!Number.isInteger(heightValue) || heightValue < 120 || heightValue > 230) ? "Entre 120 et 230 cm." : null
    };
    setErrors(next);
    if (Object.values(next).some(Boolean) || "error" in birthResult) return;
    try {
      await save.mutateAsync({
        firstName: firstName.trim(),
        birthdate: birthResult.iso,
        gender,
        bio,
        jobTitle,
        education,
        city,
        heightCm: heightValue,
        relationshipGoal: goal,
        interestIds
      });
      showToast("Profil enregistré", "success");
      onSaved();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  return (
    <Screen
      scroll
      keyboard
      testID="edit-profile-screen"
      footer={<Button label="Enregistrer" onPress={() => void submit()} loading={save.isPending} testID="edit-save" />}
    >
      <Header back title="Modifier mon profil" />
      <View style={{ maxWidth: 560, width: "100%", alignSelf: "center", gap: spacing.md }}>
        <SectionTitle>Photos</SectionTitle>
        <PhotoGrid photos={me.data!.photos} />
        <SectionTitle>Essentiel</SectionTitle>
        <TextField label="Prénom" value={firstName} onChangeText={setFirstName} error={errors.firstName} maxLength={40} />
        <BirthdateInput value={birth} onChange={setBirth} error={errors.birthdate} />
        <ChipRow>
          {genders.map((g) => (
            <Chip key={g} label={genderLabels[g]} selected={gender === g} onPress={() => setGender(g)} />
          ))}
        </ChipRow>
        <SectionTitle>À propos</SectionTitle>
        <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter testID="edit-bio" />
        <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
        <TextField label="Études" value={education} onChangeText={setEducation} maxLength={80} />
        <TextField label="Ville ou quartier (affiché tel quel)" value={city} onChangeText={setCity} maxLength={60} hint="Facultatif. Restez vague si vous préférez." />
        <TextField
          label="Taille (cm)"
          value={height}
          onChangeText={(v) => setHeight(v.replace(/\D/g, "").slice(0, 3))}
          keyboardType="number-pad"
          error={errors.height}
        />
        <SectionTitle>Ce que je recherche</SectionTitle>
        <ChipRow>
          {relationshipGoals.map((g) => (
            <Chip key={g} label={goalLabels[g]} selected={goal === g} onPress={() => setGoal(goal === g ? null : g)} />
          ))}
        </ChipRow>
        <SectionTitle>Centres d’intérêt</SectionTitle>
        <InterestPicker selected={interestIds} onChange={setInterestIds} />
      </View>
    </Screen>
  );
}
