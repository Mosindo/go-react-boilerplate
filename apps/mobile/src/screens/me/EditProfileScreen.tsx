import React, { useState } from "react";
import { StyleSheet } from "react-native";
import { errorMessage } from "../../api/client";
import { saveProfile } from "../../api/profile";
import {
  AboutFields,
  BasicsFields,
  initialProfileForm,
  toProfileInput,
  validateAbout,
  validateBasics,
  type ProfileErrors,
  type ProfileFormState
} from "../../features/profile/ProfileForm";
import { useMyProfile, useProfileMutation } from "../../features/profile/hooks";
import type { AppScreenProps } from "../../navigation/types";
import { Button, LoadingState, Screen, SectionTitle, useToast } from "../../ui";

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const query = useMyProfile();
  const toast = useToast();
  const [form, setForm] = useState<ProfileFormState | null>(null);
  const [errors, setErrors] = useState<ProfileErrors>({});
  const mutation = useProfileMutation(saveProfile);

  const current = form ?? (query.data ? initialProfileForm(query.data.profile) : null);
  if (!current) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  const update = (patch: Partial<ProfileFormState>) => setForm({ ...current, ...patch });

  const save = async () => {
    const e = { ...validateBasics(current), ...validateAbout(current) };
    setErrors(e);
    if (Object.keys(e).length) return;
    try {
      await mutation.mutateAsync(toProfileInput(current));
      toast.show("Profil mis à jour.", "success");
      navigation.goBack();
    } catch (error) {
      toast.show(errorMessage(error), "error");
    }
  };

  return (
    <Screen
      scroll
      keyboard
      edges={["left", "right", "bottom"]}
      contentStyle={styles.content}
      footer={
        <Button label="Enregistrer" onPress={() => void save()} loading={mutation.isPending} style={styles.footer} />
      }
    >
      <SectionTitle>Informations</SectionTitle>
      <BasicsFields form={current} errors={errors} onChange={update} />
      <SectionTitle>À propos</SectionTitle>
      <AboutFields form={current} errors={errors} onChange={update} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  footer: { margin: 16 }
});
