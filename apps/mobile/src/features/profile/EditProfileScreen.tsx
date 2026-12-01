import React, { useState } from "react";
import { StyleSheet } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { saveProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Gender, MyProfile, OwnProfile, RelationshipGoal } from "../../api/types";
import { isValidFirstName } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Card, Header, LoadingState, Screen, Text, TextField, showToast } from "../../ui";
import { PhotoManager } from "./PhotoManager";
import { GenderSelect, GoalSelect, InterestPicker } from "./ProfileFields";

export function EditProfileScreen({ navigation }: RootScreenProps<"EditProfile">) {
  const query = useMyProfile();
  if (!query.data?.profile) return <LoadingState />;
  return <EditForm onDone={() => navigation.goBack()} profile={query.data.profile} />;
}

function EditForm({ profile, onDone }: { profile: OwnProfile; onDone: () => void }) {
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const [firstName, setFirstName] = useState(profile.firstName);
  const [gender, setGender] = useState<Gender>(profile.gender);
  const [goal, setGoal] = useState<RelationshipGoal>(profile.relationshipGoal);
  const [bio, setBio] = useState(profile.bio);
  const [occupation, setOccupation] = useState(profile.occupation);
  const [city, setCity] = useState(profile.city);
  const [interests, setInterests] = useState(profile.interests.map((i) => i.slug));
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const photos = useMyProfile().data?.profile?.photos ?? profile.photos;

  const save = async () => {
    if (!isValidFirstName(firstName)) {
      setError("Indiquez un prénom valide.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const saved = await saveProfile({
        firstName: firstName.trim(),
        birthdate: profile.birthdate,
        gender,
        bio,
        occupation,
        relationshipGoal: goal,
        city,
        interests
      });
      queryClient.setQueryData<MyProfile>(queryKeys.myProfile, saved);
      showToast("Profil enregistré.", "success");
      onDone();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={
        <>
          {error ? <Text color="danger">{error}</Text> : null}
          <Button label="Enregistrer" loading={busy} onPress={save} testID="edit-save" />
        </>
      }
      scroll
    >
      <Header onBack={onDone} title="Modifier mon profil" />
      <Card title="Photos">
        <PhotoManager photos={photos} />
        <Text color="textSubtle" variant="caption">
          Touchez une photo pour la remplacer, la supprimer ou en faire votre photo principale.
        </Text>
      </Card>
      <Card title="L'essentiel">
        <TextField label="Prénom" maxLength={40} onChangeText={setFirstName} value={firstName} />
        <Text color="textMuted" variant="caption">
          {profile.age} ans · la date de naissance ne peut pas être modifiée.
        </Text>
      </Card>
      <Card title="À propos">
        <TextField counter label="Bio" maxLength={500} multiline onChangeText={setBio} value={bio} />
        <TextField label="Métier" maxLength={80} onChangeText={setOccupation} value={occupation} />
        <TextField label="Ville" maxLength={80} onChangeText={setCity} value={city} />
      </Card>
      <Card title="Centres d'intérêt">
        <InterestPicker onChange={setInterests} value={interests} />
      </Card>
      <Card title="Je suis">
        <GenderSelect onChange={setGender} value={gender} />
      </Card>
      <Card title="Je recherche">
        <GoalSelect onChange={setGoal} value={goal} />
      </Card>
      <Text style={styles.spacer}> </Text>
    </Screen>
  );
}

const makeStyles = (t: Theme) => StyleSheet.create({ spacer: { height: t.spacing.md } });
