import React, { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { savePreferences } from "../../api/profile";
import type { Preferences } from "../../api/types";
import { PreferencesFields, validatePreferences } from "../../components/PreferencesFields";
import { ScreenHeader } from "../../components/ScreenHeader";
import { queryKeys } from "../../hooks/queryClient";
import { usePreferences } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { Button, ErrorState, LoadingState, Screen, showToast } from "../../ui";

function PreferencesForm({ initial, onSaved }: { initial: Preferences; onSaved: () => void }) {
  const client = useQueryClient();
  const [value, setValue] = useState(initial);
  const [error, setError] = useState<string | null>(null);
  const mutation = useMutation({
    mutationFn: () => savePreferences(value),
    onSuccess: (saved) => {
      client.setQueryData(queryKeys.preferences, saved);
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      showToast("Préférences enregistrées", "success");
      onSaved();
    },
    onError: (err) => showToast(errorMessage(err), "error")
  });
  const submit = () => {
    const validation = validatePreferences(value);
    setError(validation);
    if (!validation) mutation.mutate();
  };
  return (
    <Screen
      edges={["top", "bottom"]}
      footer={<Button label="Enregistrer" loading={mutation.isPending} onPress={submit} testID="preferences-save" />}
      scroll
    >
      <ScreenHeader title="Préférences" />
      <PreferencesFields error={error} onChange={setValue} value={value} />
    </Screen>
  );
}

export default function PreferencesScreen({ navigation }: MainScreenProps<"Preferences">) {
  const query = usePreferences();
  if (query.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError || !query.data) {
    return (
      <Screen>
        <ScreenHeader title="Préférences" />
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }
  return <PreferencesForm initial={query.data} onSaved={() => navigation.goBack()} />;
}
