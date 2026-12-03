import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthStackParamList } from "../../navigation/types";
import { AppText, Button, Header, Screen, TextField } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Register">;

export default function RegisterScreen({ navigation }: Props) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const register = useMutation({
    mutationFn: () => authApi.register(email.trim(), password),
    onSuccess: signIn,
    onError: (e) => setError(errorMessage(e))
  });

  const emailError = touched && !isValidEmail(email) ? "Adresse e-mail invalide." : null;
  const passwordError = touched ? passwordProblem(password) : null;

  const submit = () => {
    setTouched(true);
    setError(null);
    if (!isValidEmail(email) || passwordProblem(password)) {
      return;
    }
    register.mutate();
  };

  return (
    <Screen edges={["top", "bottom"]} keyboard padded={false} scroll>
      <Header onBack={navigation.goBack} title="Créer un compte" />
      <View style={styles.form}>
        <AppText tone="muted">
          Quelques secondes suffisent. Votre e-mail n’est jamais visible par les autres membres.
        </AppText>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          error={emailError}
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          testID="register-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="new-password"
          error={passwordError}
          hint="8 caractères minimum, avec des lettres et des chiffres."
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secure
          testID="register-password"
          textContentType="newPassword"
          value={password}
        />
        {error ? (
          <AppText accessibilityLiveRegion="polite" testID="register-error" tone="danger">
            {error}
          </AppText>
        ) : null}
        <Button label="Continuer" loading={register.isPending} onPress={submit} testID="register-submit" />
        <AppText align="center" tone="subtle" variant="caption">
          En créant un compte, vous confirmez avoir au moins 18 ans et vous engagez à respecter les autres membres.
        </AppText>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingHorizontal: 20, paddingTop: 8 }
});
