import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import type { RootScreenProps } from "../../navigation/types";
import { spacing } from "../../theme/tokens";
import { Button, Screen, Text, TextField } from "../../ui";
import { isValidEmail } from "../../utils/validation";

export default function LoginScreen({ navigation }: RootScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || !password) {
      setError("Renseignez votre e-mail et votre mot de passe.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(email.trim(), password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen title="Connexion" onBack={() => navigation.goBack()} scroll testID="login-screen">
      <Text tone="muted">Content de vous revoir.</Text>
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
        autoComplete="password"
        textContentType="password"
        onSubmitEditing={submit}
        testID="login-password"
      />
      {error ? (
        <Text tone="danger" accessibilityLiveRegion="polite" testID="login-error">
          {error}
        </Text>
      ) : null}
      <View style={styles.actions}>
        <Button label="Se connecter" onPress={submit} loading={loading} testID="login-submit" />
        <Button
          label="Mot de passe oublié ?"
          variant="ghost"
          onPress={() => navigation.navigate("ForgotPassword", { email: email.trim() || undefined })}
          testID="login-forgot"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ actions: { gap: spacing.xs } });
