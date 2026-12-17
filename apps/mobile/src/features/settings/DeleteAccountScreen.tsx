import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Card, Header, Screen, Text, TextField, toast } from "../../ui";

export function DeleteAccountScreen({ navigation }: AppScreenProps<"DeleteAccount">) {
  const { spacing } = useTheme();
  const { forget } = useAuth();
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    if (!password) {
      setError("Confirme avec ton mot de passe.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      await forget();
      toast("Ton compte et toutes tes données ont été supprimés.", "success");
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll>
      <Header title="Supprimer mon compte" onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.lg, paddingTop: spacing.sm }}>
        <Card>
          <Text variant="bodyStrong">Cette action est définitive.</Text>
          <Text tone="muted">
            Ton profil, tes photos, tes matchs, tes conversations et tes notifications seront supprimés immédiatement. Les personnes avec qui tu as matché ne
            verront plus ta conversation.
          </Text>
        </Card>
        <Text tone="muted">Envie d&apos;une pause ? Tu peux aussi masquer ton profil depuis les paramètres de confidentialité.</Text>
        <TextField label="Mot de passe" value={password} onChangeText={setPassword} secureTextEntry autoComplete="password" />
        {error ? <Text tone="danger">{error}</Text> : null}
        <Button label="Supprimer définitivement" variant="danger" loading={busy} onPress={submit} />
      </View>
    </Screen>
  );
}
