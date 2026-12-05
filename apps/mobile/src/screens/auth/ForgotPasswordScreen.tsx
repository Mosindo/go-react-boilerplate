import React, { useState } from "react";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../api/client";
import type { RootScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast } from "../../ui";
import { isValidEmail, passwordProblem } from "../../utils/validation";

export default function ForgotPasswordScreen({ navigation, route }: RootScreenProps<"ForgotPassword">) {
  const [step, setStep] = useState<"request" | "reset">("request");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const request = async () => {
    if (!isValidEmail(email)) {
      setError("Adresse e-mail invalide.");
      return;
    }
    setLoading(true);
    setError(null);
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
      setError(problem ?? "Le code contient 8 caractères.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("Login");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Screen title="Récupération" onBack={() => navigation.goBack()} scroll testID="forgot-screen">
      {step === "request" ? (
        <>
          <Text tone="muted">Entrez l’e-mail de votre compte : nous vous envoyons un code à 8 caractères.</Text>
          <TextField
            label="E-mail"
            value={email}
            onChangeText={setEmail}
            autoCapitalize="none"
            keyboardType="email-address"
            testID="forgot-email"
          />
          {error ? <Text tone="danger">{error}</Text> : null}
          <Button label="Recevoir un code" onPress={request} loading={loading} testID="forgot-submit" />
        </>
      ) : (
        <>
          <Text tone="muted">
            Si un compte existe pour {email.trim()}, un code vient d’être envoyé. Il expire dans 30 minutes.
          </Text>
          <TextField
            label="Code reçu"
            value={code}
            onChangeText={(v) => setCode(v.toUpperCase())}
            autoCapitalize="characters"
            maxLength={8}
            testID="reset-code"
          />
          <TextField
            label="Nouveau mot de passe"
            value={password}
            onChangeText={setPassword}
            secureTextEntry
            hint="8 caractères minimum, avec une lettre et un chiffre."
            testID="reset-password"
          />
          {error ? <Text tone="danger">{error}</Text> : null}
          <Button label="Changer le mot de passe" onPress={reset} loading={loading} testID="reset-submit" />
          <Button label="Renvoyer un code" variant="ghost" onPress={() => setStep("request")} />
        </>
      )}
    </Screen>
  );
}
