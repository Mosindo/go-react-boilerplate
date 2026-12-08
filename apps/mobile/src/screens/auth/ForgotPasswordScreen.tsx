import React, { useState } from "react";
import { View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { isValidEmail, passwordProblem } from "../../lib/validation";
import type { AuthStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Screen, Text, TextField, toast } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "ForgotPassword">;

export function ForgotPasswordScreen({ navigation, route }: Props) {
  const t = useTheme();
  const [step, setStep] = useState<"request" | "reset">("request");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const requestCode = async () => {
    if (!isValidEmail(email)) {
      setError("Enter a valid e-mail address.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.forgotPassword(email.trim());
      setStep("reset");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    const problem = passwordProblem(password);
    if (!/^\d{6}$/.test(code)) {
      setError("The code has 6 digits.");
      return;
    }
    if (problem) {
      setError(problem);
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.resetPassword(email.trim(), code, password);
      toast("Password updated. You can sign in now.", "success");
      navigation.replace("SignIn");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={{ gap: t.spacing.md, paddingTop: t.spacing.lg }}>
        <Text variant="title">Reset your password</Text>
        {step === "request" ? (
          <>
            <Text tone="muted">We’ll e-mail you a 6-digit code.</Text>
            <TextField
              label="E-mail"
              value={email}
              onChangeText={setEmail}
              autoCapitalize="none"
              keyboardType="email-address"
              autoComplete="email"
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Send me a code" onPress={requestCode} loading={busy} />
          </>
        ) : (
          <>
            <Text tone="muted">
              If an account exists for {email.trim()}, a code is on its way. It expires in 15 minutes; you can ask for a new one after a
              minute.
            </Text>
            <TextField
              label="6-digit code"
              value={code}
              onChangeText={(v) => setCode(v.replace(/\D/g, "").slice(0, 6))}
              keyboardType="number-pad"
              autoComplete="one-time-code"
              textContentType="oneTimeCode"
            />
            <TextField
              label="New password"
              value={password}
              onChangeText={setPassword}
              secureTextEntry
              autoComplete="new-password"
              hint="At least 8 characters, with letters and a digit."
            />
            {error ? <Text tone="danger">{error}</Text> : null}
            <Button label="Update password" onPress={reset} loading={busy} />
            <Button label="Send a new code" variant="ghost" onPress={requestCode} disabled={busy} />
          </>
        )}
      </View>
    </Screen>
  );
}
