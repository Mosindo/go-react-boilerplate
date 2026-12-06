import React, { useState } from "react";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { AuthStackParamList } from "../../navigation/types";
import { Button, Text, TextField, showToast } from "../../ui";
import { isValidEmail, passwordError } from "../../utils/validation";
import { AuthLayout } from "./AuthLayout";

type Props = NativeStackScreenProps<AuthStackParamList, "ForgotPassword">;

export function ForgotPasswordScreen({ navigation, route }: Props) {
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [step, setStep] = useState<"request" | "reset">("request");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const requestCode = async () => {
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
    const pwdError = passwordError(password);
    if (code.trim().length < 6 || pwdError) {
      setError(pwdError ?? "Saisissez le code reçu par e-mail.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("SignIn", { email });
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  if (step === "request") {
    return (
      <AuthLayout title="Mot de passe oublié" subtitle="Nous vous envoyons un code de réinitialisation par e-mail.">
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          keyboardType="email-address"
          autoComplete="email"
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Recevoir un code" onPress={requestCode} loading={loading} />
      </AuthLayout>
    );
  }

  return (
    <AuthLayout
      title="Vérifiez vos e-mails"
      subtitle={`Si un compte existe pour ${email.trim()}, un code valable 30 minutes vient d'être envoyé.`}
    >
      <TextField
        label="Code"
        value={code}
        onChangeText={(v) => setCode(v.toUpperCase())}
        autoCapitalize="characters"
        autoCorrect={false}
        maxLength={12}
      />
      <TextField
        label="Nouveau mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        hint="8 caractères minimum, dont une lettre et un chiffre."
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button label="Changer mon mot de passe" onPress={reset} loading={loading} />
      <Button label="Renvoyer un code" variant="ghost" onPress={requestCode} />
    </AuthLayout>
  );
}
