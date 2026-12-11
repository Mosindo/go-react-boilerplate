import React, { useState } from "react";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import type { AuthScreenProps } from "../../navigation/types";
import { FormScreen } from "../../shared/layout";
import { Button, Input, Notice, Text } from "../../shared/ui";

export default function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!email.trim() || !password) {
      setError("Renseignez votre email et votre mot de passe.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await signIn(await authApi.login(email.trim(), password));
    } catch (err) {
      setError(errorMessage(err));
      setLoading(false);
    }
  };

  return (
    <FormScreen testID="login-screen">
      <Text variant="title" weight="bold">
        Bon retour parmi nous
      </Text>
      <Input
        autoCapitalize="none"
        autoComplete="email"
        inputMode="email"
        label="Email"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="login-email"
        value={email}
      />
      <Input
        autoComplete="current-password"
        label="Mot de passe"
        onChangeText={setPassword}
        onSubmitEditing={submit}
        placeholder="Votre mot de passe"
        secureTextEntry
        testID="login-password"
        value={password}
      />
      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label="Se connecter" loading={loading} onPress={submit} size="lg" testID="login-submit" />
      <Button
        label="Mot de passe oublié ?"
        onPress={() => navigation.navigate("ForgotPassword", { email: email.trim() || undefined })}
        variant="ghost"
      />
    </FormScreen>
  );
}
