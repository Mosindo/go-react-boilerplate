import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/errors";
import type { AuthScreenProps } from "../../navigation/types";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import { spacing } from "../../theme";
import { Button, Header, Input, Screen, Text, showToast } from "../../ui";

export default function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const [step, setStep] = useState<"email" | "code">("email");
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
      await authApi.forgotPassword(email);
      setStep("code");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    const problem = passwordProblem(password);
    if (code.trim().length < 8 || problem) {
      setError(problem ?? "Le code contient 8 caractères.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.resetPassword(email, code, password);
      showToast("Mot de passe modifié. Connectez-vous.", "success");
      navigation.replace("SignIn");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll header={<Header onBack={navigation.goBack} />}>
      <View style={styles.form}>
        <Text variant="title">Mot de passe oublié</Text>
        {step === "email" ? (
          <>
            <Text tone="muted">Nous vous envoyons un code à 8 caractères, valable 30 minutes.</Text>
            <Input
              label="E-mail"
              value={email}
              onChangeText={setEmail}
              autoCapitalize="none"
              keyboardType="email-address"
              error={error}
            />
            <Button label="Recevoir un code" loading={busy} onPress={requestCode} />
          </>
        ) : (
          <>
            <Text tone="muted">
              Si un compte existe pour {email}, un code vient d&apos;être envoyé. Pensez à vérifier vos spams.
            </Text>
            <Input label="Code" value={code} onChangeText={setCode} autoCapitalize="characters" maxLength={12} />
            <Input
              label="Nouveau mot de passe"
              value={password}
              onChangeText={setPassword}
              secureTextEntry
              autoComplete="new-password"
              error={error}
            />
            <Button label="Changer mon mot de passe" loading={busy} onPress={reset} />
            <Button label="Renvoyer un code" variant="ghost" size="md" onPress={requestCode} />
          </>
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.md }
});
