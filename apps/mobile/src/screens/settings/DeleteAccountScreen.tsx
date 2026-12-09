import React, { useState } from "react";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../state/AuthProvider";
import { Button, ConfirmDialog, Screen, Text, TextField, showToast } from "../../ui";

export default function DeleteAccountScreen() {
  const { forget } = useAuth();
  const [password, setPassword] = useState("");
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  async function remove() {
    setDeleting(true);
    try {
      await authApi.deleteAccount(password);
      setConfirming(false);
      showToast("Votre compte et vos données ont été supprimés.", "success");
      await forget();
    } catch (e) {
      setConfirming(false);
      setError(errorMessage(e));
      setDeleting(false);
    }
  }

  return (
    <Screen
      footer={
        <Button
          disabled={!password}
          label="Supprimer définitivement"
          onPress={() => setConfirming(true)}
          testID="delete-account-submit"
          variant="danger"
        />
      }
      scroll
    >
      <Text variant="title">Supprimer mon compte</Text>
      <Text tone="muted">
        Cette action est définitive. Votre profil, vos photos, vos likes, vos matchs, vos messages et vos notifications seront
        effacés immédiatement. Les signalements que vous avez faits sont conservés de façon anonyme pour la modération.
      </Text>
      <TextField
        error={error}
        label="Confirmez avec votre mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="delete-account-password"
        value={password}
      />
      <ConfirmDialog
        confirmLabel="Supprimer"
        destructive
        loading={deleting}
        message="Il ne sera pas possible de récupérer votre compte."
        onCancel={() => setConfirming(false)}
        onConfirm={remove}
        title="Êtes-vous sûr·e ?"
        visible={confirming}
      />
    </Screen>
  );
}
