import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import type { RootScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, confirmAction, showToast } from "../../ui";

export default function DeleteAccountScreen({ navigation }: RootScreenProps<"DeleteAccount">) {
  const { forgetSession } = useAuth();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!password) {
      setError("Confirmez avec votre mot de passe.");
      return;
    }
    const ok = await confirmAction({
      title: "Supprimer définitivement ?",
      message: "Cette action est irréversible.",
      confirmLabel: "Supprimer mon compte",
      destructive: true
    });
    if (!ok) {
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      await forgetSession();
      showToast("Votre compte et vos données ont été supprimés.");
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen title="Supprimer mon compte" onBack={() => navigation.goBack()} scroll testID="delete-account-screen">
      <Text>La suppression efface immédiatement et définitivement :</Text>
      <Text tone="muted">
        • votre profil, vos photos et votre position{"\n"}• vos likes, matchs, conversations et messages{"\n"}• vos
        notifications et vos sessions sur tous vos appareils
      </Text>
      <Text variant="caption" tone="subtle">
        Les signalements que vous avez faits sont conservés de façon anonyme pour la modération.
      </Text>
      <TextField
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="password"
        testID="delete-password"
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button label="Supprimer mon compte" variant="danger" onPress={submit} loading={loading} testID="delete-submit" />
    </Screen>
  );
}
