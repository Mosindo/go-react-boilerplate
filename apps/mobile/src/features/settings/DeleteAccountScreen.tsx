import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { Button, Card, Header, Screen, Text, TextField, useFeedback } from "../../ui";

export function DeleteAccountScreen() {
  const { forgetSession } = useAuth();
  const { toast, confirm } = useFeedback();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const remove = useMutation({
    mutationFn: () => authApi.deleteAccount(password),
    onSuccess: async () => {
      toast("Votre compte et vos données ont été supprimés.", "success");
      await forgetSession();
    },
    onError: (err) => setError(errorMessage(err))
  });

  return (
    <Screen keyboard scroll testID="delete-account-screen">
      <Header back title="Supprimer mon compte" />
      <View style={styles.body}>
        <Card>
          <Text variant="heading">Cette action est définitive</Text>
          <Text tone="muted">
            Votre profil, vos photos, vos likes, vos matchs, vos messages et vos notifications seront supprimés immédiatement. Les
            signalements que vous avez effectués sont conservés de façon anonyme pour la modération.
          </Text>
          <Text tone="muted">Vous voulez juste faire une pause ? Désactivez plutôt « Profil visible » dans les réglages.</Text>
        </Card>
        <TextField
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
          loading={remove.isPending}
          onPress={async () => {
            if (
              await confirm({
                title: "Supprimer votre compte ?",
                message: "Toutes vos données seront effacées.",
                confirmLabel: "Supprimer",
                destructive: true
              })
            ) {
              setError(null);
              remove.mutate();
            }
          }}
          testID="delete-submit"
          variant="danger"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: {
    gap: 20,
    paddingTop: 8
  }
});
