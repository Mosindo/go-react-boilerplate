import React, { useState } from "react";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { FormScreen } from "../../shared/layout";
import { Button, Input, Notice, Text } from "../../shared/ui";
import { passwordProblem } from "./RegisterScreen";

export default function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const [step, setStep] = useState<"email" | "code" | "done">("email");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const requestCode = async () => {
    if (!email.trim()) {
      setError("Renseignez votre email.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await authApi.forgotPassword(email.trim());
      setStep("code");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  const reset = async () => {
    const problem = passwordProblem(password);
    if (!/^\d{6}$/.test(code.trim())) {
      setError("Le code contient 6 chiffres.");
      return;
    }
    if (problem) {
      setError(`Mot de passe trop faible : ${problem}`);
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      setStep("done");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  if (step === "done") {
    return (
      <FormScreen>
        <Notice description="Vous pouvez vous connecter avec votre nouveau mot de passe. Vos autres appareils ont été déconnectés." title="Mot de passe modifié" tone="success" />
        <Button fullWidth label="Se connecter" onPress={() => navigation.replace("Login")} size="lg" />
      </FormScreen>
    );
  }

  return (
    <FormScreen testID="forgot-screen">
      <Text variant="title" weight="bold">
        Récupérer mon compte
      </Text>
      {step === "email" ? (
        <>
          <Text tone="muted">Nous vous envoyons un code à 6 chiffres par email, valable 30 minutes.</Text>
          <Input autoCapitalize="none" autoComplete="email" inputMode="email" label="Email" onChangeText={setEmail} testID="forgot-email" value={email} />
          {error ? <Notice title={error} tone="danger" /> : null}
          <Button fullWidth label="Recevoir un code" loading={loading} onPress={requestCode} size="lg" testID="forgot-submit" />
        </>
      ) : (
        <>
          <Notice description={`Si un compte existe pour ${email.trim()}, un code vient d'être envoyé.`} title="Vérifiez votre boîte mail" />
          <Input autoComplete="one-time-code" inputMode="numeric" label="Code reçu" maxLength={6} onChangeText={setCode} testID="forgot-code" value={code} />
          <Input autoComplete="new-password" helperText="8 caractères minimum, avec une lettre et un chiffre." label="Nouveau mot de passe" onChangeText={setPassword} secureTextEntry testID="forgot-password" value={password} />
          {error ? <Notice title={error} tone="danger" /> : null}
          <Button fullWidth label="Changer mon mot de passe" loading={loading} onPress={reset} size="lg" testID="forgot-reset" />
          <Button label="Renvoyer un code" onPress={requestCode} variant="ghost" />
        </>
      )}
    </FormScreen>
  );
}
