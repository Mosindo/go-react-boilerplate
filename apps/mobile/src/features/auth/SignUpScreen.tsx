import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { spacing, useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function SignUpScreen({ navigation }: AuthScreenProps<"SignUp">) {
  const { colors } = useTheme();
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [submitted, setSubmitted] = useState(false);

  const mutation = useMutation({ mutationFn: () => authApi.register(email.trim(), password), onSuccess: signIn });
  const emailError = submitted && !isValidEmail(email) ? "Adresse e-mail invalide." : null;
  const pwProblem = passwordProblem(password);
  const adultError = submitted && !adult ? "Vous devez confirmer avoir 18 ans ou plus." : null;

  const submit = () => {
    setSubmitted(true);
    if (!isValidEmail(email) || pwProblem || !adult) return;
    mutation.mutate();
  };

  return (
    <Screen scroll testID="signup-screen">
      <Header title="Créer un compte" subtitle="Gratuit, sans carte bancaire. Pour toujours." onBack={navigation.goBack} />
      <View style={styles.form}>
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          error={emailError}
          testID="signup-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          secureToggle
          autoComplete="new-password"
          textContentType="newPassword"
          helper="8 caractères minimum, avec au moins une lettre et un chiffre."
          error={submitted ? pwProblem : null}
          testID="signup-password"
        />
        <Pressable
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          accessibilityLabel="Je confirme avoir 18 ans ou plus"
          onPress={() => setAdult((v) => !v)}
          style={styles.checkRow}
          testID="signup-adult"
        >
          <Ionicons name={adult ? "checkbox" : "square-outline"} size={24} color={adult ? colors.primary : colors.textMuted} />
          <Text style={styles.checkText}>Je confirme avoir 18 ans ou plus et m’engage à respecter les autres membres.</Text>
        </Pressable>
        {adultError ? (
          <Text variant="caption" tone="danger">
            {adultError}
          </Text>
        ) : null}
        {mutation.isError ? (
          <Text tone="danger" accessibilityLiveRegion="polite">
            {errorMessage(mutation.error)}
          </Text>
        ) : null}
        <Button label="Continuer" onPress={submit} loading={mutation.isPending} testID="signup-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, marginTop: spacing.lg },
  checkRow: { flexDirection: "row", alignItems: "flex-start", gap: spacing.sm },
  checkText: { flex: 1 }
});
