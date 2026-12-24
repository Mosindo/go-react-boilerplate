import { useNavigation } from "@react-navigation/native";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import { Button, Chip, Screen, Text, TextField, TopBar } from "../../ui";
import { isValidEmail, passwordProblem } from "../../utils/validation";

export default function RegisterScreen() {
  const navigation = useNavigation();
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const emailError = touched && !isValidEmail(email) ? "Adresse email invalide." : null;
  const passwordError = touched ? passwordProblem(password) : null;

  const submit = async () => {
    setTouched(true);
    if (!isValidEmail(email) || passwordProblem(password)) {
      return;
    }
    if (!adult) {
      setError("Confirmez que vous avez 18 ans ou plus.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(await authApi.register(email.trim(), password));
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard testID="register-screen">
      <TopBar back />
      <View style={styles.body}>
        <Text variant="title">Créer un compte</Text>
        <Text tone="muted">Gratuit, sans carte bancaire. Votre email reste privé.</Text>
        <TextField
          label="Email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          placeholder="vous@exemple.fr"
          error={emailError}
          testID="register-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
          autoComplete="new-password"
          textContentType="newPassword"
          hint="8 caractères minimum, avec au moins une lettre et un chiffre."
          error={passwordError}
          testID="register-password"
        />
        <Chip
          label="J'ai 18 ans ou plus et j'accepte les règles de bienveillance"
          selected={adult}
          onPress={() => setAdult((v) => !v)}
          testID="register-adult"
        />
        <Button
          label="Lire les règles et l'usage de mes données"
          variant="ghost"
          onPress={() => navigation.navigate("Guidelines")}
          testID="register-guidelines"
        />
        {error ? (
          <Text tone="danger" accessibilityLiveRegion="polite" testID="register-error">
            {error}
          </Text>
        ) : null}
        <Button label="Continuer" onPress={submit} loading={loading} size="lg" testID="register-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16, paddingTop: 8 } });
