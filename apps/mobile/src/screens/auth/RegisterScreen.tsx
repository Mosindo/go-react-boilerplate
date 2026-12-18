import React, { useState } from "react";
import { useAuth } from "../../hooks/useAuth";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Input, Notice, Screen, Text } from "../../shared/ui";
import { validateEmail, validatePassword } from "../../utils/validation";

export default function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<{ email?: string | null; password?: string | null; form?: string }>({});
  const [loading, setLoading] = useState(false);

  async function submit() {
    const next = { email: validateEmail(email), password: validatePassword(password) };
    setErrors(next);
    if (next.email || next.password) {
      return;
    }
    setLoading(true);
    try {
      await signUp(email, password);
    } catch (err) {
      setErrors({ form: err instanceof Error ? err.message : "Inscription impossible." });
      setLoading(false);
    }
  }

  return (
    <Screen scroll testID="register-screen">
      <Text variant="title">Bienvenue sur Lueur</Text>
      <Text tone="muted">Créez votre compte en quelques secondes. Votre e-mail n’est jamais visible par les autres membres.</Text>
      {errors.form ? <Notice message={errors.form} tone="danger" /> : null}
      <Input
        autoCapitalize="none"
        autoComplete="email"
        error={errors.email}
        inputMode="email"
        keyboardType="email-address"
        label="E-mail"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="register-email"
        textContentType="emailAddress"
        value={email}
      />
      <Input
        autoComplete="new-password"
        error={errors.password}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        label="Mot de passe"
        onChangeText={setPassword}
        onSubmitEditing={submit}
        secureTextEntry
        testID="register-password"
        textContentType="newPassword"
        value={password}
      />
      <Text tone="subtle" variant="caption">
        En continuant, vous confirmez avoir 18 ans ou plus et vous engagez à respecter les autres membres.
      </Text>
      <Button label="Créer mon compte" loading={loading} onPress={submit} testID="register-submit" />
      <Button label="Déjà inscrit·e ? Se connecter" onPress={() => navigation.replace("Login")} variant="ghost" />
    </Screen>
  );
}
