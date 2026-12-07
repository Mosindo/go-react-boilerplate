import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { validatePassword } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { showToast } from "../../state/toast";
import { Banner, Button, ConfirmDialog, Header, Screen, Text, TextField } from "../../ui";

export function ChangePasswordScreen({ navigation }: RootScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [touched, setTouched] = useState(false);
  const change = useMutation({
    mutationFn: () => authApi.changePassword(current, next),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", { tone: "success" });
      navigation.goBack();
    }
  });
  return (
    <Screen scroll keyboard>
      <Header onBack={navigation.goBack} title="Changer de mot de passe" />
      <View style={styles.form}>
        {change.error ? <Banner message={errorMessage(change.error)} /> : null}
        <TextField label="Mot de passe actuel" value={current} onChangeText={setCurrent} secureToggle autoComplete="current-password" />
        <TextField
          label="Nouveau mot de passe"
          value={next}
          onChangeText={setNext}
          secureToggle
          autoComplete="new-password"
          error={touched ? validatePassword(next) : null}
        />
        <Button
          label="Enregistrer"
          loading={change.isPending}
          onPress={() => {
            setTouched(true);
            if (current && !validatePassword(next)) change.mutate();
          }}
        />
      </View>
    </Screen>
  );
}

export function DeleteAccountScreen({ navigation }: RootScreenProps<"DeleteAccount">) {
  const { forget } = useAuth();
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState(false);
  const remove = useMutation({
    mutationFn: () => authApi.deleteAccount(password),
    onSuccess: () => {
      setConfirm(false);
      showToast("Votre compte et vos données ont été supprimés.", { tone: "success" });
      void forget();
    },
    onError: () => setConfirm(false)
  });
  return (
    <Screen scroll keyboard testID="delete-account-screen">
      <Header onBack={navigation.goBack} title="Supprimer mon compte" />
      <View style={styles.form}>
        <Text>
          Cette action est définitive. Votre profil, vos photos, vos matchs, vos conversations et vos notifications seront supprimés
          immédiatement.
        </Text>
        {remove.error ? <Banner message={errorMessage(remove.error)} /> : null}
        <TextField
          label="Confirmez avec votre mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
          autoComplete="current-password"
          testID="delete-password"
        />
        <Button
          label="Supprimer définitivement"
          variant="danger"
          disabled={!password}
          onPress={() => setConfirm(true)}
          testID="delete-submit"
        />
      </View>
      <ConfirmDialog
        visible={confirm}
        title="Supprimer votre compte ?"
        body="Il n'y a pas de retour en arrière possible."
        confirmLabel="Supprimer"
        danger
        loading={remove.isPending}
        onCancel={() => setConfirm(false)}
        onConfirm={() => remove.mutate()}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" }
});
