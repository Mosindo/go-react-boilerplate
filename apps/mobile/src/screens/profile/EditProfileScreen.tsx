import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/profile";
import type { Gender, MyProfile } from "../../api/types";
import { InterestPicker } from "../../components/InterestPicker";
import { PhotoManager } from "../../components/PhotoManager";
import type { AppStackParamList } from "../../navigation/types";
import { queryKeys } from "../../state/queryClient";
import { useMyProfile, useSetMyProfile } from "../../state/queries";
import { Button, ChoiceList, LoadingState, Screen, Text, TextField, showToast, spacing } from "../../ui";
import { genderLabels } from "../../utils/format";
import { locate } from "../../utils/media";
import { isValidFirstName } from "../../utils/validation";

type Props = NativeStackScreenProps<AppStackParamList, "EditProfile">;

const genderOptions = (Object.keys(genderLabels) as Gender[]).map((value) => ({ value, label: genderLabels[value] }));

export default function EditProfileScreen({ navigation }: Props) {
  const { data } = useMyProfile();
  if (!data) return <LoadingState />;
  return <EditForm profile={data} onSaved={() => navigation.goBack()} />;
}

function EditForm({ profile, onSaved }: { profile: MyProfile; onSaved: () => void }) {
  const setProfile = useSetMyProfile();
  const client = useQueryClient();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [gender, setGender] = useState<Gender | null>(profile.gender);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [interestIds, setInterestIds] = useState(profile.interests.map((i) => i.id));
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [locating, setLocating] = useState(false);

  const save = async () => {
    if (!isValidFirstName(firstName)) {
      setError("Prénom invalide (lettres uniquement).");
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const updated = await profileApi.update({ firstName: firstName.trim(), gender: gender ?? undefined, bio, jobTitle, city, interestIds });
      setProfile(updated);
      client.removeQueries({ queryKey: queryKeys.discovery });
      showToast("Profil enregistré", "success");
      onSaved();
    } catch (e) {
      setError(errorMessage(e));
      setSaving(false);
    }
  };

  const refreshLocation = async () => {
    setLocating(true);
    const position = await locate();
    if ("error" in position) {
      showToast(position.error, "error");
    } else {
      try {
        setProfile(await profileApi.updateLocation(position.latitude, position.longitude));
        client.removeQueries({ queryKey: queryKeys.discovery });
        showToast("Position mise à jour", "success");
      } catch (e) {
        showToast(errorMessage(e), "error");
      }
    }
    setLocating(false);
  };

  return (
    <Screen scroll edges={["bottom"]} footer={<Button label="Enregistrer" onPress={save} loading={saving} testID="edit-save" />}>
      <View style={styles.body}>
        <Section title="Photos">
          <PhotoManager photos={profile.photos} />
        </Section>
        <Section title="L'essentiel">
          <TextField label="Prénom" value={firstName} onChangeText={setFirstName} maxLength={40} />
          <Text variant="caption" tone="subtle">
            Âge : {profile.age} ans. La date de naissance ne peut pas être modifiée depuis l’application.
          </Text>
          <ChoiceList options={genderOptions} selected={gender ? [gender] : []} onToggle={setGender} />
        </Section>
        <Section title="À propos">
          <TextField label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500} counter testID="edit-bio" />
          <TextField label="Métier" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
          <TextField label="Ville ou quartier" value={city} onChangeText={setCity} maxLength={60} />
        </Section>
        <Section title="Centres d'intérêt">
          <InterestPicker selected={interestIds} onChange={setInterestIds} />
        </Section>
        <Section title="Position">
          <Text tone="muted">Votre position approximative (arrondie à ~1 km) sert à calculer les distances.</Text>
          <Button label="Mettre à jour ma position" variant="secondary" onPress={refreshLocation} loading={locating} />
        </Section>
        {error ? <Text tone="danger">{error}</Text> : null}
      </View>
    </Screen>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <View style={styles.section}>
      <Text variant="heading">{title}</Text>
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.xxl, paddingVertical: spacing.md },
  section: { gap: spacing.sm }
});
