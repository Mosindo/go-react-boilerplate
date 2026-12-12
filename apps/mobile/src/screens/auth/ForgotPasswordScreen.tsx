import React, { useState } from "react";
import { View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import { requestPasswordReset, resetPassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Card, InlineError, Input, Screen, Text, showToast } from "../../shared/ui";
import { normalizeEmail, validateEmail, validatePassword } from "../../utils/validation";

export default function ForgotPasswordScreen({ navigation, route }: AuthScreenProps<"ForgotPassword">) {
  const { spacing } = useTheme();
  const [step, setStep] = useState<"request" | "reset">("request");
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [devCode, setDevCode] = useState<string | null>(null);
  const [fieldError, setFieldError] = useState<string | null>(null);

  const requestMutation = useMutation({
    mutationFn: () => requestPasswordReset(normalizeEmail(email)),
    onSuccess: (response) => {
      setDevCode(response.devResetCode ?? null);
      setStep("reset");
    }
  });

  const resetMutation = useMutation({
    mutationFn: () => resetPassword(normalizeEmail(email), code.trim(), password),
    onSuccess: () => {
      showToast({ title: "Password updated", body: "Sign in with your new password.", tone: "success" });
      navigation.navigate("Login");
    }
  });

  function submitRequest() {
    const error = validateEmail(email);
    setFieldError(error);
    if (!error) {
      requestMutation.mutate();
    }
  }

  function submitReset() {
    const error = code.trim() ? validatePassword(password) : "Enter the code from your email.";
    setFieldError(error);
    if (!error) {
      resetMutation.mutate();
    }
  }

  return (
    <Screen scroll edges={["bottom"]} contentStyle={{ paddingTop: spacing.xl }}>
      <Text variant="title">{step === "request" ? "Reset your password" : "Check your inbox"}</Text>
      <Text tone="muted" style={{ marginTop: spacing.xs, marginBottom: spacing.xl }}>
        {step === "request"
          ? "Enter your email and we'll send you a reset code if an account exists."
          : `If an account exists for ${normalizeEmail(email)}, a code is on its way. It expires soon.`}
      </Text>
      {step === "request" ? (
        <View style={{ gap: spacing.md }}>
          <Input
            label="Email"
            value={email}
            onChangeText={setEmail}
            autoCapitalize="none"
            keyboardType="email-address"
            autoComplete="email"
            error={fieldError}
            testID="forgot-email-input"
          />
          <InlineError message={requestMutation.isError ? errorMessage(requestMutation.error) : null} />
          <Button label="Send reset code" fullWidth loading={requestMutation.isPending} onPress={submitRequest} testID="forgot-submit-button" />
        </View>
      ) : (
        <View style={{ gap: spacing.md }}>
          {devCode ? (
            <Card>
              <Text variant="caption" tone="muted">
                Development mode — email delivery is not configured. Your code:
              </Text>
              <Text variant="heading" selectable testID="forgot-dev-code">
                {devCode}
              </Text>
            </Card>
          ) : null}
          <Input label="Reset code" value={code} onChangeText={setCode} autoCapitalize="characters" testID="forgot-code-input" />
          <Input
            label="New password"
            value={password}
            onChangeText={setPassword}
            secureTextEntry
            autoComplete="new-password"
            hint="At least 8 characters."
            testID="forgot-password-input"
          />
          <InlineError message={fieldError ?? (resetMutation.isError ? errorMessage(resetMutation.error) : null)} />
          <Button label="Update password" fullWidth loading={resetMutation.isPending} onPress={submitReset} testID="forgot-reset-button" />
          <Button label="Send a new code" variant="ghost" onPress={() => setStep("request")} />
        </View>
      )}
    </Screen>
  );
}
