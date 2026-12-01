import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { isValidEmail, normalizeEmail } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Screen, Text, TextField } from "../../ui";
import { BrandMark } from "./BrandMark";

export function SignInScreen({ navigation }: RootScreenProps<"SignIn">) {
  const styles = useStyles(makeStyles);
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || password.length === 0) {
      setError("Saisissez votre e-mail et votre mot de passe.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await signIn(normalizeEmail(email), password);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen edges={["top", "bottom"]} scroll testID="signin-screen">
      <BrandMark />
      <View style={styles.form}>
        <Text variant="title">Bon retour 👋</Text>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          testID="signin-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="current-password"
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secureTextEntry
          testID="signin-password"
          textContentType="password"
          value={password}
        />
        {error ? (
          <Text accessibilityLiveRegion="polite" color="danger" testID="signin-error">
            {error}
          </Text>
        ) : null}
        <Button label="Se connecter" loading={busy} onPress={submit} testID="signin-submit" />
        <Button
          label="Mot de passe oublié ?"
          onPress={() => navigation.navigate("ForgotPassword", { email })}
          variant="ghost"
        />
      </View>
      <View style={styles.footer}>
        <Text color="textMuted">Pas encore de compte ?</Text>
        <Button
          label="Créer un compte gratuit"
          onPress={() => navigation.replace("SignUp")}
          testID="go-signup"
          variant="secondary"
        />
      </View>
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    form: { gap: t.spacing.md, marginTop: t.spacing.lg },
    footer: { gap: t.spacing.xs, marginTop: t.spacing.xl, alignItems: "stretch" }
  });
