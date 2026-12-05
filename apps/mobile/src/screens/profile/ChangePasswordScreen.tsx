import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { RootScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast } from "../../ui";
import { passwordProblem } from "../../utils/validation";

export default function ChangePasswordScreen({ navigation }: RootScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (!current || problem) {
      setError(problem ?? "Renseignez votre mot de passe actuel.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.changePassword(current, next);
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen title="Mot de passe" onBack={() => navigation.goBack()} scroll>
      <TextField
        label="Mot de passe actuel"
        value={current}
        onChangeText={setCurrent}
        secureTextEntry
        autoComplete="password"
      />
      <TextField
        label="Nouveau mot de passe"
        value={next}
        onChangeText={setNext}
        secureTextEntry
        autoComplete="new-password"
        hint="8 caractères minimum, avec une lettre et un chiffre."
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button label="Modifier" onPress={submit} loading={loading} />
    </Screen>
  );
}
