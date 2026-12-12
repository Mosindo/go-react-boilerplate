import React, { useEffect, useState } from "react";
import { errorMessage } from "../../api/client";
import { PreferencesFields, type PreferencesValue } from "../../features/profile/ProfileFields";
import { useMyProfile, useSavePreferences } from "../../hooks/useProfile";
import type { AppScreenProps } from "../../navigation/types";
import { Button, ErrorState, InlineError, Loading, Screen, showToast } from "../../shared/ui";
import { validateAgeRange } from "../../utils/validation";

export default function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const profileQuery = useMyProfile();
  const savePreferences = useSavePreferences();
  const [value, setValue] = useState<PreferencesValue | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (profileQuery.data && !value) {
      setValue(profileQuery.data.preferences);
    }
  }, [profileQuery.data, value]);

  if (profileQuery.isPending || (profileQuery.data && !value)) {
    return <Loading />;
  }
  if (profileQuery.isError || !profileQuery.data || !value) {
    return <ErrorState message={profileQuery.isError ? errorMessage(profileQuery.error) : "Profile unavailable."} onRetry={() => void profileQuery.refetch()} />;
  }

  function save() {
    if (!value) {
      return;
    }
    const nextError = value.interestedIn.length === 0 ? "Choose at least one option." : validateAgeRange(value.minAge, value.maxAge);
    setError(nextError);
    if (nextError) {
      return;
    }
    savePreferences.mutate(value, {
      onSuccess: () => {
        showToast({ title: "Preferences updated", body: "Discover will reflect your changes.", tone: "success" });
        navigation.goBack();
      }
    });
  }

  return (
    <Screen
      scroll
      edges={[]}
      contentStyle={{ paddingTop: 20 }}
      footer={<Button label="Save preferences" fullWidth loading={savePreferences.isPending} onPress={save} testID="preferences-save-button" />}
    >
      <PreferencesFields value={value} error={error} onChange={setValue} />
      <InlineError message={savePreferences.isError ? errorMessage(savePreferences.error) : null} />
    </Screen>
  );
}
