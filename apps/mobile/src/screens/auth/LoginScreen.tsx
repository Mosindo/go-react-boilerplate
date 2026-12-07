import { useMutation } from "@tanstack/react-query";
import React, { useRef, useState } from "react";
import { StyleSheet, View, type TextInput } from "react-native";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { normalizeEmail, validateEmail } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { Banner, Button, Header, Screen, Text, TextField } from "../../ui";

export function LoginScreen({ navigation }: RootScreenProps<"Login">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);
  const passwordRef = useRef<TextInput>(null);

  const login = useMutation({
    mutationFn: () => authApi.login(normalizeEmail(email), password),
    onSuccess: signIn
  });

  const emailError = touched ? validateEmail(email) : null;
  const submit = () => {
    setTouched(true);
    if (validateEmail(email) || !password) return;
    login.mutate();
  };

  return (
    <Screen scroll keyboard testID="login-screen">
      <Header onBack={navigation.goBack} />
      <View style={styles.form}>
        <Text variant="title">Bon retour parmi nous</Text>
        {login.error ? <Banner message={errorMessage(login.error)} /> : null}
        <TextField
          testID="login-email"
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          returnKeyType="next"
          onSubmitEditing={() => passwordRef.current?.focus()}
          error={emailError}
        />
        <TextField
          ref={passwordRef}
          testID="login-password"
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
          autoComplete="current-password"
          textContentType="password"
          returnKeyType="go"
          onSubmitEditing={submit}
          error={touched && !password ? "Saisissez votre mot de passe." : null}
        />
        <Button label="Se connecter" onPress={submit} loading={login.isPending} testID="login-submit" />
        <Button
          label="Mot de passe oublié ?"
          variant="ghost"
          size="md"
          onPress={() => navigation.navigate("ForgotPassword", { email: normalizeEmail(email) })}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 12, maxWidth: 520, width: "100%", alignSelf: "center" }
});
