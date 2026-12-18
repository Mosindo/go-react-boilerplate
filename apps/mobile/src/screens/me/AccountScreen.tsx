import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { changePassword, deleteAccount } from "../../api/auth";
import { useAuth } from "../../hooks/useAuth";
import { confirmAction } from "../../hooks/useSafetyActions";
import { showToast } from "../../shared/feedback";
import { Button, Card, Input, Notice, Screen, Text } from "../../shared/ui";
import { validatePassword } from "../../utils/validation";
import { resetDeck } from "../discover/deckStore";

export default function AccountScreen() {
  const { user, signOut, endSession } = useAuth();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [deletePassword, setDeletePassword] = useState("");
  const [error, setError] = useState<string | null>(null);

  const change = useMutation({
    mutationFn: () => changePassword(current, next),
    onSuccess: () => {
      setCurrent("");
      setNext("");
      setError(null);
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
    },
    onError: (err: Error) => setError(err.message)
  });

  const remove = useMutation({
    mutationFn: () => deleteAccount(deletePassword),
    onSuccess: async () => {
      resetDeck();
      await endSession();
      showToast("Votre compte et vos données ont été supprimés.", "success");
    },
    onError: (err: Error) => showToast(err.message, "danger")
  });

  return (
    <Screen edges={["left", "right"]} scroll testID="account-screen">
      <Text tone="muted">Connecté·e avec {user?.email}</Text>
      <Card>
        <Text variant="heading">Changer de mot de passe</Text>
        {error ? <Notice message={error} tone="danger" /> : null}
        <Input
          autoComplete="current-password"
          label="Mot de passe actuel"
          onChangeText={setCurrent}
          secureTextEntry
          value={current}
        />
        <Input
          autoComplete="new-password"
          hint="8 caractères minimum, une lettre et un chiffre."
          label="Nouveau mot de passe"
          onChangeText={setNext}
          secureTextEntry
          value={next}
        />
        <Button
          compact
          label="Mettre à jour"
          loading={change.isPending}
          onPress={() => {
            const err = validatePassword(next);
            if (err || !current) {
              setError(err ?? "Saisissez votre mot de passe actuel.");
              return;
            }
            change.mutate();
          }}
          variant="secondary"
        />
      </Card>
      <Button
        icon="log-out-outline"
        label="Se déconnecter"
        onPress={() => {
          resetDeck();
          void signOut();
        }}
        testID="account-logout"
        variant="secondary"
      />
      <Card>
        <Text tone="danger" variant="heading">
          Supprimer mon compte
        </Text>
        <Text tone="muted" variant="caption">
          Suppression définitive et immédiate : profil, photos, likes, matchs, conversations et notifications. Les signalements de
          modération sont conservés de façon anonyme.
        </Text>
        <Input
          autoComplete="current-password"
          label="Confirmez avec votre mot de passe"
          onChangeText={setDeletePassword}
          secureTextEntry
          testID="delete-password"
          value={deletePassword}
        />
        <Button
          disabled={!deletePassword}
          label="Supprimer définitivement"
          loading={remove.isPending}
          onPress={() =>
            confirmAction("Supprimer votre compte ?", "Cette action est irréversible.", "Supprimer", () => remove.mutate())
          }
          testID="delete-account"
          variant="danger"
        />
      </Card>
    </Screen>
  );
}
