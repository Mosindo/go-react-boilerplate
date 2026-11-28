import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../state/auth";
import { Button, Screen, Text, TextField, colors, spacing } from "../../ui";
import { isValidEmail, passwordProblem } from "../../utils/validation";

export default function RegisterScreen() {
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [errors, setErrors] = useState<{ email?: string; password?: string; adult?: string; form?: string }>({});
  const [submitting, setSubmitting] = useState(false);

  const submit = async () => {
    const next: typeof errors = {};
    if (!isValidEmail(email)) next.email = "Adresse e-mail invalide.";
    const pw = passwordProblem(password);
    if (pw) next.password = pw;
    if (!adult) next.adult = "Vous devez confirmer avoir 18 ans ou plus.";
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    setSubmitting(true);
    try {
      await signUp(email, password);
    } catch (e) {
      setErrors({ form: errorMessage(e) });
      setSubmitting(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={styles.form}>
        <Text variant="title">Créer un compte</Text>
        <Text tone="muted">Gratuit, pour toujours. Votre e-mail n’est jamais visible par les autres membres.</Text>
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          error={errors.email}
          testID="register-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="new-password"
          textContentType="newPassword"
          hint="8 caractères minimum, avec au moins une lettre et un chiffre."
          error={errors.password}
          testID="register-password"
        />
        <Pressable
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          onPress={() => setAdult((v) => !v)}
          style={styles.checkRow}
          testID="register-adult"
        >
          <Ionicons name={adult ? "checkbox" : "square-outline"} size={24} color={adult ? colors.primary : colors.textSubtle} />
          <Text style={styles.checkText}>J’ai 18 ans ou plus et je m’engage à respecter les autres membres.</Text>
        </Pressable>
        {errors.adult ? <Text tone="danger">{errors.adult}</Text> : null}
        {errors.form ? (
          <Text tone="danger" testID="register-error">
            {errors.form}
          </Text>
        ) : null}
        <Button label="Continuer" onPress={submit} loading={submitting} testID="register-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.lg },
  checkRow: { flexDirection: "row", gap: spacing.sm, alignItems: "flex-start" },
  checkText: { flex: 1 }
});
