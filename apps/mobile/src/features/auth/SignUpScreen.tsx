import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import { Button, Text, TextField } from "../../ui";
import { isValidEmail, passwordError } from "../../utils/validation";
import { AuthLayout } from "./AuthLayout";

export function SignUpScreen() {
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const emailError = touched && !isValidEmail(email) ? "Adresse e-mail invalide." : null;
  const pwdError = touched ? passwordError(password) : null;

  const submit = async () => {
    setTouched(true);
    if (!isValidEmail(email) || passwordError(password)) {
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signUp(email, password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <AuthLayout title="Bienvenue" subtitle="Créez votre compte en quelques secondes. C'est gratuit, pour toujours.">
      <TextField
        testID="signup-email"
        label="E-mail"
        value={email}
        onChangeText={setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        error={emailError}
      />
      <TextField
        testID="signup-password"
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        textContentType="newPassword"
        hint="8 caractères minimum, dont une lettre et un chiffre."
        error={pwdError}
        onSubmitEditing={submit}
      />
      {error ? (
        <Text tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : null}
      <Button testID="signup-submit" label="Créer mon compte" onPress={submit} loading={loading} />
    </AuthLayout>
  );
}
