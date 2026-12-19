import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/errors";
import { passwordProblem } from "../../lib/validation";
import type { MainScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Input, Screen, Text, showToast } from "../../ui";

export default function ChangePasswordScreen({ navigation }: MainScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (problem) return setError(problem);
    setBusy(true);
    setError(null);
    try {
      await authApi.changePassword(current, next);
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll header={<Header title="Mot de passe" onBack={navigation.goBack} />}>
      <View style={styles.body}>
        <Input
          label="Mot de passe actuel"
          value={current}
          onChangeText={setCurrent}
          secureTextEntry
          autoComplete="current-password"
        />
        <Input
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureTextEntry
          autoComplete="new-password"
          helper="8 caractères minimum, avec une lettre et un chiffre."
          error={error}
        />
        <Button label="Modifier" loading={busy} onPress={submit} />
        <Text variant="caption" tone="subtle">
          Les autres sessions seront fermées.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.md }
});
