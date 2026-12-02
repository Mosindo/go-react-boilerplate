import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import { isValidEmail } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { spacing } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function SignInScreen({ navigation }: AuthScreenProps<"SignIn">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [submitted, setSubmitted] = useState(false);

  const mutation = useMutation({ mutationFn: () => authApi.login(email.trim(), password), onSuccess: signIn });
  const emailError = submitted && !isValidEmail(email) ? "Adresse e-mail invalide." : null;
  const passwordError = submitted && !password ? "Saisissez votre mot de passe." : null;

  const submit = () => {
    setSubmitted(true);
    if (!isValidEmail(email) || !password) return;
    mutation.mutate();
  };

  return (
    <Screen scroll testID="signin-screen">
      <Header title="Bon retour" subtitle="Connectez-vous pour retrouver vos matchs." onBack={navigation.goBack} />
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
          testID="signin-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          secureToggle
          autoComplete="current-password"
          textContentType="password"
          onSubmitEditing={submit}
          error={passwordError}
          testID="signin-password"
        />
        {mutation.isError ? (
          <Text tone="danger" accessibilityLiveRegion="polite">
            {errorMessage(mutation.error)}
          </Text>
        ) : null}
        <Button label="Se connecter" onPress={submit} loading={mutation.isPending} testID="signin-submit" />
        <Button label="Mot de passe oublié ?" variant="ghost" onPress={() => navigation.navigate("ForgotPassword")} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.md, marginTop: spacing.lg } });
