import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { passwordProblem } from "../../lib/validation";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Header, Screen, Text, TextField, toast } from "../../ui";

export function ChangePasswordScreen({ navigation }: AppScreenProps<"ChangePassword">) {
  const { spacing } = useTheme();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (!current || problem) {
      setError(problem ?? "Renseigne ton mot de passe actuel.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.changePassword(current, next);
      toast("Mot de passe modifié. Tes autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll>
      <Header title="Mot de passe" onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg, paddingTop: spacing.sm }}>
        <TextField label="Mot de passe actuel" value={current} onChangeText={setCurrent} secureTextEntry autoComplete="password" />
        <TextField
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureTextEntry
          autoComplete="new-password"
          hint="8 caractères minimum, avec une lettre et un chiffre."
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Modifier" loading={busy} onPress={submit} />
      </View>
    </Screen>
  );
}
