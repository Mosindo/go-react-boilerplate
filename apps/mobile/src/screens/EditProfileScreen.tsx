import React from "react";
import { useQueryClient } from "@tanstack/react-query";
import { profileApi } from "../api/dating";
import { ProfileForm } from "../features/profile/ProfileForm";
import { useMyProfile } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import type { AppScreenProps } from "../navigation/types";
import { showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Loader } from "../shared/ui";

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const me = useMyProfile();
  const queryClient = useQueryClient();
  if (!me.data) {
    return <Loader fullScreen />;
  }
  return (
    <FormScreen testID="edit-profile-screen">
      <ProfileForm
        initial={me.data}
        onSubmit={async (input) => {
          const updated = await profileApi.save(input);
          queryClient.setQueryData(queryKeys.myProfile, updated);
          showToast({ title: "Profil enregistré", tone: "success" });
          navigation.goBack();
        }}
        submitLabel="Enregistrer"
      />
    </FormScreen>
  );
}
