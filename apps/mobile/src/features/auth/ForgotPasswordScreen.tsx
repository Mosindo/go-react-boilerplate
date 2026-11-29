import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { normalizeEmail, validateEmail, validatePassword } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Text, TextField, showToast } from "../../ui";
import { AuthLayout } from "./AuthLayout";

export default function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const [step, setStep] = useState<"email" | "code">("email");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function requestCode() {
    const invalid = validateEmail(email);
    setError(invalid);
    if (invalid) return;
    setLoading(true);
    try {
      await authApi.forgotPassword(normalizeEmail(email));
      setStep("code");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }

  async function reset() {
    if (!/^\d{6}$/.test(code.trim())) {
      setError("Le code contient 6 chiffres.");
      return;
    }
    const weak = validatePassword(password);
    if (weak) {
      setError(weak);
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await authApi.resetPassword(normalizeEmail(email), code.trim(), password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.replace("SignIn", { email: normalizeEmail(email) });
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  }

  if (step === "email") {
    return (
      <AuthLayout
        title="Récupérer mon compte"
        subtitle="Saisissez l'email de votre compte : nous vous enverrons un code à 6 chiffres."
        testID="forgot-screen"
        footer={<Button label="Recevoir un code" onPress={requestCode} loading={loading} testID="forgot-submit" />}
      >
        <TextField
          label="Email"
          value={email}
          onChangeText={setEmail}
          error={error}
          autoCapitalize="none"
          keyboardType="email-address"
          autoComplete="email"
          testID="forgot-email"
        />
      </AuthLayout>
    );
  }

  return (
    <AuthLayout
      title="Choisissez un nouveau mot de passe"
      subtitle={`Si un compte existe pour ${normalizeEmail(email)}, un code vient d'être envoyé. Il expire dans 15 minutes.`}
      testID="reset-screen"
      footer={<Button label="Modifier mon mot de passe" onPress={reset} loading={loading} testID="reset-submit" />}
    >
      <TextField
        label="Code reçu par email"
        value={code}
        onChangeText={(v) => setCode(v.replace(/\D/g, "").slice(0, 6))}
        keyboardType="number-pad"
        autoComplete="one-time-code"
        textContentType="oneTimeCode"
        maxLength={6}
        testID="reset-code"
      />
      <TextField
        label="Nouveau mot de passe"
        value={password}
        onChangeText={setPassword}
        secureToggle
        autoComplete="new-password"
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        error={error}
        testID="reset-password"
      />
      <Button label="Renvoyer un code" variant="ghost" onPress={requestCode} fullWidth={false} />
      <Text variant="caption" tone="subtle">
        Par sécurité, toutes vos sessions seront déconnectées.
      </Text>
    </AuthLayout>
  );
}
