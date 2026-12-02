import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/lueur";
import type { AppScreenProps } from "../../navigation/types";
import { clearTokens } from "../../store/tokenStore";
import { spacing } from "../../theme";
import { Button, Card, Header, Screen, Text, TextField, showToast } from "../../ui";

export function DeleteAccountScreen({ navigation }: AppScreenProps<"DeleteAccount">) {
  const [password, setPassword] = useState("");
  const mutation = useMutation({
    mutationFn: () => authApi.deleteAccount(password),
    onSuccess: async () => {
      showToast("Votre compte et vos données ont été supprimés.", "success");
      await clearTokens();
    }
  });

  return (
    <Screen scroll testID="delete-account-screen">
      <Header title="Supprimer mon compte" onBack={navigation.goBack} />
      <Card>
        <Text weight="600">Cette action est définitive.</Text>
        <Text tone="muted">
          Votre profil, vos photos, vos likes, vos matchs, vos conversations et vos notifications seront effacés immédiatement. Les signalements que vous avez
          faits sont conservés de façon anonyme pour la sécurité de la communauté.
        </Text>
      </Card>
      <View style={styles.form}>
        <TextField
          label="Confirmez avec votre mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          secureToggle
          testID="delete-password"
        />
        {mutation.isError ? <Text tone="danger">{errorMessage(mutation.error)}</Text> : null}
        <Button
          label="Supprimer définitivement"
          variant="danger"
          disabled={!password}
          loading={mutation.isPending}
          onPress={() => mutation.mutate()}
          testID="delete-confirm"
        />
        <Button label="Annuler" variant="ghost" onPress={navigation.goBack} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({ form: { gap: spacing.md, marginTop: spacing.lg } });
