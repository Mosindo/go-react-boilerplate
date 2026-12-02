import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import { passwordProblem } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";

export function ChangePasswordScreen({ navigation }: AppScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const mutation = useMutation({
    mutationFn: () => authApi.changePassword(current, next),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    }
  });
  const problem = passwordProblem(next);

  return (
    <Screen scroll>
      <Header title="Mot de passe" onBack={navigation.goBack} />
      <View style={styles.form}>
        <TextField label="Mot de passe actuel" value={current} onChangeText={setCurrent} secureTextEntry secureToggle autoComplete="current-password" />
        <TextField
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureTextEntry
          secureToggle
          autoComplete="new-password"
          error={submitted ? problem : null}
          helper="8 caractères minimum, une lettre et un chiffre."
        />
        {mutation.isError ? <Text tone="danger">{errorMessage(mutation.error)}</Text> : null}
        <Button
          label="Modifier"
          loading={mutation.isPending}
          onPress={() => {
            setSubmitted(true);
            if (!problem && current) mutation.mutate();
          }}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.md, marginTop: spacing.md } });
