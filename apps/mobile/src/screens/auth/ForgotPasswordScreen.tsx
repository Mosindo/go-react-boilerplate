import React, { useState } from "react";
import { requestPasswordReset, resetPassword } from "../../api/auth";
import type { AuthScreenProps } from "../../navigation/types";
import { showToast } from "../../shared/feedback";
import { Button, Input, Notice, Screen, Text } from "../../shared/ui";
import { normalizeEmail, validateEmail, validatePassword } from "../../utils/validation";

export default function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const [step, setStep] = useState<"request" | "reset">("request");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function sendCode() {
    const emailError = validateEmail(email);
    if (emailError) {
      setError(emailError);
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await requestPasswordReset(normalizeEmail(email));
      setStep("reset");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Envoi impossible.");
    } finally {
      setLoading(false);
    }
  }

  async function submitReset() {
    const passwordError = validatePassword(password);
    if (!code.trim() || passwordError) {
      setError(passwordError ?? "Saisissez le code reçu par e-mail.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await resetPassword(normalizeEmail(email), code.trim(), password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("Login");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Réinitialisation impossible.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <Screen scroll testID="forgot-screen">
      <Text variant="title">Récupérer mon compte</Text>
      {step === "request" ? (
        <>
          <Text tone="muted">Indiquez votre e-mail : si un compte existe, vous recevrez un code valable 30 minutes.</Text>
          {error ? <Notice message={error} tone="danger" /> : null}
          <Input
            autoCapitalize="none"
            inputMode="email"
            keyboardType="email-address"
            label="E-mail"
            onChangeText={setEmail}
            testID="forgot-email"
            value={email}
          />
          <Button label="Recevoir un code" loading={loading} onPress={sendCode} testID="forgot-send" />
        </>
      ) : (
        <>
          <Notice message={`Si ${normalizeEmail(email)} est inscrit, un code vient d'être envoyé.`} tone="info" />
          {error ? <Notice message={error} tone="danger" /> : null}
          <Input
            autoCapitalize="characters"
            label="Code reçu"
            maxLength={12}
            onChangeText={setCode}
            testID="forgot-code"
            value={code}
          />
          <Input
            autoComplete="new-password"
            hint="8 caractères minimum, avec une lettre et un chiffre."
            label="Nouveau mot de passe"
            onChangeText={setPassword}
            secureTextEntry
            testID="forgot-new-password"
            value={password}
          />
          <Button label="Changer mon mot de passe" loading={loading} onPress={submitReset} testID="forgot-reset" />
          <Button label="Renvoyer un code" onPress={() => setStep("request")} variant="ghost" />
        </>
      )}
    </Screen>
  );
}
