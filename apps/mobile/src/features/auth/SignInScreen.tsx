import React, { useRef, useState } from "react";
import { Pressable, type TextInput } from "react-native";
import { errorMessage } from "../../api/client";
import { validateEmail } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { signIn } from "../../state/session";
import { Button, Text, TextField } from "../../ui";
import { AuthLayout } from "./AuthLayout";

export default function SignInScreen({ navigation, route }: AuthScreenProps<"SignIn">) {
  const [email, setEmail] = useState(route.params?.email ?? "");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [emailError, setEmailError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const passwordRef = useRef<TextInput>(null);

  async function submit() {
    const invalid = validateEmail(email);
    setEmailError(invalid);
    if (invalid || !password) {
      if (!password) setError("Saisissez votre mot de passe.");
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
  }

  return (
    <AuthLayout
      title="Bon retour"
      subtitle="Connectez-vous pour retrouver vos matchs."
      testID="signin-screen"
      footer={<Button label="Se connecter" onPress={submit} loading={loading} testID="signin-submit" />}
    >
      <TextField
        label="Email"
        value={email}
        onChangeText={setEmail}
        error={emailError}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        returnKeyType="next"
        onSubmitEditing={() => passwordRef.current?.focus()}
        testID="signin-email"
      />
      <TextField
        ref={passwordRef}
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        error={error}
        secureToggle
        autoComplete="current-password"
        textContentType="password"
        returnKeyType="go"
        onSubmitEditing={submit}
        testID="signin-password"
      />
      <Pressable
        accessibilityRole="link"
        onPress={() => navigation.navigate("ForgotPassword", { email })}
        style={{ alignSelf: "flex-start" }}
        testID="signin-forgot"
      >
        <Text variant="label" tone="accent">
          Mot de passe oublié ?
        </Text>
      </Pressable>
    </AuthLayout>
  );
}
