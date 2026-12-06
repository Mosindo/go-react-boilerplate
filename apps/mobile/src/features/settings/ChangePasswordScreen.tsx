import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { AppStackParamList } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";
import { passwordError } from "../../utils/validation";

type Props = NativeStackScreenProps<AppStackParamList, "ChangePassword">;

export function ChangePasswordScreen({ navigation }: Props) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const problem = !current ? "Saisissez votre mot de passe actuel." : passwordError(next);
    setError(problem);
    if (problem) {
      return;
    }
    setLoading(true);
    try {
      await authApi.changePassword(current, next);
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Mot de passe" back />
      </View>
      <TextField
        label="Mot de passe actuel"
        value={current}
        onChangeText={setCurrent}
        secureTextEntry
        autoComplete="current-password"
      />
      <TextField
        label="Nouveau mot de passe"
        value={next}
        onChangeText={setNext}
        secureTextEntry
        autoComplete="new-password"
        hint="8 caractères minimum, dont une lettre et un chiffre."
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button label="Changer le mot de passe" onPress={submit} loading={loading} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg }
});
