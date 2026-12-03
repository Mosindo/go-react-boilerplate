import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { isValidEmail } from "../../lib/validation";
import type { AuthStackParamList } from "../../navigation/types";
import { AppText, Button, Header, Screen, TextField } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Login">;

export default function LoginScreen({ navigation }: Props) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const login = useMutation({
    mutationFn: () => authApi.login(email.trim(), password),
    onSuccess: signIn,
    onError: (e) => setError(errorMessage(e))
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
    <Screen edges={["top", "bottom"]} keyboard padded={false} scroll>
      <Header onBack={navigation.goBack} title="Connexion" />
      <View style={styles.form}>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          testID="login-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="current-password"
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secure
          testID="login-password"
          textContentType="password"
          value={password}
        />
        {error ? (
          <AppText accessibilityLiveRegion="polite" testID="login-error" tone="danger">
            {error}
          </AppText>
        ) : null}
        <Button label="Se connecter" loading={login.isPending} onPress={submit} testID="login-submit" />
        <Button
          label="Mot de passe oublié ?"
          onPress={() => navigation.navigate("ForgotPassword", { email: email.trim() })}
          testID="go-forgot"
          variant="ghost"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingHorizontal: 20, paddingTop: 8 }
});
