import React, { useState } from "react";
import { authApi } from "../api/auth";
import { errorMessage } from "../api/client";
import { useAuth } from "../hooks/useAuth";
import { FormScreen } from "../shared/layout";
import { Button, Input, Notice, Text } from "../shared/ui";

export default function DeleteAccountScreen() {
  const { forgetSession } = useAuth();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  const submit = async () => {
    if (!password) {
      setError("Saisissez votre mot de passe pour confirmer.");
      return;
    }
    setDeleting(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      await forgetSession();
    } catch (err) {
      setError(errorMessage(err));
      setDeleting(false);
    }
  };

  return (
    <FormScreen testID="delete-account-screen">
      <Notice
        description="Votre profil, vos photos, vos matchs, vos conversations et vos préférences seront effacés immédiatement et définitivement. Cette action est irréversible."
        title="Supprimer définitivement votre compte"
        tone="danger"
      />
      <Text tone="muted">Vous préférez faire une pause ? Désactivez plutôt « Apparaître dans la découverte » dans vos préférences.</Text>
      <Input autoComplete="current-password" label="Mot de passe" onChangeText={setPassword} secureTextEntry testID="delete-password" value={password} />
      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label="Supprimer mon compte" loading={deleting} onPress={submit} size="lg" testID="delete-submit" variant="destructive" />
    </FormScreen>
  );
}
