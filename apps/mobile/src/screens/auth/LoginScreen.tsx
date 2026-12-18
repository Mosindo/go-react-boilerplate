import React, { useState } from "react";
import { useAuth } from "../../hooks/useAuth";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Input, Notice, Screen, Text } from "../../shared/ui";
import { validateEmail } from "../../utils/validation";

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
      await signIn(email, password);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Connexion impossible.");
      setLoading(false);
    }
  }

  return (
    <Screen scroll testID="login-screen">
      <Text variant="title">Bon retour 👋</Text>
      <Text tone="muted">Connectez-vous pour retrouver vos matchs et conversations.</Text>
      {error ? <Notice message={error} tone="danger" /> : null}
      <Input
        autoCapitalize="none"
        autoComplete="email"
        inputMode="email"
        keyboardType="email-address"
        label="E-mail"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="login-email"
        textContentType="emailAddress"
        value={email}
      />
      <Input
        autoComplete="current-password"
        label="Mot de passe"
        onChangeText={setPassword}
        onSubmitEditing={submit}
        secureTextEntry
        testID="login-password"
        textContentType="password"
        value={password}
      />
      <Button label="Se connecter" loading={loading} onPress={submit} testID="login-submit" />
      <Button
        label="Mot de passe oublié ?"
        onPress={() => navigation.navigate("ForgotPassword", { email })}
        testID="login-forgot"
        variant="ghost"
      />
      <Button label="Pas encore de compte ? S'inscrire" onPress={() => navigation.replace("Register")} variant="ghost" />
    </Screen>
  );
}
