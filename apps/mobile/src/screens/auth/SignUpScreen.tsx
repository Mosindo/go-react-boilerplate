import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/errors";
import type { AuthScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import { spacing, useTheme } from "../../theme";
import { Button, Header, Input, Screen, Text } from "../../ui";

export default function SignUpScreen({ navigation }: AuthScreenProps<"SignUp">) {
  const { signUp } = useSession();
  const { colors } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [errors, setErrors] = useState<{ email?: string; password?: string; confirm?: string; form?: string }>({});
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    const next: typeof errors = {};
    if (!isValidEmail(email)) next.email = "Adresse e-mail invalide.";
    const pw = passwordProblem(password);
    if (pw) next.password = pw;
    if (password !== confirmPassword) next.confirm = "Les mots de passe ne correspondent pas.";
    if (!adult) next.form = "Vous devez confirmer avoir 18 ans ou plus.";
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    setBusy(true);
    try {
      await signUp(email, password);
    } catch (e) {
      setErrors({ form: errorMessage(e) });
      setBusy(false);
    }
  };

  return (
    <Screen scroll header={<Header onBack={navigation.goBack} />}>
      <View style={styles.form}>
        <Text variant="title">Créer un compte</Text>
        <Text tone="muted">Gratuit, pour de vrai. Aucune fonctionnalité payante.</Text>
        <Input
          label="E-mail"
          testID="signup-email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          error={errors.email}
        />
        <Input
          label="Mot de passe"
          testID="signup-password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="new-password"
          textContentType="newPassword"
          helper="8 caractères minimum, avec une lettre et un chiffre."
          error={errors.password}
        />
        <Input
          label="Confirmer le mot de passe"
          testID="signup-confirm"
          value={confirmPassword}
          onChangeText={setConfirmPassword}
          secureTextEntry
          autoComplete="new-password"
          error={errors.confirm}
        />
        <Pressable
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          aria-checked={adult}
          testID="signup-adult"
          onPress={() => setAdult((v) => !v)}
          style={styles.check}
        >
          <Ionicons
            name={adult ? "checkbox" : "square-outline"}
            size={24}
            color={adult ? colors.primary : colors.textMuted}
          />
          <Text style={styles.flex}>J&apos;ai 18 ans ou plus et je m&apos;engage à respecter les autres membres.</Text>
        </Pressable>
        {errors.form ? <Text tone="danger">{errors.form}</Text> : null}
        <Button label="Créer mon compte" testID="signup-submit" loading={busy} onPress={submit} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.md },
  check: { flexDirection: "row", gap: spacing.sm, alignItems: "flex-start" },
  flex: { flex: 1 }
});
