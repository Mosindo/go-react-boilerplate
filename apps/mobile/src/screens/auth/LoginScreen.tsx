import React, { useState } from "react";
import { Pressable } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { normalizeEmail, validateEmail } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { Button, Screen, Text, TextField } from "../../ui";

export default function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit() {
    const emailError = validateEmail(email);
    if (emailError || !password) {
      setError(emailError ?? "Saisissez votre mot de passe.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await signIn(await authApi.login(normalizeEmail(email), password));
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  }

  return (
    <Screen footer={<Button label="Se connecter" loading={loading} onPress={submit} testID="login-submit" />} scroll>
      <Text variant="title">Bon retour</Text>
      <Text tone="muted">Connectez-vous pour retrouver vos matchs et vos conversations.</Text>
      <TextField
        autoCapitalize="none"
        autoComplete="email"
        inputMode="email"
        keyboardType="email-address"
        label="Email"
        onChangeText={setEmail}
        testID="login-email"
        textContentType="emailAddress"
        value={email}
      />
      <TextField
        autoComplete="current-password"
        error={error}
        label="Mot de passe"
        onChangeText={setPassword}
        onSubmitEditing={submit}
        secureTextEntry
        testID="login-password"
        textContentType="password"
        value={password}
      />
      <Pressable accessibilityRole="link" onPress={() => navigation.navigate("ForgotPassword")}>
        <Text tone="primary" variant="label">
          Mot de passe oublié ?
        </Text>
      </Pressable>
    </Screen>
  );
}
