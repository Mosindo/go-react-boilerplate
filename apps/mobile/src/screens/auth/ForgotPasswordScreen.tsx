import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AuthStackParamList } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast, spacing } from "../../ui";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../utils/validation";

type Props = NativeStackScreenProps<AuthStackParamList, "ForgotPassword">;

export default function ForgotPasswordScreen({ navigation, route }: Props) {
  const [step, setStep] = useState<"email" | "reset">("email");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const requestCode = async () => {
    if (!isValidEmail(email)) {
      setError("Adresse e-mail invalide.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.forgotPassword(normalizeEmail(email));
      setStep("reset");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    if (!/^\d{6}$/.test(code.trim())) {
      setError("Le code contient 6 chiffres.");
      return;
    }
    const pw = passwordProblem(password);
    if (pw) {
      setError(pw);
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.resetPassword(normalizeEmail(email), code.trim(), password);
      showToast("Mot de passe mis à jour. Vous pouvez vous connecter.", "success");
      navigation.replace("Login");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={styles.form}>
        <Text variant="title">Récupérer mon compte</Text>
        {step === "email" ? (
          <>
            <Text tone="muted">Saisissez l’e-mail de votre compte. Si un compte existe, vous recevrez un code à 6 chiffres.</Text>
            <TextField
              label="E-mail"
              value={email}
              onChangeText={setEmail}
              autoCapitalize="none"
              keyboardType="email-address"
              autoComplete="email"
              testID="forgot-email"
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Recevoir un code" onPress={requestCode} loading={busy} testID="forgot-submit" />
          </>
        ) : (
          <>
            <Text tone="muted">Si un compte existe pour {normalizeEmail(email)}, un code valable 15 minutes vient d’être envoyé.</Text>
            <TextField
              label="Code reçu"
              value={code}
              onChangeText={(v) => setCode(v.replace(/\D/g, "").slice(0, 6))}
              keyboardType="number-pad"
              autoComplete="one-time-code"
              textContentType="oneTimeCode"
              testID="reset-code"
            />
            <TextField
              label="Nouveau mot de passe"
              value={password}
              onChangeText={setPassword}
              secureTextEntry
              autoComplete="new-password"
              testID="reset-password"
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Changer le mot de passe" onPress={reset} loading={busy} testID="reset-submit" />
            <Button label="Renvoyer un code" variant="ghost" onPress={requestCode} disabled={busy} />
          </>
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.lg }
});
