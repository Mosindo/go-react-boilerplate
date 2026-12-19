import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/profile";
import { errorMessage } from "../../api/errors";
import type { Gender, OwnProfile } from "../../api/types";
import { GenderPicker, InterestPicker } from "../../components/Pickers";
import { LocationCard } from "../../components/LocationCard";
import { useInterests, useMyProfile, useProfileMutation } from "../../hooks/queries";
import { BIO_MAX, MAX_INTERESTS, firstNameProblem } from "../../lib/validation";
import type { MainScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Input, Loading, Screen, Text, showToast } from "../../ui";

function Form({ profile, onDone }: { profile: OwnProfile; onDone: () => void }) {
  const interests = useInterests();
  const update = useProfileMutation(profileApi.update);
  const [firstName, setFirstName] = useState(profile.firstName);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [bio, setBio] = useState(profile.bio);
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [interestIds, setInterestIds] = useState(profile.interests.map((i) => i.id));
  const [error, setError] = useState<string | null>(null);

  const save = async () => {
    const problem = firstNameProblem(firstName);
    if (problem) return setError(problem);
    setError(null);
    try {
      await update.mutateAsync({ firstName, jobTitle, bio, interestIds, ...(gender ? { gender } : {}) });
      showToast("Profil mis à jour", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <Screen
      scroll
      header={<Header title="Mes informations" onBack={onDone} />}
      footer={<Button label="Enregistrer" testID="edit-save" loading={update.isPending} onPress={save} />}
    >
      <View style={styles.body}>
        <Input label="Prénom" value={firstName} onChangeText={setFirstName} maxLength={40} error={error} />
        <Text tone="muted" variant="caption">
          Âge : {profile.age} ans. La date de naissance ne peut pas être modifiée ici.
        </Text>
        <Input label="Métier (facultatif)" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
        <Input
          label="Bio"
          testID="edit-bio"
          value={bio}
          onChangeText={setBio}
          multiline
          maxLength={BIO_MAX}
          showCount
        />
        <Text variant="label" tone="muted">
          Genre
        </Text>
        <GenderPicker value={gender} onChange={setGender} />
        <Text variant="label" tone="muted">
          Centres d&apos;intérêt ({interestIds.length}/{MAX_INTERESTS})
        </Text>
        {interests.data ? (
          <InterestPicker catalog={interests.data} value={interestIds} onChange={setInterestIds} />
        ) : null}
        <Text variant="label" tone="muted">
          Localisation
        </Text>
        <LocationCard hasLocation={profile.hasLocation} city={profile.city} />
      </View>
    </Screen>
  );
}

export default function EditProfileScreen({ navigation }: MainScreenProps<"EditProfile">) {
  const profile = useMyProfile();
  if (!profile.data) return <Loading />;
  return <Form profile={profile.data} onDone={navigation.goBack} />;
}

const styles = StyleSheet.create({
  body: { gap: spacing.md }
});
