import React, { useState } from "react";
import { register } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, SwitchRow, Text, TextField } from "../../ui";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../utils/validation";
import { AuthForm } from "./AuthForm";

export default function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [errors, setErrors] = useState<{ email?: string; password?: string; form?: string }>({});
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const next: typeof errors = {};
    if (!isValidEmail(email)) next.email = "Adresse e-mail invalide.";
    const pwd = passwordProblem(password);
    if (pwd) next.password = pwd;
    if (!adult) next.form = "Vous devez avoir 18 ans ou plus et accepter les règles de la communauté.";
    setErrors(next);
    if (Object.keys(next).length) return;

    setLoading(true);
    try {
      await signIn(await register(normalizeEmail(email), password));
    } catch (err) {
      setErrors({ form: errorMessage(err) });
      setLoading(false);
    }
  };

  return (
    <AuthForm title="Créer un compte" subtitle="Quelques secondes, et c'est gratuit pour toujours.">
      <TextField
        label="E-mail"
        value={email}
        onChangeText={setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        error={errors.email}
        testID="register-email"
      />
      <TextField
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        textContentType="newPassword"
        error={errors.password}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        testID="register-password"
      />
      <SwitchRow
        icon="checkmark-circle-outline"
        label="J'ai 18 ans ou plus"
        description="Et je m'engage à respecter les autres membres."
        value={adult}
        onChange={setAdult}
        testID="register-adult"
      />
      {errors.form ? (
        <Text tone="danger" accessibilityLiveRegion="polite">
          {errors.form}
        </Text>
      ) : null}
      <Button label="Créer mon compte" onPress={submit} loading={loading} testID="register-submit" />
      <Button label="J'ai déjà un compte" variant="ghost" onPress={() => navigation.replace("Login")} />
    </AuthForm>
  );
}
