import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { Button, Header, InlineError, Screen, Text, TextField, useToast } from "../../components";
import { isValidEmail, normalizeEmail, passwordProblem } from "../../domain/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme/ThemeProvider";

export function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors, spacing } = useTheme();
  return (
    <Screen testID="welcome-screen">
      <View style={styles.welcome}>
        <View style={[styles.logo, { backgroundColor: colors.primarySoft }]}>
          <Ionicons name="heart" size={40} color={colors.primary} />
        </View>
        <Text variant="display" align="center" style={{ marginTop: spacing.lg }}>
          Meetsme
        </Text>
        <Text variant="body" color="textMuted" align="center" style={{ marginTop: spacing.sm, maxWidth: 320 }}>
          Des rencontres sincères, près de chez vous. Gratuit, sans abonnement, sans limite de likes.
        </Text>
      </View>
      <View style={{ paddingBottom: spacing.xl }}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
        <Button
          label="J'ai déjà un compte"
          variant="secondary"
          onPress={() => navigation.navigate("Login")}
          style={{ marginTop: spacing.sm }}
          testID="welcome-login"
        />
        <Text variant="caption" color="textSubtle" align="center" style={{ marginTop: spacing.md }}>
          Réservé aux personnes majeures. En continuant, vous acceptez de respecter les autres membres.
        </Text>
      </View>
    </Screen>
  );
}

function useCredentialsForm() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);
  const emailError = touched && !isValidEmail(email) ? "Adresse email invalide." : null;
  return { email, setEmail, password, setPassword, touched, setTouched, emailError };
}

export function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  const { signIn } = useSession();
  const { spacing } = useTheme();
  const form = useCredentialsForm();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    form.setTouched(true);
    if (!isValidEmail(form.email) || !form.password) {
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(normalizeEmail(form.email), form.password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll testID="login-screen">
      <Header title="Connexion" onBack={navigation.goBack} />
      <Text color="textMuted" style={{ marginBottom: spacing.lg }}>
        Heureux de vous revoir.
      </Text>
      <InlineError message={error} />
      <TextField
        label="Email"
        value={form.email}
        onChangeText={form.setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        error={form.emailError}
        testID="login-email"
      />
      <TextField
        label="Mot de passe"
        value={form.password}
        onChangeText={form.setPassword}
        secureTextEntry
        autoComplete="password"
        textContentType="password"
        onSubmitEditing={submit}
        testID="login-password"
      />
      <Button label="Se connecter" onPress={submit} loading={loading} testID="login-submit" />
      <Button
        label="Mot de passe oublié ?"
        variant="ghost"
        onPress={() => navigation.navigate("ForgotPassword")}
        style={{ marginTop: spacing.sm }}
        testID="login-forgot"
      />
    </Screen>
  );
}

export function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  const { signUp } = useSession();
  const { spacing } = useTheme();
  const form = useCredentialsForm();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const pwdProblem = form.touched ? passwordProblem(form.password) : null;

  const submit = async () => {
    form.setTouched(true);
    if (!isValidEmail(form.email) || passwordProblem(form.password)) {
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signUp(normalizeEmail(form.email), form.password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll testID="register-screen">
      <Header title="Créer un compte" onBack={navigation.goBack} />
      <Text color="textMuted" style={{ marginBottom: spacing.lg }}>
        Quelques secondes suffisent. Votre email n’est jamais montré aux autres membres.
      </Text>
      <InlineError message={error} />
      <TextField
        label="Email"
        value={form.email}
        onChangeText={form.setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        error={form.emailError}
        testID="register-email"
      />
      <TextField
        label="Mot de passe"
        value={form.password}
        onChangeText={form.setPassword}
        secureTextEntry
        autoComplete="new-password"
        textContentType="newPassword"
        error={pwdProblem}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        onSubmitEditing={submit}
        testID="register-password"
      />
      <Button label="Continuer" onPress={submit} loading={loading} testID="register-submit" />
    </Screen>
  );
}

export function ForgotPasswordScreen({ navigation }: AuthScreenProps<"ForgotPassword">) {
  const { spacing } = useTheme();
  const [email, setEmail] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email)) {
      setError("Adresse email invalide.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.forgotPassword(normalizeEmail(email));
      navigation.navigate("ResetPassword", { email: normalizeEmail(email) });
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Screen scroll>
      <Header title="Mot de passe oublié" onBack={navigation.goBack} />
      <Text color="textMuted" style={{ marginBottom: spacing.lg }}>
        Indiquez l’email de votre compte : nous vous enverrons un code de récupération valable 30 minutes.
      </Text>
      <InlineError message={error} />
      <TextField
        label="Email"
        value={email}
        onChangeText={setEmail}
        autoCapitalize="none"
        keyboardType="email-address"
        autoComplete="email"
        testID="forgot-email"
      />
      <Button label="Recevoir un code" onPress={submit} loading={loading} testID="forgot-submit" />
    </Screen>
  );
}

export function ResetPasswordScreen({ navigation, route }: AuthScreenProps<"ResetPassword">) {
  const { spacing } = useTheme();
  const toast = useToast();
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(password);
    if (code.trim().length < 8 || problem) {
      setError(problem ?? "Le code contient 8 caractères.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.resetPassword(route.params.email, code, password);
      toast("Mot de passe modifié. Connectez-vous.", "success");
      navigation.popToTop();
      navigation.navigate("Login");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Screen scroll>
      <Header title="Nouveau mot de passe" onBack={navigation.goBack} />
      <Text color="textMuted" style={{ marginBottom: spacing.lg }}>
        Si un compte existe pour {route.params.email}, un code vient d’être envoyé. Pensez à vérifier vos spams.
      </Text>
      <InlineError message={error} />
      <TextField label="Code reçu" value={code} onChangeText={setCode} autoCapitalize="characters" placeholder="ABCD-EFGH" />
      <TextField
        label="Nouveau mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
      />
      <Button label="Changer le mot de passe" onPress={submit} loading={loading} />
      <Text variant="caption" color="textSubtle" align="center" style={{ marginTop: spacing.md }}>
        Pour votre sécurité, tous vos appareils seront déconnectés.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  welcome: { flex: 1, alignItems: "center", justifyContent: "center" },
  logo: { width: 88, height: 88, borderRadius: 44, alignItems: "center", justifyContent: "center" }
});
