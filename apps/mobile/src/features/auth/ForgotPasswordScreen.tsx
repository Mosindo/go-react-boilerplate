import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import { isValidEmail, normalizeEmail } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function ForgotPasswordScreen({ navigation }: AuthScreenProps<"ForgotPassword">) {
  const [email, setEmail] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const mutation = useMutation({
    mutationFn: () => authApi.forgotPassword(normalizeEmail(email)),
    onSuccess: () => navigation.navigate("ResetPassword", { email: normalizeEmail(email) })
  });

  const submit = () => {
    setSubmitted(true);
    if (isValidEmail(email)) mutation.mutate();
  };

  return (
    <Screen scroll>
      <Header title="Mot de passe oublié" subtitle="Nous vous envoyons un code à usage unique par e-mail." onBack={navigation.goBack} />
      <View style={styles.form}>
        <TextField
          label="E-mail du compte"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          keyboardType="email-address"
          autoComplete="email"
          error={submitted && !isValidEmail(email) ? "Adresse e-mail invalide." : null}
        />
        {mutation.isError ? <Text tone="danger">{errorMessage(mutation.error)}</Text> : null}
        <Button label="Recevoir un code" onPress={submit} loading={mutation.isPending} />
        <Button
          label="J'ai déjà un code"
          variant="ghost"
          onPress={() => isValidEmail(email) && navigation.navigate("ResetPassword", { email: normalizeEmail(email) })}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.md, marginTop: spacing.lg } });
