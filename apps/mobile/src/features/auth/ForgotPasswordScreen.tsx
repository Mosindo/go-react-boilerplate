import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { requestPasswordReset, resetPassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";

export function ForgotPasswordScreen({ navigation, route }: RootScreenProps<"ForgotPassword">) {
  const styles = useStyles(makeStyles);
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [step, setStep] = useState<"request" | "reset">("request");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const request = async () => {
    if (!isValidEmail(email)) {
      setError("Saisissez l'e-mail de votre compte.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await requestPasswordReset(normalizeEmail(email));
      setStep("reset");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    const issue = passwordProblem(password);
    if (code.trim().length < 10) {
      setError("Le code reçu contient 10 caractères.");
      return;
    }
    if (issue) {
      setError(issue);
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await resetPassword(normalizeEmail(email), code.trim().toUpperCase(), password);
      showToast("Mot de passe mis à jour. Vous pouvez vous connecter.", "success");
      navigation.replace("SignIn");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen edges={["top", "bottom"]}>
      <Header onBack={() => navigation.goBack()} title="Récupérer mon compte" />
      <View style={styles.body}>
        {step === "request" ? (
          <>
            <Text color="textMuted">
              Indiquez l’e-mail de votre compte. Si un compte existe, vous recevrez un code valable 30 minutes.
            </Text>
            <TextField
              autoCapitalize="none"
              inputMode="email"
              keyboardType="email-address"
              label="E-mail"
              onChangeText={setEmail}
              value={email}
            />
            {error ? <Text color="danger">{error}</Text> : null}
            <Button label="Recevoir un code" loading={busy} onPress={request} />
          </>
        ) : (
          <>
            <Text color="textMuted">Saisissez le code reçu par e-mail et choisissez un nouveau mot de passe.</Text>
            <TextField
              autoCapitalize="characters"
              autoCorrect={false}
              label="Code de récupération"
              maxLength={12}
              onChangeText={setCode}
              value={code}
            />
            <TextField
              hint="8 caractères minimum, avec une lettre et un chiffre."
              label="Nouveau mot de passe"
              onChangeText={setPassword}
              secureTextEntry
              textContentType="newPassword"
              value={password}
            />
            {error ? <Text color="danger">{error}</Text> : null}
            <Button label="Mettre à jour" loading={busy} onPress={reset} />
            <Button label="Renvoyer un code" onPress={request} variant="ghost" />
          </>
        )}
      </View>
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    body: { padding: t.spacing.lg, gap: t.spacing.md, width: "100%", maxWidth: 640, alignSelf: "center" }
  });
