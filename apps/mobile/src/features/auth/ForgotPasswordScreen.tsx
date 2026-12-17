import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Header, Screen, Text, TextField, toast } from "../../ui";

export function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const { spacing } = useTheme();
  const [step, setStep] = useState<"email" | "code">("email");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const requestCode = async () => {
    setError(null);
    if (!isValidEmail(email)) {
      setError("Adresse email invalide.");
      return;
    }
    setBusy(true);
    try {
      await authApi.forgotPassword(email.trim());
      setStep("code");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    setError(null);
    const problem = passwordProblem(password);
    if (code.trim().length < 6 || problem) {
      setError(problem ?? "Saisis le code reçu par email.");
      return;
    }
    setBusy(true);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      toast("Mot de passe modifié. Tu peux te connecter.", "success");
      navigation.navigate("Login");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg }}>
        <View style={{ gap: spacing.xs }}>
          <Text variant="title" accessibilityRole="header">
            Mot de passe oublié
          </Text>
          <Text tone="muted">
            {step === "email"
              ? "Indique ton email : si un compte existe, tu recevras un code de réinitialisation valable 30 minutes."
              : `Si un compte existe pour ${email.trim()}, un code vient d'être envoyé. Pense à vérifier tes spams.`}
          </Text>
        </View>
        {step === "email" ? (
          <>
            <TextField label="Email" value={email} onChangeText={setEmail} autoCapitalize="none" keyboardType="email-address" autoComplete="email" />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Recevoir un code" loading={busy} onPress={requestCode} />
          </>
        ) : (
          <>
            <TextField
              label="Code reçu"
              value={code}
              onChangeText={(v) => setCode(v.toUpperCase())}
              autoCapitalize="characters"
              autoCorrect={false}
              maxLength={16}
            />
            <TextField
              label="Nouveau mot de passe"
              value={password}
              onChangeText={setPassword}
              secureTextEntry
              autoComplete="new-password"
              hint="8 caractères minimum, avec une lettre et un chiffre."
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Changer mon mot de passe" loading={busy} onPress={reset} />
            <Button label="Renvoyer un code" variant="ghost" onPress={requestCode} />
          </>
        )}
      </View>
    </Screen>
  );
}
