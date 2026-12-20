import React, { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { saveProfile } from "../../api/profile";
import {
  AboutFields,
  BasicsFields,
  draftFromProfile,
  draftToInput,
  validateAbout,
  validateBasics,
  type DraftErrors
} from "../../components/ProfileFields";
import { ScreenHeader } from "../../components/ScreenHeader";
import { queryKeys } from "../../hooks/queryClient";
import { useOwnProfile } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { Button, ErrorState, LoadingState, Screen, showToast } from "../../ui";
import { translateFieldErrors } from "../../utils/validation";
import type { OwnProfile } from "../../api/types";

function EditForm({ profile, onSaved }: { profile: OwnProfile; onSaved: () => void }) {
  const client = useQueryClient();
  const [draft, setDraft] = useState(() => draftFromProfile(profile));
  const [errors, setErrors] = useState<DraftErrors>({});

  const mutation = useMutation({
    mutationFn: () => saveProfile(draftToInput(draft)),
    onSuccess: (saved) => {
      client.setQueryData(queryKeys.ownProfile, saved);
      showToast("Profil mis à jour", "success");
      onSaved();
    },
    onError: (error) => {
      if (error instanceof ApiError) setErrors(translateFieldErrors(error.fields));
      showToast(errorMessage(error), "error");
    }
  });

  const submit = () => {
    const validation = { ...validateBasics(draft), ...validateAbout(draft) };
    setErrors(validation);
    if (Object.keys(validation).length === 0) mutation.mutate();
    else showToast("Vérifiez les champs en rouge.", "error");
  };

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={<Button label="Enregistrer" loading={mutation.isPending} onPress={submit} testID="edit-save" />}
      scroll
    >
      <ScreenHeader title="Modifier mon profil" />
      <BasicsFields draft={draft} errors={errors} onChange={setDraft} />
      <AboutFields draft={draft} errors={errors} onChange={setDraft} />
    </Screen>
  );
}

export default function EditProfileScreen({ navigation }: MainScreenProps<"EditProfile">) {
  const profile = useOwnProfile();
  if (profile.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (profile.isError || !profile.data) {
    return (
      <Screen>
        <ScreenHeader />
        <ErrorState message={errorMessage(profile.error, "Profil introuvable.")} onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }
  return <EditForm onSaved={() => navigation.goBack()} profile={profile.data} />;
}
