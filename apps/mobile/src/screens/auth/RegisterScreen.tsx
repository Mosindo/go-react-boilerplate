import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import type { RootScreenProps } from "../../navigation/types";
import { colors, spacing } from "../../theme/tokens";
import { Button, Screen, Text, TextField } from "../../ui";
import { isValidEmail, passwordProblem } from "../../utils/validation";

export default function RegisterScreen({ navigation }: RootScreenProps<"Register">) {
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const emailError = touched && !isValidEmail(email) ? "Adresse e-mail invalide." : null;
  const passwordError = touched ? passwordProblem(password) : null;

  const submit = async () => {
    setTouched(true);
    if (!isValidEmail(email) || passwordProblem(password)) {
      return;
    }
    if (!adult) {
      setError("Vous devez confirmer avoir 18 ans ou plus.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signUp(email.trim(), password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen title="Créer un compte" onBack={() => navigation.goBack()} scroll testID="register-screen">
      <Text tone="muted">Quelques secondes, puis on construit votre profil ensemble.</Text>
      <TextField
        label="E-mail"
        value={email}
        onChangeText={setEmail}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        error={emailError}
        testID="register-email"
      />
      <TextField
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="new-password"
        textContentType="newPassword"
        hint="8 caractères minimum, avec une lettre et un chiffre."
        error={passwordError}
        testID="register-password"
      />
      <Pressable
        accessibilityRole="checkbox"
        accessibilityState={{ checked: adult }}
        onPress={() => setAdult((v) => !v)}
        style={styles.check}
        testID="register-adult"
      >
        <Ionicons
          name={adult ? "checkbox" : "square-outline"}
          size={24}
          color={adult ? colors.accent : colors.textMuted}
        />
        <Text style={styles.checkText}>J’ai 18 ans ou plus et j’accepte de respecter les autres membres.</Text>
      </Pressable>
      {error ? (
        <Text tone="danger" testID="register-error">
          {error}
        </Text>
      ) : null}
      <View style={styles.actions}>
        <Button label="Continuer" onPress={submit} loading={loading} testID="register-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  check: { flexDirection: "row", gap: spacing.sm, alignItems: "flex-start" },
  checkText: { flex: 1 },
  actions: { gap: spacing.xs }
});
