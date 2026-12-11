import React, { useState } from "react";
import { authApi } from "../api/auth";
import { errorMessage } from "../api/client";
import type { AppScreenProps } from "../navigation/types";
import { showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Button, Input, Notice, Text } from "../shared/ui";
import { passwordProblem } from "./auth/RegisterScreen";

export default function ChangePasswordScreen({ navigation }: AppScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (problem) {
      setError(`Nouveau mot de passe trop faible : ${problem}`);
      return;
    }
    setSaving(true);
    setError(null);
    try {
      await authApi.changePassword(current, next);
      showToast({ title: "Mot de passe modifié", body: "Vos autres appareils ont été déconnectés.", tone: "success" });
      navigation.goBack();
    } catch (err) {
      setError(errorMessage(err));
      setSaving(false);
    }
  };

  return (
    <FormScreen>
      <Text tone="muted">Pour votre sécurité, vos autres sessions seront déconnectées.</Text>
      <Input autoComplete="current-password" label="Mot de passe actuel" onChangeText={setCurrent} secureTextEntry value={current} />
      <Input autoComplete="new-password" helperText="8 caractères minimum, avec une lettre et un chiffre." label="Nouveau mot de passe" onChangeText={setNext} secureTextEntry value={next} />
      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label="Changer mon mot de passe" loading={saving} onPress={submit} size="lg" />
    </FormScreen>
  );
}
