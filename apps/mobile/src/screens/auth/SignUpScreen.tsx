import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Screen, Text, TextField } from "../../ui";

export function SignUpScreen() {
  const t = useTheme();
  const { signUp } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const emailError = touched && !isValidEmail(email) ? "Enter a valid e-mail address." : null;
  const passwordError = touched ? passwordProblem(password) : null;

  const submit = async () => {
    setTouched(true);
    if (!isValidEmail(email) || passwordProblem(password)) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await signUp(email.trim(), password);
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={{ gap: t.spacing.md, paddingTop: t.spacing.lg }}>
        <Text variant="title">Create your account</Text>
        <Text tone="muted">It takes a minute. Everything in Lueur is free.</Text>
        <TextField
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          error={emailError}
          testID="signup-email"
        />
        <TextField
          label="Password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="new-password"
          textContentType="newPassword"
          hint="At least 8 characters, with letters and a digit."
          error={passwordError}
          onSubmitEditing={submit}
          testID="signup-password"
        />
        {error ? (
          <Text tone="danger" accessibilityLiveRegion="polite">
            {error}
          </Text>
        ) : null}
        <Button label="Continue" onPress={submit} loading={busy} testID="signup-submit" />
        <Text variant="caption" tone="subtle">
          By continuing you confirm you are at least 18 years old and agree to treat others with respect.
        </Text>
      </View>
    </Screen>
  );
}
