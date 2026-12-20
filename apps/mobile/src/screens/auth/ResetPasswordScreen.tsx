import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { resetPassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast } from "../../ui";
import { validatePassword } from "../../utils/validation";

export default function ResetPasswordScreen({ navigation, route }: AuthScreenProps<"ResetPassword">) {
  const { email } = route.params;
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<{ code?: string; password?: string; form?: string }>({});

  const mutation = useMutation({
    mutationFn: () => resetPassword(email, code, password),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.popToTop();
      navigation.navigate("Login");
    },
    onError: (error) => setErrors({ form: errorMessage(error) })
  });

  const submit = () => {
    const next = {
      code: /^\d{6}$/.test(code) ? undefined : "Le code contient 6 chiffres.",
      password: validatePassword(password) ?? undefined
    };
    setErrors(next);
    if (!next.code && !next.password) mutation.mutate();
  };

  return (
    <Screen edges={["bottom"]} scroll testID="reset-screen">
      <Text variant="title">Nouveau mot de passe</Text>
      <Text color="textMuted">Saisissez le code envoyé à {email}.</Text>
      <TextField
        autoComplete="one-time-code"
        error={errors.code}
        keyboardType="number-pad"
        label="Code à 6 chiffres"
        maxLength={6}
        onChangeText={(value) => setCode(value.replace(/\D/g, ""))}
        testID="reset-code"
        value={code}
      />
      <TextField
        autoComplete="new-password"
        error={errors.password}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        label="Nouveau mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="reset-password"
        value={password}
      />
      {errors.form ? <Text color="danger">{errors.form}</Text> : null}
      <Button label="Changer le mot de passe" loading={mutation.isPending} onPress={submit} testID="reset-submit" />
    </Screen>
  );
}
