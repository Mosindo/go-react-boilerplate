import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { OwnProfile } from "../../api/types";
import type { RootScreenProps } from "../../navigation/types";
import { isValidFirstName } from "../../lib/validation";
import { useTheme } from "../../theme";
import { Button, ErrorState, Header, Loading, Screen, Text, TextField, showToast } from "../../ui";
import { BirthdateField, GenderField, GoalField, InterestedInField, InterestsField, partsFromIso } from "./fields";
import { useInterests, useOwnProfile, useSaveProfile } from "./hooks";

export function EditProfileScreen({ navigation }: RootScreenProps<"EditProfile">) {
  const profile = useOwnProfile();
  if (profile.isLoading) {
    return <Loading />;
  }
  if (!profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  return <EditProfileForm onDone={() => navigation.goBack()} profile={profile.data} />;
}

function EditProfileForm({ profile, onDone }: { profile: OwnProfile; onDone: () => void }) {
  const { spacing } = useTheme();
  const interests = useInterests();
  const save = useSaveProfile();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [gender, setGender] = useState(profile.gender);
  const [interestedIn, setInterestedIn] = useState(profile.preferences.interestedIn);
  const [goal, setGoal] = useState(profile.relationshipGoal);
  const [bio, setBio] = useState(profile.bio);
  const [occupation, setOccupation] = useState(profile.occupation);
  const [selected, setSelected] = useState(profile.interests.map((i) => i.slug));
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    if (!isValidFirstName(firstName)) {
      setError("Indiquez votre prénom (lettres uniquement).");
      return;
    }
    if (interestedIn.length === 0) {
      setError("Choisissez qui vous souhaitez rencontrer.");
      return;
    }
    setError(null);
    try {
      await save.mutateAsync({ firstName: firstName.trim(), birthdate: profile.birthdate, gender, bio: bio.trim(), occupation: occupation.trim(), relationshipGoal: goal, interests: selected, interestedIn });
      showToast("Profil enregistré.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <Screen
      footer={
        <View style={{ gap: spacing.xs, maxWidth: 640, width: "100%", alignSelf: "center" }}>
          {error ? <Text tone="danger">{error}</Text> : null}
          <Button label="Enregistrer" loading={save.isPending} onPress={submit} />
        </View>
      }
      scroll
    >
      <Header onBack={onDone} title="Modifier mon profil" />
      <View style={{ gap: spacing.lg, maxWidth: 640, width: "100%", alignSelf: "center" }}>
        <TextField label="Prénom" maxLength={40} onChangeText={setFirstName} value={firstName} />
        <BirthdateField locked onChange={() => undefined} value={partsFromIso(profile.birthdate)} />
        <GenderField onChange={setGender} value={gender} />
        <InterestedInField onChange={setInterestedIn} value={interestedIn} />
        <GoalField onChange={setGoal} value={goal} />
        <TextField counter label="Bio" maxLength={500} multiline onChangeText={setBio} value={bio} />
        <TextField label="Profession" maxLength={60} onChangeText={setOccupation} value={occupation} />
        {interests.data ? <InterestsField catalog={interests.data} onChange={setSelected} value={selected} /> : <Loading />}
      </View>
    </Screen>
  );
}
