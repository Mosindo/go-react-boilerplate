import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { login } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField } from "../../ui";
import { normalizeEmail, validateEmail } from "../../utils/validation";

export default function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<{ email?: string; password?: string; form?: string }>({});

  const mutation = useMutation({
    mutationFn: () => login(normalizeEmail(email), password),
    onSuccess: (session) => signIn(session),
    onError: (error) => setErrors({ form: errorMessage(error) })
  });

  const submit = () => {
    const emailError = validateEmail(email);
    const passwordError = password ? undefined : "Indiquez votre mot de passe.";
    setErrors({ email: emailError ?? undefined, password: passwordError });
    if (!emailError && !passwordError) {
      mutation.mutate();
    }
  };

  return (
    <Screen edges={["bottom"]} scroll testID="login-screen">
      <Text variant="title">Bon retour parmi nous</Text>
      <TextField
        autoCapitalize="none"
        autoComplete="email"
        error={errors.email}
        inputMode="email"
        keyboardType="email-address"
        label="E-mail"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="login-email"
        value={email}
      />
      <TextField
        autoComplete="password"
        error={errors.password}
        label="Mot de passe"
        onChangeText={setPassword}
        onSubmitEditing={submit}
        secureTextEntry
        testID="login-password"
        value={password}
      />
      {errors.form ? (
        <Text accessibilityLiveRegion="polite" color="danger" testID="login-error">
          {errors.form}
        </Text>
      ) : null}
      <Button label="Se connecter" loading={mutation.isPending} onPress={submit} testID="login-submit" />
      <Button
        label="Mot de passe oublié ?"
        onPress={() => navigation.navigate("ForgotPassword")}
        testID="login-forgot"
        variant="ghost"
      />
    </Screen>
  );
}
