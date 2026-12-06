import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { radii, spacing, useTheme } from "../../theme";
import { Button, confirm, Header, Screen, Text, TextField } from "../../ui";

export function DeleteAccountScreen() {
  const { colors } = useTheme();
  const { endSession } = useAuth();
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!password) {
      setError("Saisissez votre mot de passe pour confirmer.");
      return;
    }
    const ok = await confirm({
      title: "Supprimer définitivement ?",
      message: "Votre profil, vos photos, vos matchs et vos messages seront effacés. Cette action est irréversible.",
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
      await endSession("Votre compte et toutes vos données ont été supprimés.");
    } catch (e) {
      setError(errorMessage(e));
      setLoading(false);
    }
  };

  return (
    <Screen scroll keyboard contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Supprimer mon compte" back />
      </View>
      <View style={[styles.warning, { backgroundColor: colors.dangerSoft, borderColor: colors.danger }]}>
        <Text weight="700" tone="danger">
          Ce qui sera supprimé
        </Text>
        <Text>• Votre compte et votre profil</Text>
        <Text>• Toutes vos photos (fichiers compris)</Text>
        <Text>• Vos likes, matchs, conversations et messages</Text>
        <Text>• Vos notifications et préférences</Text>
      </View>
      <Text tone="muted">Envie d’une pause plutôt ? Vous pouvez masquer votre profil depuis « Confidentialité et compte ».</Text>
      <TextField
        testID="delete-password"
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
        autoComplete="current-password"
      />
      {error ? <Text tone="danger">{error}</Text> : null}
      <Button testID="delete-submit" label="Supprimer définitivement" variant="danger" onPress={submit} loading={loading} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg },
  warning: { borderWidth: 1, borderRadius: radii.lg, padding: spacing.md, gap: spacing.xxs }
});
