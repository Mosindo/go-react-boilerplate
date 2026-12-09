import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, OwnProfileResponse } from "../../api/types";
import { InterestPicker } from "../../components/InterestPicker";
import { GENDER_LABELS } from "../../lib/format";
import { MAX_BIO, validateFirstName } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { setOwnProfile, useOwnProfile } from "../../state/hooks";
import { spacing } from "../../theme";
import { Button, Chip, LoadingState, Screen, Text, TextField, showToast } from "../../ui";

const GENDERS: Gender[] = ["woman", "man", "nonbinary"];

function Form({ data, onDone }: { data: OwnProfileResponse; onDone: () => void }) {
  const p = data.profile!;
  const [firstName, setFirstName] = useState(p.firstName);
  const [gender, setGender] = useState<Gender>(p.gender);
  const [bio, setBio] = useState(p.bio);
  const [jobTitle, setJobTitle] = useState(p.jobTitle);
  const [city, setCity] = useState(p.city);
  const [interests, setInterests] = useState(data.interests.map((i) => i.slug));
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function save() {
    const nameError = validateFirstName(firstName);
    if (nameError) {
      setError(nameError);
      return;
    }
    setSaving(true);
    try {
      setOwnProfile(await profileApi.update({ firstName, birthdate: p.birthdate, gender, bio, jobTitle, city, interests }));
      showToast("Profil mis à jour.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  }

  return (
    <Screen footer={<Button label="Enregistrer" loading={saving} onPress={save} testID="edit-save" />} scroll>
      <TextField error={error} label="Prénom" onChangeText={setFirstName} value={firstName} />
      <Text tone="subtle" variant="caption">
        Âge : {p.age} ans. La date de naissance ne peut pas être modifiée.
      </Text>
      <Text variant="label">Je suis</Text>
      <View style={styles.chips}>
        {GENDERS.map((g) => (
          <Chip key={g} label={GENDER_LABELS[g]} onPress={() => setGender(g)} selected={gender === g} />
        ))}
      </View>
      <TextField
        hint={`${bio.length}/${MAX_BIO}`}
        label="Bio"
        maxLength={MAX_BIO}
        multiline
        onChangeText={setBio}
        testID="edit-bio"
        value={bio}
      />
      <TextField label="Métier" maxLength={80} onChangeText={setJobTitle} value={jobTitle} />
      <TextField label="Ville" maxLength={80} onChangeText={setCity} value={city} />
      <Text variant="label">Centres dâintérêt</Text>
      <InterestPicker onChange={setInterests} value={interests} />
    </Screen>
  );
}

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const { data } = useOwnProfile();
  if (!data?.profile) {
    return <LoadingState />;
  }
  return <Form data={data} onDone={() => navigation.goBack()} />;
}

const styles = StyleSheet.create({
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
