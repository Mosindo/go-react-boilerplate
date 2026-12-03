import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthStackParamList } from "../../navigation/types";
import { AppText, Button, Header, Screen, TextField, showToast } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "ForgotPassword">;

export default function ForgotPasswordScreen({ navigation, route }: Props) {
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [step, setStep] = useState<"request" | "reset">("request");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const request = useMutation({
    mutationFn: () => authApi.forgotPassword(email.trim()),
    onSuccess: () => {
      setStep("reset");
      setError(null);
    },
    onError: (e) => setError(errorMessage(e))
  });

  const reset = useMutation({
    mutationFn: () => authApi.resetPassword(email.trim(), code.trim(), password),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.navigate("Login");
    },
    onError: (e) => setError(errorMessage(e))
  });

  return (
    <Screen edges={["top", "bottom"]} keyboard padded={false} scroll>
      <Header onBack={navigation.goBack} title="Récupérer mon compte" />
      <View style={styles.form}>
        {step === "request" ? (
          <>
            <AppText tone="muted">
              Indiquez l’e-mail de votre compte. Si un compte existe, vous recevrez un code de récupération valable 30
              minutes.
            </AppText>
            <TextField
              autoCapitalize="none"
              inputMode="email"
              keyboardType="email-address"
              label="E-mail"
              onChangeText={setEmail}
              testID="forgot-email"
              value={email}
            />
            {error ? <AppText tone="danger">{error}</AppText> : null}
            <Button
              disabled={!isValidEmail(email)}
              label="Recevoir un code"
              loading={request.isPending}
              onPress={() => request.mutate()}
              testID="forgot-submit"
            />
          </>
        ) : (
          <>
            <AppText tone="muted">
              Saisissez le code reçu par e-mail à {email.trim()} puis choisissez un nouveau mot de passe. Toutes vos
              sessions seront déconnectées.
            </AppText>
            <TextField
              autoCapitalize="characters"
              autoCorrect={false}
              label="Code de récupération"
              maxLength={12}
              onChangeText={setCode}
              testID="reset-code"
              value={code}
            />
            <TextField
              error={password ? passwordProblem(password) : null}
              label="Nouveau mot de passe"
              onChangeText={setPassword}
              secure
              testID="reset-password"
              value={password}
            />
            {error ? <AppText tone="danger">{error}</AppText> : null}
            <Button
              disabled={code.trim().length < 8 || !!passwordProblem(password)}
              label="Changer le mot de passe"
              loading={reset.isPending}
              onPress={() => reset.mutate()}
              testID="reset-submit"
            />
            <Button label="Renvoyer un code" onPress={() => request.mutate()} variant="ghost" />
          </>
        )}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingHorizontal: 20, paddingTop: 8 }
});
