import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import type { AuthStackParamList } from "../../navigation/types";
import { Button, Screen, Text, TextField, TopBar } from "../../ui";
import { isValidEmail } from "../../utils/validation";

type Props = NativeStackScreenProps<AuthStackParamList, "Login">;

export default function LoginScreen({ navigation }: Props) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || !password) {
      setError("Entrez votre email et votre mot de passe.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await signIn(await authApi.login(email.trim(), password));
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard testID="login-screen">
      <TopBar back />
      <View style={styles.body}>
        <Text variant="title">Bon retour 👋</Text>
        <Text tone="muted">Connectez-vous pour retrouver vos matchs.</Text>
        <TextField
          label="Email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          placeholder="vous@exemple.fr"
          testID="login-email"
        />
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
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
        <Button label="Se connecter" onPress={submit} loading={loading} size="lg" testID="login-submit" />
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

const styles = StyleSheet.create({ body: { gap: 16, paddingTop: 8 } });
