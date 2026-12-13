import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { setSession } from "../../api/session";
import { Button, Card, Screen, Text, TextField, TopBar, confirm, showToast } from "../../ui";

export default function DeleteAccountScreen() {
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const remove = async () => {
    if (!password) return setError("Entrez votre mot de passe pour confirmer.");
    if (!(await confirm("Supprimer définitivement ?", "Cette action est irréversible.", "Supprimer mon compte", true))) return;
    setLoading(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      showToast("Votre compte et vos données ont été supprimés.", "success");
      await setSession(null);
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard>
      <TopBar back title="Supprimer mon compte" />
      <View style={styles.body}>
        <Card>
          <Text weight="semibold">Ce qui sera supprimé immédiatement</Text>
          <Text variant="label" tone="muted">
            Votre profil, vos photos, vos préférences, vos likes, vos matchs, vos conversations et vos notifications. Vos matchs ne pourront
            plus vous écrire.
          </Text>
        </Card>
        <TextField label="Mot de passe" value={password} onChangeText={setPassword} secureToggle error={error} testID="delete-password" />
        <Button
          label="Supprimer définitivement"
          variant="danger"
          icon="trash-outline"
          onPress={remove}
          loading={loading}
          testID="delete-confirm"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16 } });
