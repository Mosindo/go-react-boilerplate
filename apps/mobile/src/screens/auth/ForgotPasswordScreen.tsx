import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { normalizeEmail, validateEmail } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField } from "../../ui";

export default function ForgotPasswordScreen({ navigation }: AuthScreenProps<"ForgotPassword">) {
  const [email, setEmail] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit() {
    const emailError = validateEmail(email);
    if (emailError) {
      setError(emailError);
      return;
    }
    setLoading(true);
    try {
      await authApi.forgotPassword(normalizeEmail(email));
      navigation.navigate("ResetPassword", { email: normalizeEmail(email) });
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }

  return (
    <Screen footer={<Button label="Recevoir un code" loading={loading} onPress={submit} />} scroll>
      <Text variant="title">Mot de passe oublié</Text>
      <Text tone="muted">
        Indiquez lâemail de votre compte. Si un compte existe, vous recevrez un code de réinitialisation valable 30 minutes.
      </Text>
      <TextField
        autoCapitalize="none"
        error={error}
        inputMode="email"
        keyboardType="email-address"
        label="Email"
        onChangeText={setEmail}
        value={email}
      />
      <Button label="Jâai déjà un code" onPress={() => navigation.navigate("ResetPassword", {})} variant="ghost" />
    </Screen>
  );
}
