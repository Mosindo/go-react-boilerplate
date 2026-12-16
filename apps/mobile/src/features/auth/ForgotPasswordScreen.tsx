import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";
import { isValidEmail, passwordProblem } from "../../lib/validation";

export function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const { spacing } = useTheme();
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [step, setStep] = useState<"request" | "reset">("request");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const requestCode = async () => {
    if (!isValidEmail(email)) {
      setError("Saisissez l'email de votre compte.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await authApi.forgotPassword(email.trim());
      setStep("reset");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  const reset = async () => {
    const problem = passwordProblem(password);
    if (code.trim().length < 8 || problem) {
      setError(problem ?? "Saisissez le code reçu par email.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("SignIn");
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg, maxWidth: 520, width: "100%", alignSelf: "center" }}>
        <Text serif variant="title">
          Récupérer votre compte
        </Text>
        {step === "request" ? (
          <>
            <Text tone="muted">Nous vous enverrons un code à usage unique, valable 30 minutes.</Text>
            <TextField
              autoCapitalize="none"
              autoComplete="email"
              inputMode="email"
              keyboardType="email-address"
              label="Email"
              onChangeText={setEmail}
              value={email}
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Recevoir un code" loading={loading} onPress={requestCode} />
          </>
        ) : (
          <>
            <Text tone="muted">Si un compte existe pour {email.trim()}, un code vient d’être envoyé.</Text>
            <TextField
              autoCapitalize="characters"
              autoComplete="one-time-code"
              label="Code reçu"
              maxLength={12}
              onChangeText={setCode}
              textContentType="oneTimeCode"
              value={code}
            />
            <TextField
              autoComplete="new-password"
              hint="8 caractères minimum, avec au moins une lettre et un chiffre."
              label="Nouveau mot de passe"
              onChangeText={setPassword}
              secureTextEntry
              textContentType="newPassword"
              value={password}
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Changer le mot de passe" loading={loading} onPress={reset} />
            <Button label="Renvoyer un code" onPress={() => setStep("request")} variant="ghost" />
          </>
        )}
      </View>
    </Screen>
  );
}
