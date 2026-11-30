import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { isValidEmail } from "../../lib/validation";
import type { RootStackParamList } from "../../navigation/types";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function LoginScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "Login">) {
  const { applySession } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const login = useMutation({
    mutationFn: () => authApi.login(email.trim(), password),
    onSuccess: applySession,
    onError: (err) => setError(errorMessage(err))
  });

  const submit = () => {
    setError(null);
    if (!isValidEmail(email) || !password) {
      setError("Renseignez votre e-mail et votre mot de passe.");
      return;
    }
    login.mutate();
  };

  return (
    <Screen keyboard scroll testID="login-screen">
      <Header back title="" />
      <View style={styles.form}>
        <Text variant="title">Bon retour parmi nous</Text>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          placeholder="vous@exemple.fr"
          testID="login-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="current-password"
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secureTextEntry
          testID="login-password"
          textContentType="password"
          value={password}
        />
        {error ? (
          <Text accessibilityLiveRegion="polite" tone="danger" testID="login-error">
            {error}
          </Text>
        ) : null}
        <Button label="Se connecter" loading={login.isPending} onPress={submit} testID="login-submit" />
        <Button label="Mot de passe oublié ?" onPress={() => navigation.navigate("ForgotPassword")} variant="ghost" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: 18,
    paddingTop: 12
  }
});
