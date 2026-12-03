import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { AppText, Button, Header, Screen, TextField, confirmAction, showToast } from "../../ui";

type Props = NativeStackScreenProps<MainStackParamList, "DeleteAccount">;

export default function DeleteAccountScreen({ navigation }: Props) {
  const { forgetSession } = useAuth();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const remove = useMutation({
    mutationFn: () => authApi.deleteAccount(password),
    onSuccess: async () => {
      showToast("Votre compte et vos données ont été supprimés.", "success");
      await forgetSession();
    },
    onError: (e) => setError(errorMessage(e))
  });

  const submit = async () => {
    setError(null);
    if (await confirmAction("Supprimer définitivement ?", "Cette action est irréversible.", "Supprimer")) {
      remove.mutate();
    }
  };

  return (
    <Screen edges={["top", "bottom"]} keyboard scroll>
      <Header onBack={navigation.goBack} title="Supprimer mon compte" />
      <AppText>La suppression est immédiate et définitive :</AppText>
      <AppText tone="muted">
        • votre profil, vos photos et vos préférences{"\n"}• vos likes, matchs et conversations{"\n"}• vos notifications
        et sessions
      </AppText>
      <AppText tone="muted">
        Les signalements éventuels sont conservés de manière anonymisée pour la sécurité des autres membres.
      </AppText>
      <TextField
        error={error}
        label="Confirmez avec votre mot de passe"
        onChangeText={setPassword}
        secure
        testID="delete-password"
        value={password}
      />
      <Button
        disabled={!password}
        label="Supprimer définitivement mon compte"
        loading={remove.isPending}
        onPress={submit}
        testID="delete-confirm"
        variant="danger"
      />
    </Screen>
  );
}
