import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { deleteAccount } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { ScreenHeader } from "../../components/ScreenHeader";
import { useAuth } from "../../hooks/useAuth";
import { useTheme } from "../../theme";
import { Button, Card, Dialog, Screen, Text, TextField, showToast } from "../../ui";

export default function DeleteAccountScreen() {
  const theme = useTheme();
  const { forgetSession } = useAuth();
  const [password, setPassword] = useState("");
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: () => deleteAccount(password),
    onSuccess: async () => {
      setConfirming(false);
      showToast("Votre compte a été supprimé. Prenez soin de vous.", "success");
      await forgetSession();
    },
    onError: (err) => {
      setConfirming(false);
      setError(errorMessage(err));
    }
  });

  return (
    <Screen scroll>
      <ScreenHeader title="Supprimer mon compte" />
      <Card style={{ borderColor: theme.colors.danger, backgroundColor: theme.colors.dangerSoft }}>
        <Text color="danger" variant="bodyStrong">
          Cette action est définitive
        </Text>
        <Text>
          Votre profil, vos photos, vos likes, vos matchs, vos conversations et vos notifications seront supprimés
          immédiatement et ne pourront pas être récupérés.
        </Text>
      </Card>
      <Text color="textMuted">Vous préférez faire une pause ? Vous pouvez masquer votre profil dans Confidentialité.</Text>
      <TextField
        autoComplete="password"
        error={error}
        label="Confirmez avec votre mot de passe"
        onChangeText={setPassword}
        secureTextEntry
        testID="delete-password"
        value={password}
      />
      <Button
        disabled={!password}
        label="Supprimer définitivement"
        onPress={() => {
          setError(null);
          setConfirming(true);
        }}
        testID="delete-submit"
        variant="danger"
      />
      <Dialog
        confirmLabel="Oui, tout supprimer"
        confirmLoading={mutation.isPending}
        confirmVariant="danger"
        message="Dernière vérification : votre compte et toutes vos données vont être effacés."
        onClose={() => setConfirming(false)}
        onConfirm={() => mutation.mutate()}
        testID="delete-dialog"
        title="Supprimer votre compte ?"
        visible={confirming}
      />
    </Screen>
  );
}
