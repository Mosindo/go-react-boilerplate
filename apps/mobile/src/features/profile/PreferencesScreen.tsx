import { useMutation, useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/lueur";
import type { Preferences } from "../../api/types";
import type { AppScreenProps } from "../../navigation/types";
import { keys } from "../../state/queryClient";
import { useMyProfile } from "../../state/queries";
import { spacing } from "../../theme";
import { Button, Header, LoadingState, Screen, showToast } from "../../ui";
import { PreferencesFields } from "./components/ProfileFields";

export function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const profile = useMyProfile();
  const prefs = profile.data?.preferences;
  if (!prefs) {
    return (
      <Screen>
        <Header title="Ce que je recherche" onBack={navigation.goBack} />
        <LoadingState />
      </Screen>
    );
  }
  return <PreferencesForm initial={prefs} onDone={navigation.goBack} />;
}

function PreferencesForm({ initial, onDone }: { initial: Preferences; onDone: () => void }) {
  const qc = useQueryClient();
  const [prefs, setPrefs] = useState<Preferences>(initial);
  const mutation = useMutation({
    mutationFn: () => profileApi.updatePreferences(prefs),
    onSuccess: (saved) => {
      qc.setQueryData(keys.profile, saved);
      void qc.invalidateQueries({ queryKey: keys.discovery });
      showToast("Critères enregistrés.", "success");
      onDone();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <Screen
      scroll
      footer={<Button label="Enregistrer" onPress={() => mutation.mutate()} disabled={prefs.interestedIn.length === 0} loading={mutation.isPending} />}
    >
      <Header title="Ce que je recherche" onBack={onDone} />
      <View style={styles.form}>
        <PreferencesFields
          {...prefs}
          onChange={(p) => setPrefs((x) => ({ ...x, ...p }))}
          error={prefs.interestedIn.length === 0 ? "Choisissez au moins une option." : null}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { marginTop: spacing.sm } });
