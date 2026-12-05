import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import {
  AboutFields,
  BasicsFields,
  draftFromProfile,
  draftToInput,
  validateBasics,
  type DraftErrors
} from "../../components/ProfileFields";
import { useInterests, useMyProfile, useSetMyProfile } from "../../hooks/queries";
import type { RootScreenProps } from "../../navigation/types";
import { Button, Screen, showToast } from "../../ui";

export default function EditProfileScreen({ navigation }: RootScreenProps<"EditProfile">) {
  const profile = useMyProfile();
  const interests = useInterests();
  const setProfile = useSetMyProfile();
  const [draft, setDraft] = useState(() => draftFromProfile(profile.data?.profile ?? null));
  const [errors, setErrors] = useState<DraftErrors>({});
  const [saving, setSaving] = useState(false);

  const save = async () => {
    const found = validateBasics(draft);
    setErrors(found);
    const input = draftToInput(draft);
    if (Object.keys(found).length > 0 || !input) {
      return;
    }
    setSaving(true);
    try {
      setProfile(await profileApi.save(input));
      showToast("Profil enregistré.", "success");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setSaving(false);
    }
  };

  return (
    <Screen
      title="Mes informations"
      onBack={() => navigation.goBack()}
      scroll
      testID="edit-profile-screen"
      footer={<Button label="Enregistrer" onPress={save} loading={saving} testID="edit-profile-save" />}
    >
      <BasicsFields draft={draft} onChange={setDraft} errors={errors} birthdateLocked />
      <AboutFields draft={draft} onChange={setDraft} interests={interests.data ?? []} />
    </Screen>
  );
}
