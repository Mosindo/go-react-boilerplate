import React from "react";
import { PreferencesForm } from "../features/profile/PreferencesForm";
import { useMyProfile } from "../hooks/queries";
import { FormScreen } from "../shared/layout";
import { Loader } from "../shared/ui";

export default function PreferencesScreen() {
  const me = useMyProfile();
  if (!me.data) {
    return <Loader fullScreen />;
  }
  return (
    <FormScreen testID="preferences-screen">
      <PreferencesForm initial={me.data.preferences} showPrivacy submitLabel="Enregistrer" />
    </FormScreen>
  );
}
