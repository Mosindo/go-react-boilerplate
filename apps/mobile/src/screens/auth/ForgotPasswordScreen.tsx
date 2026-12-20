import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { forgotPassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField } from "../../ui";
import { normalizeEmail, validateEmail } from "../../utils/validation";

export default function ForgotPasswordScreen({ navigation }: AuthScreenProps<"ForgotPassword">) {
  const [email, setEmail] = useState("");
  const [error, setError] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: () => forgotPassword(normalizeEmail(email)),
    onSuccess: () => navigation.navigate("ResetPassword", { email: normalizeEmail(email) }),
    onError: (err) => setError(errorMessage(err))
  });

  const submit = () => {
    const validation = validateEmail(email);
    setError(validation);
    if (!validation) mutation.mutate();
  };

  return (
    <Screen edges={["bottom"]} scroll testID="forgot-screen">
      <Text variant="title">Mot de passe oublié</Text>
      <Text color="textMuted">
        Indiquez l&apos;e-mail de votre compte. Si un compte existe, vous recevrez un code à 6 chiffres valable 15
        minutes.
      </Text>
      <TextField
        autoCapitalize="none"
        autoComplete="email"
        error={error}
        inputMode="email"
        keyboardType="email-address"
        label="E-mail"
        onChangeText={setEmail}
        onSubmitEditing={submit}
        testID="forgot-email"
        value={email}
      />
      <Button label="Recevoir un code" loading={mutation.isPending} onPress={submit} testID="forgot-submit" />
    </Screen>
  );
}
