import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { AuthStackParamList } from "../../navigation/types";
import { Button, Screen, Text, TextField, TopBar, showToast } from "../../ui";
import { isValidEmail, passwordProblem } from "../../utils/validation";

type Props = NativeStackScreenProps<AuthStackParamList, "ForgotPassword">;

export default function ForgotPasswordScreen({ navigation, route }: Props) {
  const [step, setStep] = useState<"request" | "reset">("request");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const requestCode = async () => {
    if (!isValidEmail(email)) {
      setError("Adresse email invalide.");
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
    if (!/^\d{8}$/.test(code.trim())) {
      setError("Le code contient 8 chiffres.");
      return;
    }
    if (problem) {
      setError(problem);
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.resetPassword(email.trim(), code.trim(), password);
      showToast("Mot de passe modifié. Connectez-vous.", "success");
      navigation.navigate("Login");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard testID="forgot-screen">
      <TopBar back />
      <View style={styles.body}>
        <Text variant="title">Récupérer mon compte</Text>
        {step === "request" ? (
          <>
            <Text tone="muted">Nous vous envoyons un code à 8 chiffres par email, valable 15 minutes.</Text>
            <TextField
              label="Email"
              value={email}
              onChangeText={setEmail}
              autoCapitalize="none"
              keyboardType="email-address"
              autoComplete="email"
              testID="forgot-email"
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Recevoir un code" onPress={requestCode} loading={loading} size="lg" testID="forgot-submit" />
          </>
        ) : (
          <>
            <Text tone="muted">Si un compte existe pour {email.trim()}, un code vient d’être envoyé. Pensez à vérifier vos spams.</Text>
            <TextField
              label="Code reçu"
              value={code}
              onChangeText={(v) => setCode(v.replace(/\D/g, "").slice(0, 8))}
              keyboardType="number-pad"
              autoComplete="one-time-code"
              textContentType="oneTimeCode"
              placeholder="12345678"
              testID="reset-code"
            />
            <TextField
              label="Nouveau mot de passe"
              value={password}
              onChangeText={setPassword}
              secureToggle
              autoComplete="new-password"
              testID="reset-password"
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Changer le mot de passe" onPress={reset} loading={loading} size="lg" testID="reset-submit" />
            <Button label="Renvoyer un code" variant="ghost" onPress={() => setStep("request")} />
          </>
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16, paddingTop: 8 } });
