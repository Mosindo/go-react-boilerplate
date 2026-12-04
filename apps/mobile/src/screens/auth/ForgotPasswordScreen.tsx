import React, { useState } from "react";
import { requestPasswordReset, resetPassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Text, TextField, useToast } from "../../ui";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../utils/validation";
import { AuthForm } from "./AuthForm";

export default function ForgotPasswordScreen({ route }: AuthScreenProps<"ForgotPassword">) {
  const { signIn } = useAuth();
  const toast = useToast();
  const [step, setStep] = useState<"email" | "code">("email");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const sendCode = async () => {
    if (!isValidEmail(email)) {
      setError("Adresse e-mail invalide.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await requestPasswordReset(normalizeEmail(email));
      setStep("code");
      toast.show("Si un compte existe, un code vient d'être envoyé.", "success");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  const submitReset = async () => {
    if (!/^\d{6}$/.test(code)) {
      setError("Le code contient 6 chiffres.");
      return;
    }
    const problem = passwordProblem(password);
    if (problem) {
      setError(problem);
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(await resetPassword(normalizeEmail(email), code, password));
    } catch (err) {
      setError(errorMessage(err));
      setLoading(false);
    }
  };

  if (step === "email") {
    return (
      <AuthForm title="Mot de passe oublié" subtitle="Nous vous enverrons un code à 6 chiffres par e-mail.">
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          keyboardType="email-address"
          autoComplete="email"
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Recevoir un code" onPress={sendCode} loading={loading} />
        <Button label="J'ai déjà un code" variant="ghost" onPress={() => isValidEmail(email) && setStep("code")} />
      </AuthForm>
    );
  }

  return (
    <AuthForm title="Nouveau mot de passe" subtitle={`Code envoyé à ${normalizeEmail(email)} (valable 30 minutes).`}>
      <TextField
        label="Code reçu"
        value={code}
        onChangeText={(v) => setCode(v.replace(/\D/g, ""))}
        keyboardType="number-pad"
        maxLength={6}
        autoComplete="one-time-code"
      />
      <TextField
        label="Nouveau mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button label="Réinitialiser" onPress={submitReset} loading={loading} />
      <Button label="Renvoyer un code" variant="ghost" onPress={sendCode} disabled={loading} />
    </AuthForm>
  );
}
