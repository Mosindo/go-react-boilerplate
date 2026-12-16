import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";
import { isValidEmail } from "../../lib/validation";

export function SignInScreen({ navigation }: AuthScreenProps<"SignIn">) {
  const { signIn } = useAuth();
  const { spacing } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || !password) {
      setError("Saisissez votre email et votre mot de passe.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await signIn(email, password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg, maxWidth: 520, width: "100%", alignSelf: "center" }}>
        <Text serif variant="title">
          Bon retour parmi nous
        </Text>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          inputMode="email"
          keyboardType="email-address"
          label="Email"
          onChangeText={setEmail}
          testID="signin-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="current-password"
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secureTextEntry
          testID="signin-password"
          textContentType="password"
          value={password}
        />
        {error ? (
          <Text accessibilityLiveRegion="polite" tone="danger">
            {error}
          </Text>
        ) : null}
        <Button label="Se connecter" loading={loading} onPress={submit} testID="signin-submit" />
        <Button label="Mot de passe oublié ?" onPress={() => navigation.navigate("ForgotPassword", { email })} variant="ghost" />
      </View>
    </Screen>
  );
}
