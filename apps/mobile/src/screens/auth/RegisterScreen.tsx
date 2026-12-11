import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import type { AuthScreenProps } from "../../navigation/types";
import { FormScreen } from "../../shared/layout";
import { Button, Input, Notice, Text, colors, spacing } from "../../shared/ui";

export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "8 caractères minimum.";
  }
  if (new TextEncoder().encode(password).length > 72) {
    return "72 caractères maximum.";
  }
  if (!/\p{L}/u.test(password) || !/\d/.test(password)) {
    return "Au moins une lettre et un chiffre.";
  }
  return null;
}

export default function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [adult, setAdult] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(password);
    if (!email.trim()) {
      setError("Renseignez votre email.");
      return;
    }
    if (problem) {
      setError(`Mot de passe trop faible : ${problem}`);
      return;
    }
    if (password !== confirm) {
      setError("Les mots de passe ne correspondent pas.");
      return;
    }
    if (!adult) {
      setError("Vous devez confirmer avoir 18 ans ou plus.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await signIn(await authApi.register(email.trim(), password));
    } catch (err) {
      setError(errorMessage(err));
      setLoading(false);
    }
  };

  return (
    <FormScreen testID="register-screen">
      <Text variant="title" weight="bold">
        Créer votre compte
      </Text>
      <Text tone="muted">Gratuit, aujourd’hui comme demain.</Text>
      <Input
        autoCapitalize="none"
        autoComplete="email"
        inputMode="email"
        label="Email"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="register-email"
        value={email}
      />
      <Input
        autoComplete="new-password"
        helperText="8 caractères minimum, avec au moins une lettre et un chiffre."
        label="Mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="register-password"
        value={password}
      />
      <Input autoComplete="new-password" label="Confirmer le mot de passe" onChangeText={setConfirm} secureTextEntry testID="register-confirm" value={confirm} />
      <Pressable
        accessibilityRole="checkbox"
        accessibilityState={{ checked: adult }}
        onPress={() => setAdult((v) => !v)}
        style={styles.checkRow}
        testID="register-adult"
      >
        <Ionicons color={adult ? colors.primary : colors.textMuted} name={adult ? "checkbox" : "square-outline"} size={24} />
        <Text style={styles.checkLabel}>J’ai 18 ans ou plus et je m’engage à respecter les autres membres.</Text>
      </Pressable>
      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label="Créer mon compte" loading={loading} onPress={submit} size="lg" testID="register-submit" />
      <View style={styles.footer}>
        <Button label="J'ai déjà un compte" onPress={() => navigation.replace("Login")} variant="ghost" />
      </View>
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  checkRow: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md
  },
  checkLabel: {
    flex: 1
  },
  footer: {
    alignItems: "center"
  }
});
