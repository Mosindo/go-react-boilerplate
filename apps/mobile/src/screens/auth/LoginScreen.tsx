import React, { useState } from "react";
import { login } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Text, TextField } from "../../ui";
import { isValidEmail, normalizeEmail } from "../../utils/validation";
import { AuthForm } from "./AuthForm";

export default function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || !password) {
      setError("Renseignez votre e-mail et votre mot de passe.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(await login(normalizeEmail(email), password));
    } catch (err) {
      setError(errorMessage(err));
      setLoading(false);
    }
  };

  return (
    <AuthForm title="Bon retour" subtitle="Connectez-vous pour retrouver vos matchs.">
      <TextField
        label="E-mail"
        value={email}
        onChangeText={setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        testID="login-email"
      />
      <TextField
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="password"
        textContentType="password"
        onSubmitEditing={submit}
        testID="login-password"
      />
      {error ? (
        <Text tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : null}
      <Button label="Se connecter" onPress={submit} loading={loading} testID="login-submit" />
      <Button
        label="Mot de passe oublié ?"
        variant="ghost"
        onPress={() => navigation.navigate("ForgotPassword", { email: normalizeEmail(email) })}
      />
    </AuthForm>
  );
}
