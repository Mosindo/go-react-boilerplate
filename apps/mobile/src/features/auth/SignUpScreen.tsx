import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";
import { isValidEmail, passwordProblem } from "../../lib/validation";

export function SignUpScreen({ navigation }: AuthScreenProps<"SignUp">) {
  const { signUp } = useAuth();
  const { spacing } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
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
    setError(null);
    setLoading(true);
    try {
      await signUp(email, password);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg, maxWidth: 520, width: "100%", alignSelf: "center" }}>
        <View style={{ gap: spacing.xs }}>
          <Text serif variant="title">
            Créer votre compte
          </Text>
          <Text tone="muted">Votre email reste privé : il n’est jamais montré aux autres membres.</Text>
        </View>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          error={emailError}
          inputMode="email"
          keyboardType="email-address"
          label="Email"
          onChangeText={setEmail}
          testID="signup-email"
          textContentType="emailAddress"
          value={email}
        />
        <TextField
          autoComplete="new-password"
          error={passwordError}
          hint="8 caractères minimum, avec au moins une lettre et un chiffre."
          label="Mot de passe"
          onChangeText={setPassword}
          onSubmitEditing={submit}
          secureTextEntry
          testID="signup-password"
          textContentType="newPassword"
          value={password}
        />
        {error ? (
          <Text accessibilityLiveRegion="polite" tone="danger">
            {error}
          </Text>
        ) : null}
        <Button label="Continuer" loading={loading} onPress={submit} testID="signup-submit" />
        <Text align="center" tone="subtle" variant="caption">
          En continuant, vous confirmez avoir 18 ans ou plus et vous engagez à respecter les autres membres.
        </Text>
      </View>
    </Screen>
  );
}
