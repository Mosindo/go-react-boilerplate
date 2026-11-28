import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import type { AuthStackParamList } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { Button, Screen, Text, TextField, spacing } from "../../ui";
import { isValidEmail } from "../../utils/validation";

type Props = NativeStackScreenProps<AuthStackParamList, "Login">;

export default function LoginScreen({ navigation }: Props) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || password.length === 0) {
      setError("Saisissez votre e-mail et votre mot de passe.");
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await signIn(email, password);
    } catch (e) {
      setError(errorMessage(e));
      setSubmitting(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={styles.form}>
        <Text variant="title">Bon retour</Text>
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          testID="login-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="current-password"
          textContentType="password"
          onSubmitEditing={submit}
          testID="login-password"
        />
        {error ? (
          <Text tone="danger" accessibilityLiveRegion="polite" testID="login-error">
            {error}
          </Text>
        ) : null}
        <Button label="Se connecter" onPress={submit} loading={submitting} testID="login-submit" />
        <Pressable accessibilityRole="link" onPress={() => navigation.navigate("ForgotPassword", { email })} style={styles.link}>
          <Text tone="primary" variant="label">
            Mot de passe oublié ?
          </Text>
        </Pressable>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.lg },
  link: { alignSelf: "center", padding: spacing.sm }
});
