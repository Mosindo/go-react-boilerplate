import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/endpoints";
import type { Gender, MyProfile, RelationshipGoal } from "../../api/types";
import { GenderPicker, GoalPicker, InterestPicker } from "../../components/Pickers";
import { errorMessage } from "../../lib/errors";
import { isoToFrench, validateFirstName } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient } from "../../state/AuthProvider";
import { keys, useInterests, useMyProfile } from "../../state/queries";
import { showToast } from "../../state/toast";
import { Banner, Button, Header, Loading, Screen, Text, TextField } from "../../ui";

export function EditProfileScreen({ navigation }: RootScreenProps<"EditProfile">) {
  const profile = useMyProfile();
  if (!profile.data) {
    return (
      <Screen>
        <Header onBack={navigation.goBack} title="Modifier mon profil" />
        <Loading />
      </Screen>
    );
  }
  return <Form profile={profile.data} onDone={navigation.goBack} />;
}

function Form({ profile, onDone }: { profile: MyProfile; onDone: () => void }) {
  const interests = useInterests();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [gender, setGender] = useState<Gender>(profile.gender);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [goal, setGoal] = useState<RelationshipGoal>(profile.relationshipGoal);
  const [interestIds, setInterestIds] = useState(profile.interests.map((i) => i.id));
  const [touched, setTouched] = useState(false);

  const save = useMutation({
    mutationFn: () =>
      profileApi.save({ firstName, birthdate: profile.birthdate, gender, bio, jobTitle, city, relationshipGoal: goal, interestIds }),
    onSuccess: (updated) => {
      queryClient.setQueryData(keys.profile, updated);
      showToast("Profil mis à jour.", { tone: "success" });
      onDone();
    }
  });

  return (
    <Screen scroll keyboard>
      <Header onBack={onDone} title="Modifier mon profil" />
      <View style={styles.form}>
        {save.error ? <Banner message={errorMessage(save.error)} /> : null}
        <TextField
          label="Prénom"
          value={firstName}
          onChangeText={setFirstName}
          maxLength={40}
          error={touched ? validateFirstName(firstName) : null}
        />
        <TextField
          label="Date de naissance"
          value={isoToFrench(profile.birthdate)}
          editable={false}
          hint="La date de naissance ne peut pas être modifiée."
        />
        <View style={styles.field}>
          <Text variant="label" tone="muted">
            Je suis
          </Text>
          <GenderPicker value={gender} onChange={setGender} />
        </View>
        <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} maxLengthCounter={500} />
        <TextField label="Profession" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
        <TextField label="Ville" value={city} onChangeText={setCity} maxLength={80} />
        <View style={styles.field}>
          <Text variant="label" tone="muted">
            Je recherche
          </Text>
          <GoalPicker value={goal} onChange={setGoal} />
        </View>
        <View style={styles.field}>
          <Text variant="label" tone="muted">
            Centres d’intérêt
          </Text>
          <InterestPicker all={interests.data ?? []} value={interestIds} onChange={setInterestIds} />
        </View>
        <Button
          label="Enregistrer"
          loading={save.isPending}
          onPress={() => {
            setTouched(true);
            if (!validateFirstName(firstName)) save.mutate();
          }}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 18, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" },
  field: { gap: 10 }
});
