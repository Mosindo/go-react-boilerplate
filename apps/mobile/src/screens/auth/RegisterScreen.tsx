import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { normalizeEmail, validateEmail, validatePassword } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { Button, Screen, Text, TextField, ToggleRow } from "../../ui";

export default function RegisterScreen(_: AuthScreenProps<"Register">) {
  const { signIn } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [errors, setErrors] = useState<{ email?: string | null; password?: string | null; form?: string | null }>({});
  const [loading, setLoading] = useState(false);

  async function submit() {
    const next = { email: validateEmail(email), password: validatePassword(password), form: null as string | null };
    if (!adult) {
      next.form = "Vous devez confirmer avoir 18 ans ou plus.";
    }
    setErrors(next);
    if (next.email || next.password || next.form) {
      return;
    }
    setLoading(true);
    try {
      await signIn(await authApi.register(normalizeEmail(email), password));
    } catch (e) {
      setErrors({ form: errorMessage(e) });
      setLoading(false);
    }
  }

  return (
    <Screen footer={<Button label="Créer mon compte" loading={loading} onPress={submit} testID="register-submit" />} scroll>
      <Text variant="title">Bienvenue sur Lueur</Text>
      <Text tone="muted">Quelques secondes pour créer votre compte, puis on prépare votre profil ensemble.</Text>
      <TextField
        autoCapitalize="none"
        autoComplete="email"
        error={errors.email}
        inputMode="email"
        keyboardType="email-address"
        label="Email"
        onChangeText={setEmail}
        testID="register-email"
        value={email}
      />
      <TextField
        autoComplete="new-password"
        error={errors.password}
        hint="8 caractères minimum, dont une lettre et un chiffre."
        label="Mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="register-password"
        textContentType="newPassword"
        value={password}
      />
      <ToggleRow
        description="Lueur est réservée aux adultes."
        label="Jâai 18 ans ou plus"
        onChange={setAdult}
        testID="register-adult"
        value={adult}
      />
      {errors.form ? <Text tone="danger">{errors.form}</Text> : null}
      <Text tone="subtle" variant="caption">
        Lueur est gratuit et le restera : aucune fonctionnalité payante, aucune publicité. Vous pouvez supprimer votre compte et
        vos données à tout moment.
      </Text>
    </Screen>
  );
}
