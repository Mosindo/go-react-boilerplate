import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { useInterests, useMe, useSetMe } from "../../hooks/queries";
import { firstNameProblem } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Header, LoadingState, Screen, Text, TextField, toast } from "../../ui";
import { AboutFields, GenderPicker, InterestsPicker, draftToInput, type AboutDraft } from "./fields";

export function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const me = useMe();
  if (!me.data?.profile) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  return <EditProfileForm onDone={() => navigation.goBack()} />;
}

function EditProfileForm({ onDone }: { onDone: () => void }) {
  const { spacing } = useTheme();
  const me = useMe();
  const setMe = useSetMe();
  const interests = useInterests();
  const profile = me.data!.profile!;
  const [draft, setDraft] = useState<AboutDraft>({
    firstName: profile.firstName,
    gender: profile.gender,
    bio: profile.bio,
    jobTitle: profile.jobTitle,
    height: profile.heightCm ? String(profile.heightCm) : "",
    relationshipGoal: profile.relationshipGoal,
    city: profile.city,
    interests: profile.interests.map((i) => i.slug)
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const save = async () => {
    const nameError = firstNameProblem(draft.firstName);
    if (nameError) return setError(nameError);
    setBusy(true);
    setError(null);
    try {
      setMe(await profileApi.update(draftToInput(draft, profile.birthdate)));
      toast("Profil mis à jour.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll footer={<Button label="Enregistrer" loading={busy} onPress={save} />}>
      <Header title="Modifier mon profil" onBack={onDone} />
      <View style={{ gap: spacing.xl, paddingTop: spacing.sm }}>
        <TextField label="Prénom" value={draft.firstName} onChangeText={(firstName) => setDraft((d) => ({ ...d, firstName }))} maxLength={40} />
        <Text variant="caption" tone="subtle">
          Âge : {profile.age} ans (la date de naissance ne peut pas être modifiée).
        </Text>
        <GenderPicker value={draft.gender} onChange={(gender) => setDraft((d) => ({ ...d, gender }))} />
        <AboutFields draft={draft} onChange={(patch) => setDraft((d) => ({ ...d, ...patch }))} />
        <InterestsPicker catalog={interests.data} selected={draft.interests} onChange={(slugs) => setDraft((d) => ({ ...d, interests: slugs }))} />
        {error ? <Text tone="danger">{error}</Text> : null}
      </View>
    </Screen>
  );
}
