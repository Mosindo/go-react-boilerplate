import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import type { Gender, LookingFor, MyProfile } from "../../api/types";
import { useInterests, useMyProfile, useSaveProfile } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, LoadingState, Screen, Text, TextField, showToast } from "../../ui";
import { firstNameError, parseBirthDate, splitIsoDate, type BirthDateParts } from "../../utils/validation";
import { BirthDateField, GenderPicker, InterestPicker, LookingForPicker } from "./ProfileFields";

type Props = NativeStackScreenProps<AppStackParamList, "EditProfile">;

export function EditProfileScreen({ navigation }: Props) {
  const profile = useMyProfile().data?.profile;
  if (!profile) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  return <EditProfileForm profile={profile} onDone={() => navigation.goBack()} />;
}

function EditProfileForm({ profile, onDone }: { profile: MyProfile; onDone: () => void }) {
  const save = useSaveProfile();
  const interests = useInterests();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [birth, setBirth] = useState<BirthDateParts>(splitIsoDate(profile.birthDate));
  const [gender, setGender] = useState<Gender>(profile.gender);
  const [lookingFor, setLookingFor] = useState<LookingFor>(profile.lookingFor);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [selected, setSelected] = useState(profile.interests.map((i) => i.slug));
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    const birthDate = parseBirthDate(birth);
    const problem = firstNameError(firstName) ?? birthDate.error ?? null;
    setError(problem);
    if (problem || !birthDate.iso) {
      return;
    }
    try {
      await save.mutateAsync({
        firstName: firstName.trim(),
        birthDate: birthDate.iso,
        gender,
        bio,
        jobTitle,
        city,
        lookingFor,
        interestedIn: profile.interestedIn,
        ageMin: profile.ageMin,
        ageMax: profile.ageMax,
        maxDistanceKm: profile.maxDistanceKm,
        interests: selected
      });
      showToast("Profil mis à jour.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <Screen scroll keyboard contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Modifier mon profil" back />
      </View>
      <TextField label="Prénom" value={firstName} onChangeText={setFirstName} maxLength={40} />
      <BirthDateField value={birth} onChange={setBirth} />
      <Text variant="heading">Je suis</Text>
      <GenderPicker value={gender} onChange={setGender} />
      <Text variant="heading">Je cherche</Text>
      <LookingForPicker value={lookingFor} onChange={setLookingFor} />
      <TextField testID="edit-bio" label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter />
      <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
      <TextField label="Ville ou quartier" value={city} onChangeText={setCity} maxLength={60} />
      <Text variant="heading">Centres d’intérêt</Text>
      {interests.data ? <InterestPicker interests={interests.data} selected={selected} onChange={setSelected} /> : null}
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button testID="edit-save" label="Enregistrer" onPress={submit} loading={save.isPending} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 640, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg }
});
