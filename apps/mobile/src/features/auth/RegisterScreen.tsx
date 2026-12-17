import { Ionicons } from "@expo/vector-icons";
import React, { useState } from "react";
import { Pressable, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  const { signIn } = useAuth();
  const { colors, spacing } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [accepted, setAccepted] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [busy, setBusy] = useState(false);
  const [serverError, setServerError] = useState<string | null>(null);

  const emailError = submitted && !isValidEmail(email) ? "Adresse email invalide." : null;
  const passwordError = submitted ? passwordProblem(password) : null;

  const submit = async () => {
    setSubmitted(true);
    setServerError(null);
    if (!isValidEmail(email) || passwordProblem(password) || !accepted) {
      return;
    }
    setBusy(true);
    try {
      await signIn(await authApi.register(email.trim(), password));
    } catch (error) {
      setServerError(errorMessage(error));
      setBusy(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg }}>
        <View style={{ gap: spacing.xs }}>
          <Text variant="title" accessibilityRole="header">
            Crée ton compte
          </Text>
          <Text tone="muted">Ça prend une minute. Ensuite on construit ton profil ensemble.</Text>
        </View>
        <TextField
          label="Email"
          testID="register-email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          error={emailError}
        />
        <TextField
          label="Mot de passe"
          testID="register-password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="new-password"
          textContentType="newPassword"
          hint="8 caractères minimum, avec une lettre et un chiffre."
          error={passwordError}
        />
        <Pressable
          testID="register-consent"
          accessibilityRole="checkbox"
          accessibilityState={{ checked: accepted }}
          accessibilityLabel="J'ai 18 ans ou plus et j'accepte les règles de la communauté"
          onPress={() => setAccepted((v) => !v)}
          style={{ flexDirection: "row", gap: spacing.sm, alignItems: "flex-start" }}
        >
          <Ionicons name={accepted ? "checkbox" : "square-outline"} size={24} color={accepted ? colors.primary : colors.textMuted} />
          <Text variant="caption" tone={submitted && !accepted ? "danger" : "muted"} style={{ flex: 1 }}>
            J&apos;ai 18 ans ou plus et je m&apos;engage à respecter les autres membres : bienveillance, consentement et aucune forme de harcèlement.
          </Text>
        </Pressable>
        {serverError ? (
          <Text tone="danger" accessibilityLiveRegion="polite">
            {serverError}
          </Text>
        ) : null}
        <Button label="Créer mon compte" testID="register-submit" loading={busy} onPress={submit} />
        <Button label="J'ai déjà un compte" variant="ghost" onPress={() => navigation.replace("Login")} />
      </View>
    </Screen>
  );
}
