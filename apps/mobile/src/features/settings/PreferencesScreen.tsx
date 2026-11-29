import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Preferences } from "../../api/types";
import type { AppScreenProps } from "../../navigation/types";
import { useMyProfile, useSavePreferences } from "../../state/profile";
import { Button, Header, Screen, showToast } from "../../ui";
import { PreferencesForm, defaultPreferences } from "./PreferencesForm";

export default function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const me = useMyProfile();
  const save = useSavePreferences();
  const [prefs, setPrefs] = useState<Preferences>(me.data?.preferences ?? defaultPreferences);

  async function submit() {
    if (prefs.interestedIn.length === 0) {
      showToast("Choisissez au moins une option.", "error");
      return;
    }
    try {
      await save.mutateAsync(prefs);
      showToast("Critères mis à jour", "success");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  return (
    <Screen scroll footer={<Button label="Enregistrer" onPress={() => void submit()} loading={save.isPending} testID="preferences-save" />}>
      <Header back title="Critères de rencontre" />
      <View style={{ maxWidth: 560, width: "100%", alignSelf: "center" }}>
        <PreferencesForm value={prefs} onChange={setPrefs} />
      </View>
    </Screen>
  );
}
