import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import { register } from "../../api/auth";
import { ApiError, errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import { useTheme } from "../../theme";
import { Button, Screen, Text, TextField } from "../../ui";
import { normalizeEmail, validateEmail, validatePassword } from "../../utils/validation";

type Errors = { email?: string; password?: string; terms?: string; form?: string };

export default function RegisterScreen() {
  const theme = useTheme();
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [accepted, setAccepted] = useState(false);
  const [errors, setErrors] = useState<Errors>({});

  const mutation = useMutation({
    mutationFn: () => register(normalizeEmail(email), password),
    onSuccess: (session) => signIn(session),
    onError: (error) => {
      if (error instanceof ApiError && error.status === 409) {
        setErrors({ email: "Un compte existe déjà avec cet e-mail." });
        return;
      }
      if (error instanceof ApiError && error.fields.password) {
        setErrors({ password: "Au moins 8 caractères, une lettre et un chiffre." });
        return;
      }
      setErrors({ form: errorMessage(error) });
    }
  });

  const submit = () => {
    const next: Errors = {
      email: validateEmail(email) ?? undefined,
      password: validatePassword(password) ?? undefined,
      terms: accepted ? undefined : "Vous devez accepter les conditions pour continuer."
    };
    setErrors(next);
    if (!next.email && !next.password && !next.terms) {
      mutation.mutate();
    }
  };

  return (
    <Screen edges={["bottom"]} scroll testID="register-screen">
      <Text variant="title">Créer votre compte</Text>
      <Text color="textMuted">Gratuit, pour de vrai. Il vous faut simplement avoir 18 ans ou plus.</Text>
      <TextField
        autoCapitalize="none"
        autoComplete="email"
        error={errors.email}
        inputMode="email"
        keyboardType="email-address"
        label="E-mail"
        onChangeText={setEmail}
        placeholder="vous@exemple.fr"
        testID="register-email"
        value={email}
      />
      <TextField
        autoComplete="new-password"
        error={errors.password}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        label="Mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="register-password"
        value={password}
      />
      <Pressable
        accessibilityLabel="J'ai 18 ans ou plus et j'accepte les conditions d'utilisation et la politique de confidentialité"
        accessibilityRole="checkbox"
        aria-checked={accepted}
        hitSlop={6}
        onPress={() => setAccepted((value) => !value)}
        style={styles.terms}
        testID="register-terms"
      >
        <View
          style={[
            styles.checkbox,
            {
              borderColor: errors.terms ? theme.colors.danger : theme.colors.borderStrong,
              backgroundColor: accepted ? theme.colors.accent : theme.colors.surface
            }
          ]}
        >
          {accepted ? <Ionicons color={theme.colors.onAccent} name="checkmark" size={16} /> : null}
        </View>
        <Text style={styles.flex}>
          J&apos;ai 18 ans ou plus et j&apos;accepte les conditions d&apos;utilisation et la politique de confidentialité.
        </Text>
      </Pressable>
      {errors.terms ? (
        <Text color="danger" variant="caption">
          {errors.terms}
        </Text>
      ) : null}
      {errors.form ? (
        <Text accessibilityLiveRegion="polite" color="danger">
          {errors.form}
        </Text>
      ) : null}
      <Button label="Créer mon compte" loading={mutation.isPending} onPress={submit} testID="register-submit" />
    </Screen>
  );
}

const styles = StyleSheet.create({
  terms: { flexDirection: "row", gap: 12, alignItems: "flex-start" },
  checkbox: { width: 24, height: 24, borderRadius: 7, borderWidth: 2, alignItems: "center", justifyContent: "center" },
  flex: { flex: 1 }
});
