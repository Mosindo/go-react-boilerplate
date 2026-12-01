import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Screen, Text, TextField } from "../../ui";
import { BrandMark } from "./BrandMark";

export function SignUpScreen({ navigation }: RootScreenProps<"SignUp">) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const pwdIssue = password.length > 0 ? passwordProblem(password) : null;

  const submit = async () => {
    if (!isValidEmail(email)) {
      setError("Cette adresse e-mail ne semble pas valide.");
      return;
    }
    const issue = passwordProblem(password);
    if (issue) {
      setError(issue);
      return;
    }
    if (!adult) {
      setError("Vous devez confirmer avoir 18 ans ou plus.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await signUp(normalizeEmail(email), password);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen edges={["top", "bottom"]} scroll testID="signup-screen">
      <BrandMark />
      <View style={styles.form}>
        <Text variant="title">Créer un compte</Text>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          testID="signup-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="new-password"
          error={pwdIssue}
          hint="8 caractères minimum, avec une lettre et un chiffre."
          label="Mot de passe"
          onChangeText={setPassword}
          secureTextEntry
          testID="signup-password"
          textContentType="newPassword"
          value={password}
        />
        <Pressable
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          onPress={() => setAdult((v) => !v)}
          style={styles.check}
          testID="signup-adult"
        >
          <Ionicons
            color={adult ? theme.colors.primary : theme.colors.textSubtle}
            name={adult ? "checkbox" : "square-outline"}
            size={24}
          />
          <Text style={styles.checkLabel}>J’ai 18 ans ou plus et je m’engage à respecter les autres membres.</Text>
        </Pressable>
        {error ? (
          <Text accessibilityLiveRegion="polite" color="danger" testID="signup-error">
            {error}
          </Text>
        ) : null}
        <Button label="Commencer" loading={busy} onPress={submit} testID="signup-submit" />
        <Text align="center" color="textSubtle" variant="caption">
          100 % gratuit : pas d’abonnement, pas de likes limités, pas de publicité.
        </Text>
      </View>
      <View style={styles.footer}>
        <Text color="textMuted">Déjà membre ?</Text>
        <Button
          label="Se connecter"
          onPress={() => navigation.replace("SignIn")}
          testID="go-signin"
          variant="secondary"
        />
      </View>
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    form: { gap: t.spacing.md, marginTop: t.spacing.lg },
    check: { flexDirection: "row", gap: t.spacing.sm, alignItems: "flex-start" },
    checkLabel: { flex: 1 },
    footer: { gap: t.spacing.xs, marginTop: t.spacing.xl }
  });
