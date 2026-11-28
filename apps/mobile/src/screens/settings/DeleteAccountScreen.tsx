import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../state/auth";
import { Button, Screen, Text, TextField, showToast, spacing } from "../../ui";

export default function DeleteAccountScreen() {
  const { forgetSession } = useAuth();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!password) {
      setError("Saisissez votre mot de passe pour confirmer.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      await forgetSession();
      showToast("Votre compte et vos données ont été supprimés.", "success");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={styles.body}>
        <Text variant="title">Supprimer mon compte</Text>
        <Text tone="muted">
          Cette action est définitive. Votre profil, vos photos, vos matchs, vos conversations et vos notifications seront supprimés immédiatement.
          Les signalements que vous avez envoyés sont conservés de façon anonyme pour la modération.
        </Text>
        <TextField
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="current-password"
          testID="delete-password"
        />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Supprimer définitivement" variant="danger" onPress={submit} loading={busy} testID="delete-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: spacing.md, paddingVertical: spacing.md } });
