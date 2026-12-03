import React, { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import { useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { AppText, Button, Header, LoadingState, Screen, showToast } from "../../ui";
import { BasicsForm, basicsFromIso, validateBasics, type BasicsValue } from "./BasicsForm";
import { InterestPicker } from "./InterestPicker";

type Props = NativeStackScreenProps<MainStackParamList, "EditProfile">;

export default function EditProfileScreen({ navigation }: Props) {
  const me = useMe().data;
  if (!me?.profile) {
    return <LoadingState />;
  }
  return (
    <EditForm
      initial={basicsFromIso(me.profile.firstName, me.profile.birthdate, me.profile.gender, me.profile.bio)}
      interests={me.profile.interests.map((i) => i.slug)}
      birthdate={me.profile.birthdate}
      onDone={navigation.goBack}
    />
  );
}

function EditForm({
  initial,
  interests: initialInterests,
  birthdate,
  onDone
}: {
  initial: BasicsValue;
  interests: string[];
  birthdate: string;
  onDone: () => void;
}) {
  const queryClient = useQueryClient();
  const [basics, setBasics] = useState(initial);
  const [interests, setInterests] = useState(initialInterests);
  const [showErrors, setShowErrors] = useState(false);

  const save = useMutation({
    mutationFn: () =>
      profileApi.updateProfile({
        firstName: basics.firstName.trim(),
        birthdate,
        gender: basics.gender ?? "",
        bio: basics.bio,
        interests
      }),
    onSuccess: (next) => {
      queryClient.setQueryData(queryKeys.me, next);
      showToast("Profil enregistré.", "success");
      onDone();
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });

  const submit = () => {
    setShowErrors(true);
    const errors = validateBasics(basics);
    if (errors.firstName || errors.gender) {
      return;
    }
    save.mutate();
  };

  return (
    <Screen edges={["top", "bottom"]} keyboard padded scroll>
      <Header onBack={onDone} title="Modifier mon profil" />
      <BasicsForm birthdateLocked onChange={setBasics} showErrors={showErrors} value={basics} />
      <AppText variant="heading">Centres d’intérêt</AppText>
      <InterestPicker onChange={setInterests} value={interests} />
      <Button label="Enregistrer" loading={save.isPending} onPress={submit} testID="edit-profile-save" />
    </Screen>
  );
}
