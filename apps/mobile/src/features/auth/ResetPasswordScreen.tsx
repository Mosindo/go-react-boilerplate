import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import { passwordProblem } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";

export function ResetPasswordScreen({ navigation, route }: AuthScreenProps<"ResetPassword">) {
  const { email } = route.params;
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const mutation = useMutation({
    mutationFn: () => authApi.resetPassword(email, code, password),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vous pouvez vous connecter.", "success");
      navigation.popToTop();
      navigation.navigate("SignIn");
    }
  });
  const pwProblem = passwordProblem(password);
  const codeProblem = code.replace(/[^A-Za-z0-9]/g, "").length !== 8 ? "Le code contient 8 caractères." : null;

  const submit = () => {
    setSubmitted(true);
    if (!pwProblem && !codeProblem) mutation.mutate();
  };

  return (
    <Screen scroll>
      <Header
        title="Nouveau mot de passe"
        subtitle={`Si un compte existe pour ${email}, un code vient d'être envoyé. Il expire dans 30 minutes.`}
        onBack={navigation.goBack}
      />
      <View style={styles.form}>
        <TextField
          label="Code reçu"
          value={code}
          onChangeText={setCode}
          autoCapitalize="characters"
          autoCorrect={false}
          placeholder="ABCD2345"
          error={submitted ? codeProblem : null}
        />
        <TextField
          label="Nouveau mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          secureToggle
          autoComplete="new-password"
          error={submitted ? pwProblem : null}
        />
        {mutation.isError ? <Text tone="danger">{errorMessage(mutation.error)}</Text> : null}
        <Button label="Valider" onPress={submit} loading={mutation.isPending} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.md, marginTop: spacing.lg } });
