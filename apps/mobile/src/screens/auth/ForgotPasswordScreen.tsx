import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { normalizeEmail, validateEmail, validatePassword } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { Banner, Button, Header, Screen, Text, TextField } from "../../ui";

export function ForgotPasswordScreen({ navigation, route }: RootScreenProps<"ForgotPassword">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [step, setStep] = useState<"email" | "code">("email");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);

  const request = useMutation({
    mutationFn: () => authApi.forgotPassword(normalizeEmail(email)),
    onSuccess: () => {
      setTouched(false);
      setStep("code");
    }
  });
  const reset = useMutation({
    mutationFn: () => authApi.resetPassword(normalizeEmail(email), code, password),
    onSuccess: signIn
  });

  if (step === "email") {
    return (
      <Screen scroll keyboard>
        <Header onBack={navigation.goBack} />
        <View style={styles.form}>
          <Text variant="title">Mot de passe oublié</Text>
          <Text tone="muted">Nous vous envoyons un code à 8 caractères, valable 30 minutes.</Text>
          {request.error ? <Banner message={errorMessage(request.error)} /> : null}
          <TextField
            label="E-mail"
            value={email}
            onChangeText={setEmail}
            autoCapitalize="none"
            keyboardType="email-address"
            autoComplete="email"
            error={touched ? validateEmail(email) : null}
          />
          <Button
            label="Recevoir un code"
            loading={request.isPending}
            onPress={() => {
              setTouched(true);
              if (!validateEmail(email)) request.mutate();
            }}
          />
        </View>
      </Screen>
    );
  }

  return (
    <Screen scroll keyboard>
      <Header onBack={() => setStep("email")} />
      <View style={styles.form}>
        <Text variant="title">Vérifiez vos e-mails</Text>
        <Text tone="muted">Si un compte existe pour {normalizeEmail(email)}, un code vient d’y être envoyé.</Text>
        {reset.error ? <Banner message={errorMessage(reset.error)} /> : null}
        <TextField
          label="Code reçu"
          value={code}
          onChangeText={(v) => setCode(v.toUpperCase())}
          autoCapitalize="characters"
          autoCorrect={false}
          maxLength={12}
          error={touched && code.trim().length < 8 ? "Le code comporte 8 caractères." : null}
        />
        <TextField
          label="Nouveau mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
          autoComplete="new-password"
          error={touched ? validatePassword(password) : null}
        />
        <Button
          label="Réinitialiser et me connecter"
          loading={reset.isPending}
          onPress={() => {
            setTouched(true);
            if (code.trim().length >= 8 && !validatePassword(password)) reset.mutate();
          }}
        />
        <Button label="Renvoyer un code" variant="ghost" size="md" loading={request.isPending} onPress={() => request.mutate()} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 12, maxWidth: 520, width: "100%", alignSelf: "center" }
});
