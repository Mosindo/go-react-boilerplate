import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import type { AppStackParamList } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast, spacing } from "../../ui";
import { passwordProblem } from "../../utils/validation";

type Props = NativeStackScreenProps<AppStackParamList, "ChangePassword">;

export default function ChangePasswordScreen({ navigation }: Props) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (problem) {
      setError(problem);
      return;
    }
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
    <Screen scroll edges={["bottom"]}>
      <View style={styles.body}>
        <TextField label="Mot de passe actuel" value={current} onChangeText={setCurrent} secureTextEntry autoComplete="current-password" />
        <TextField
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureTextEntry
          autoComplete="new-password"
          hint="8 caractères minimum, une lettre et un chiffre."
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Modifier" onPress={submit} loading={busy} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: spacing.md, paddingVertical: spacing.md } });
