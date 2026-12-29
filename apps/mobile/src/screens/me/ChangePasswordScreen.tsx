import { useNavigation } from "@react-navigation/native";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { Button, Screen, Text, TextField, TopBar, showToast } from "../../ui";
import { passwordProblem } from "../../utils/validation";

export default function ChangePasswordScreen() {
  const navigation = useNavigation();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    const problem = passwordProblem(next);
    if (problem) {
      setError(problem);
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.changePassword(current, next);
      showToast("Mot de passe modifié. Vos autres appareils sont déconnectés.", "success");
      navigation.goBack();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard testID="change-password-screen">
      <TopBar back title="Mot de passe" />
      <View style={styles.body}>
        <Text tone="muted">Vous resterez connecté sur cet appareil. Tous les autres seront déconnectés.</Text>
        <TextField
          label="Mot de passe actuel"
          value={current}
          onChangeText={setCurrent}
          secureToggle
          autoComplete="current-password"
          testID="password-current"
        />
        <TextField
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureToggle
          autoComplete="new-password"
          testID="password-new"
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button
          label="Changer le mot de passe"
          onPress={submit}
          loading={loading}
          disabled={!current || !next}
          size="lg"
          testID="password-submit"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16, paddingTop: 8 } });
