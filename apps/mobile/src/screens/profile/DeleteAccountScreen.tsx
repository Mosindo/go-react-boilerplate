import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/errors";
import type { MainScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { spacing } from "../../theme";
import { Button, Header, Input, Screen, Text, confirm, showToast } from "../../ui";

export default function DeleteAccountScreen({ navigation }: MainScreenProps<"DeleteAccount">) {
  const { forgetSession } = useSession();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!password) return setError("Saisissez votre mot de passe pour confirmer.");
    const ok = await confirm({
      title: "Supprimer définitivement ?",
      message: "Cette action est irréversible.",
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (!ok) return;
    setBusy(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      showToast("Votre compte a été supprimé.");
      await forgetSession();
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll header={<Header title="Supprimer mon compte" onBack={navigation.goBack} />}>
      <View style={styles.body}>
        <Text variant="title">Nous sommes tristes de vous voir partir</Text>
        <Text tone="muted">
          Votre compte, votre profil, vos photos, vos matchs, vos messages et vos notifications seront supprimés
          immédiatement et définitivement.
        </Text>
        <Text tone="muted">Besoin d&apos;une pause ? Vous pouvez plutôt masquer votre profil dans les réglages.</Text>
        <Input
          label="Mot de passe"
          testID="delete-password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="current-password"
          error={error}
        />
        <Button label="Supprimer mon compte" testID="delete-submit" variant="danger" loading={busy} onPress={submit} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.md }
});
