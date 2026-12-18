import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { saveProfile } from "../../api/profile";
import type { Gender, MyProfile } from "../../api/types";
import { BirthdateInput } from "../../components/BirthdateInput";
import { GenderSelect } from "../../components/GenderPicker";
import { InterestPicker } from "../../components/InterestPicker";
import { useMyProfile } from "../../hooks/queries";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import type { AppScreenProps } from "../../navigation/types";
import { showToast } from "../../shared/feedback";
import { Button, Input, LoadingState, Notice, Screen, Text } from "../../shared/ui";
import { genderLabels } from "../../utils/format";
import { parseBirthdate, splitBirthdate, validateFirstName } from "../../utils/validation";

function Form({ profile, onSaved }: { profile: MyProfile; onSaved: () => void }) {
  const [firstName, setFirstName] = useState(profile.firstName);
  const [birth, setBirth] = useState(splitBirthdate(profile.birthdate));
  const [gender, setGender] = useState<Gender>(profile.gender);
  const [bio, setBio] = useState(profile.bio);
  const [jobTitle, setJobTitle] = useState(profile.jobTitle);
  const [city, setCity] = useState(profile.city);
  const [interestIds, setInterestIds] = useState(profile.interests.map((i) => i.id));
  const [errors, setErrors] = useState<Record<string, string | null>>({});

  const mutation = useMutation({
    mutationFn: saveProfile,
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.myProfile, saved);
      showToast("Profil mis à jour.", "success");
      onSaved();
    },
    onError: (err: Error) => setErrors({ form: err.message })
  });

  function submit() {
    const birthResult = parseBirthdate(birth);
    const next = { firstName: validateFirstName(firstName), birth: birthResult.error ?? null };
    setErrors(next);
    if (next.firstName || next.birth || !birthResult.iso) return;
    mutation.mutate({ firstName, birthdate: birthResult.iso, gender, bio, jobTitle, city, interestIds });
  }

  return (
    <Screen
      edges={["left", "right"]}
      footer={
        <Button
          label="Enregistrer"
          loading={mutation.isPending}
          onPress={submit}
          style={{ width: "100%", maxWidth: 560 }}
          testID="edit-save"
        />
      }
      scroll
      testID="edit-profile-screen"
    >
      {errors.form ? <Notice message={errors.form} tone="danger" /> : null}
      <Input error={errors.firstName} label="Prénom" maxLength={40} onChangeText={setFirstName} value={firstName} />
      <BirthdateInput error={errors.birth} onChange={setBirth} value={birth} />
      <GenderSelect label="Je suis" labels={genderLabels} onChange={setGender} testIDPrefix="edit-gender" value={gender} />
      <Input
        hint={`${bio.length}/500`}
        label="Bio"
        maxLength={500}
        multiline
        onChangeText={setBio}
        testID="edit-bio"
        value={bio}
      />
      <Input label="Métier" maxLength={80} onChangeText={setJobTitle} value={jobTitle} />
      <Input label="Ville ou quartier" maxLength={80} onChangeText={setCity} value={city} />
      <Text variant="heading">Centres d’intérêt</Text>
      <InterestPicker onChange={setInterestIds} value={interestIds} />
    </Screen>
  );
}

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const { data } = useMyProfile();
  if (!data) return <LoadingState />;
  return <Form onSaved={() => navigation.goBack()} profile={data} />;
}
