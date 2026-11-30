import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { isValidEmail, passwordError } from "../../lib/validation";
import type { RootStackParamList } from "../../navigation/types";
import { Button, Header, Screen, Text, TextField, useFeedback } from "../../ui";

export function ForgotPasswordScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "ForgotPassword">) {
  const { toast } = useFeedback();
  const [step, setStep] = useState<"email" | "reset">("email");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const request = useMutation({
    mutationFn: () => authApi.forgotPassword(email.trim()),
    onSuccess: () => {
      setStep("reset");
      setError(null);
    },
    onError: (err) => setError(errorMessage(err))
  });

  const reset = useMutation({
    mutationFn: () => authApi.resetPassword(email.trim(), code.trim(), password),
    onSuccess: () => {
      toast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.replace("Login");
    },
    onError: (err) => setError(errorMessage(err))
  });

  return (
    <Screen keyboard scroll>
      <Header back title="" />
      <View style={styles.form}>
        <Text variant="title">Récupérer mon compte</Text>
        {step === "email" ? (
          <>
            <Text tone="muted">Indiquez votre e-mail : si un compte existe, vous recevrez un code valable 30 minutes.</Text>
            <TextField
              autoCapitalize="none"
              inputMode="email"
              keyboardType="email-address"
              label="E-mail"
              onChangeText={setEmail}
              value={email}
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button
              label="Recevoir un code"
              loading={request.isPending}
              onPress={() => (isValidEmail(email) ? request.mutate() : setError("Adresse e-mail invalide."))}
            />
          </>
        ) : (
          <>
            <Text tone="muted">Saisissez le code reçu par e-mail ({email.trim()}) et choisissez un nouveau mot de passe.</Text>
            <TextField autoCapitalize="characters" label="Code" maxLength={12} onChangeText={setCode} value={code} />
            <TextField
              hint="8 caractères minimum, avec une lettre et un chiffre."
              label="Nouveau mot de passe"
              onChangeText={setPassword}
              secureTextEntry
              value={password}
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button
              label="Changer le mot de passe"
              loading={reset.isPending}
              onPress={() => {
                const pwd = passwordError(password);
                if (pwd) setError(pwd);
                else if (code.trim().length < 6) setError("Code incomplet.");
                else reset.mutate();
              }}
            />
            <Button label="Renvoyer un code" onPress={() => request.mutate()} variant="ghost" />
          </>
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: 18,
    paddingTop: 12
  }
});
