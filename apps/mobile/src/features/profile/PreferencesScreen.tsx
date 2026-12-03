import React, { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import { useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { Button, Header, Screen, showToast } from "../../ui";
import { DEFAULT_PREFERENCES, PreferencesForm } from "./PreferencesForm";

type Props = NativeStackScreenProps<MainStackParamList, "Preferences">;

export default function PreferencesScreen({ navigation }: Props) {
  const me = useMe().data;
  const queryClient = useQueryClient();
  const [prefs, setPrefs] = useState(me?.preferences ?? DEFAULT_PREFERENCES);
  const save = useMutation({
    mutationFn: () => profileApi.updatePreferences(prefs),
    onSuccess: (next) => {
      queryClient.setQueryData(queryKeys.me, next);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discover });
      showToast("Critères enregistrés.", "success");
      navigation.goBack();
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });
  return (
    <Screen edges={["top", "bottom"]} scroll>
      <Header onBack={navigation.goBack} title="Critères de recherche" />
      <PreferencesForm onChange={setPrefs} value={prefs} />
      <Button
        disabled={prefs.interestedIn.length === 0}
        label="Enregistrer"
        loading={save.isPending}
        onPress={() => save.mutate()}
        testID="preferences-save"
      />
    </Screen>
  );
}
