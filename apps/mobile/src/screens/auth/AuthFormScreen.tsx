import React, { useState } from "react";
import { Pressable, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import { login, register } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Button, InlineError, Input, Screen, Text } from "../../shared/ui";
import { normalizeEmail, validateEmail, validatePassword } from "../../utils/validation";

type AuthFormProps = {
  mode: "login" | "register";
  onForgotPassword?: (email: string) => void;
  onSwitchMode: () => void;
};

export function AuthForm({ mode, onForgotPassword, onSwitchMode }: AuthFormProps) {
  const { spacing } = useTheme();
  const { signIn } = useSession();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErrors, setFieldErrors] = useState<{ email?: string | null; password?: string | null }>({});

  const mutation = useMutation({
    mutationFn: () => (mode === "login" ? login(normalizeEmail(email), password) : register(normalizeEmail(email), password)),
    onSuccess: signIn
  });

  function submit() {
    const errors = {
      email: validateEmail(email),
      password: mode === "register" ? validatePassword(password) : password ? null : "Enter your password."
    };
    setFieldErrors(errors);
    if (errors.email || errors.password) {
      return;
    }
    mutation.mutate();
  }

  const isLogin = mode === "login";

  return (
    <Screen scroll edges={["bottom"]} contentStyle={{ paddingTop: spacing.xl }}>
      <Text variant="title">{isLogin ? "Welcome back" : "Let's get you started"}</Text>
      <Text tone="muted" style={{ marginTop: spacing.xs, marginBottom: spacing.xl }}>
        {isLogin ? "Sign in to pick up where you left off." : "Create your account. Your profile comes next."}
      </Text>
      <View style={{ gap: spacing.md }}>
        <Input
          label="Email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          placeholder="you@example.com"
          error={fieldErrors.email}
          testID="auth-email-input"
        />
        <Input
          label="Password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoCapitalize="none"
          autoComplete={isLogin ? "current-password" : "new-password"}
          textContentType={isLogin ? "password" : "newPassword"}
          hint={isLogin ? undefined : "At least 8 characters."}
          placeholder="••••••••"
          error={fieldErrors.password}
          onSubmitEditing={submit}
          testID="auth-password-input"
        />
        <InlineError message={mutation.isError ? errorMessage(mutation.error) : null} />
        <Button
          label={isLogin ? "Sign in" : "Create account"}
          fullWidth
          loading={mutation.isPending}
          onPress={submit}
          testID="auth-submit-button"
        />
        {isLogin && onForgotPassword ? (
          <Pressable accessibilityRole="link" onPress={() => onForgotPassword(email)} testID="forgot-password-link">
            <Text variant="label" tone="accent" align="center">
              Forgot your password?
            </Text>
          </Pressable>
        ) : null}
        <Pressable accessibilityRole="link" onPress={onSwitchMode} style={{ marginTop: spacing.sm }}>
          <Text variant="label" tone="muted" align="center">
            {isLogin ? "New here? Create an account" : "Already have an account? Sign in"}
          </Text>
        </Pressable>
      </View>
    </Screen>
  );
}
