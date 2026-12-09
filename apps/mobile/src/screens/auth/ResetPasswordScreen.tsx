import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { normalizeResetCode, validatePassword } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast } from "../../ui";

export default function ResetPasswordScreen({ navigation, route }: AuthScreenProps<"ResetPassword">) {
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit() {
    const normalized = normalizeResetCode(code);
    const passwordError = validatePassword(password);
    if (normalized.length !== 10) {
      setError("Le code contient 10 caractères (format XXXXX-XXXXX).");
      return;
    }
    if (passwordError) {
      setError(passwordError);
      return;
    }
    setLoading(true);
    try {
      await authApi.resetPassword(normalized, password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("Login");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }

  return (
    <Screen footer={<Button label="Changer le mot de passe" loading={loading} onPress={submit} />} scroll>
      <Text variant="title">Nouveau mot de passe</Text>
      <Text tone="muted">
        {route.params?.email
          ? `Si un compte existe pour ${route.params.email}, un code vient d’être envoyé.`
          : "Saisissez le code reçu par email."}{" "}
        Toutes vos sessions seront déconnectées par sécurité.
      </Text>
      <TextField autoCapitalize="characters" label="Code reçu" onChangeText={setCode} placeholder="XXXXX-XXXXX" value={code} />
      <TextField
        autoComplete="new-password"
        error={error}
        hint="8 caractères minimum, dont une lettre et un chiffre."
        label="Nouveau mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        value={password}
      />
    </Screen>
  );
}
