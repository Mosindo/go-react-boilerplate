import { useMutation, useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/lueur";
import type { Gender, MyProfile } from "../../api/types";
import { birthdateProblem, firstNameProblem, isoToFrenchDate, parseFrenchDate } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { keys } from "../../state/queryClient";
import { useInterests, useMyProfile } from "../../state/queries";
import { spacing } from "../../theme";
import { Button, Header, LoadingState, Screen, showToast } from "../../ui";
import { AboutFields, BasicsFields } from "./components/ProfileFields";

export function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const profile = useMyProfile();
  const interests = useInterests();
  if (!profile.data || !interests.data) {
    return (
      <Screen>
        <Header title="Mes informations" onBack={navigation.goBack} />
        <LoadingState />
      </Screen>
    );
  }
  return <EditProfileForm profile={profile.data} catalog={interests.data} onDone={navigation.goBack} />;
}

function EditProfileForm({ profile, catalog, onDone }: { profile: MyProfile; catalog: { id: number; slug: string; label: string }[]; onDone: () => void }) {
  const qc = useQueryClient();
  const [form, setForm] = useState({
    firstName: profile.firstName,
    birthdate: isoToFrenchDate(profile.birthdate),
    gender: profile.gender as Gender | null,
    bio: profile.bio,
    city: profile.city,
    interestIds: profile.interests.map((i) => i.id)
  });
  const [submitted, setSubmitted] = useState(false);
  const errors = {
    firstName: firstNameProblem(form.firstName),
    birthdate: birthdateProblem(form.birthdate),
    gender: form.gender ? null : "Choisissez une option."
  };

  const mutation = useMutation({
    mutationFn: () =>
      profileApi.update({
        firstName: form.firstName,
        birthdate: parseFrenchDate(form.birthdate) ?? "",
        gender: form.gender as Gender,
        bio: form.bio,
        city: form.city,
        interestIds: form.interestIds
      }),
    onSuccess: (saved) => {
      qc.setQueryData(keys.profile, saved);
      showToast("Profil mis à jour.", "success");
      onDone();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const save = () => {
    setSubmitted(true);
    if (errors.firstName || errors.birthdate || errors.gender) return;
    mutation.mutate();
  };

  return (
    <Screen scroll footer={<Button label="Enregistrer" onPress={save} loading={mutation.isPending} testID="edit-profile-save" />}>
      <Header title="Mes informations" onBack={onDone} />
      <View style={styles.form}>
        <BasicsFields
          firstName={form.firstName}
          birthdate={form.birthdate}
          gender={form.gender}
          onChange={(p) => setForm((f) => ({ ...f, ...p }))}
          errors={submitted ? errors : {}}
        />
        <AboutFields bio={form.bio} city={form.city} interestIds={form.interestIds} catalog={catalog} onChange={(p) => setForm((f) => ({ ...f, ...p }))} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.lg, marginTop: spacing.sm } });
