import { useNavigation } from "@react-navigation/native";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, OwnProfile, RelationshipGoal } from "../../api/types";
import { useOwnProfile, useSetProfile } from "../../hooks/queries";
import { Button, Chip, LoadingState, Screen, Text, TextField, TopBar, showToast } from "../../ui";
import { genderLabels, goalLabels } from "../../utils/format";
import { firstNameProblem, parseBirthdate, splitIsoDate } from "../../utils/validation";

export default function EditProfileScreen() {
  const profile = useOwnProfile();
  if (!profile.data) {
    return (
      <Screen>
        <TopBar back title="Mon profil" />
        <LoadingState />
      </Screen>
    );
  }
  return <EditProfileForm profile={profile.data} />;
}

function EditProfileForm({ profile }: { profile: OwnProfile }) {
  const navigation = useNavigation();
  const setProfile = useSetProfile();
  const birth = splitIsoDate(profile.birthdate);
  const [firstName, setFirstName] = useState(profile.firstName);
  const [day, setDay] = useState(birth.day);
  const [month, setMonth] = useState(birth.month);
  const [year, setYear] = useState(birth.year);
  const [gender, setGender] = useState<Gender>(profile.gender);
  const [goal, setGoal] = useState<RelationshipGoal>(profile.relationshipGoal);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const save = async () => {
    const nameProblem = firstNameProblem(firstName);
    const parsed = parseBirthdate(day, month, year);
    if (nameProblem) return setError(nameProblem);
    if (!parsed.ok) return setError(parsed.error);
    setSaving(true);
    setError(null);
    try {
      setProfile(
        await profileApi.upsert({ firstName: firstName.trim(), birthdate: parsed.iso, gender, bio, jobTitle, relationshipGoal: goal, city })
      );
      showToast("Profil mis à jour.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Screen scroll keyboard footer={<Button label="Enregistrer" onPress={save} loading={saving} size="lg" testID="edit-save" />}>
      <TopBar back title="Mon profil" />
      <View style={styles.form}>
        <TextField label="Prénom" value={firstName} onChangeText={setFirstName} maxLength={40} />
        <Text variant="label" weight="semibold">
          Date de naissance (privée)
        </Text>
        <View style={styles.row}>
          <View style={styles.flex}>
            <TextField
              value={day}
              onChangeText={(v) => setDay(v.replace(/\D/g, "").slice(0, 2))}
              keyboardType="number-pad"
              accessibilityLabel="Jour"
            />
          </View>
          <View style={styles.flex}>
            <TextField
              value={month}
              onChangeText={(v) => setMonth(v.replace(/\D/g, "").slice(0, 2))}
              keyboardType="number-pad"
              accessibilityLabel="Mois"
            />
          </View>
          <View style={styles.flexWide}>
            <TextField
              value={year}
              onChangeText={(v) => setYear(v.replace(/\D/g, "").slice(0, 4))}
              keyboardType="number-pad"
              accessibilityLabel="Année"
            />
          </View>
        </View>
        <Text variant="label" weight="semibold">
          Je suis
        </Text>
        <View style={styles.chips}>
          {(Object.keys(genderLabels) as Gender[]).map((g) => (
            <Chip key={g} label={genderLabels[g]} selected={gender === g} onPress={() => setGender(g)} />
          ))}
        </View>
        <Text variant="label" weight="semibold">
          Je cherche
        </Text>
        <View style={styles.chips}>
          {(Object.keys(goalLabels) as RelationshipGoal[]).map((g) => (
            <Chip key={g} label={goalLabels[g]} selected={goal === g} onPress={() => setGoal(g)} />
          ))}
        </View>
        <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter testID="edit-bio" />
        <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={80} />
        <TextField label="Ville affichée" value={city} onChangeText={setCity} maxLength={80} />
        {error ? <Text tone="danger">{error}</Text> : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 14, paddingBottom: 16 },
  row: { flexDirection: "row", gap: 10 },
  flex: { flex: 1 },
  flexWide: { flex: 1.6 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
