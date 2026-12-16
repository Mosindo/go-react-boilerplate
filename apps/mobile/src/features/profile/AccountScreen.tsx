import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { authApi } from "../../api/endpoints";
import type { RootScreenProps } from "../../navigation/types";
import { passwordProblem } from "../../lib/validation";
import { useAuth } from "../../state/AuthProvider";
import { useTheme } from "../../theme";
import { Button, Card, Dialog, Header, ListRow, Screen, Text, TextField, showToast } from "../../ui";

export function AccountScreen({ navigation }: RootScreenProps<"Account">) {
  const { me, signOut, forgetSession } = useAuth();
  const { spacing } = useTheme();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [pwError, setPwError] = useState<string | null>(null);
  const [changing, setChanging] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deletePassword, setDeletePassword] = useState("");
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  const changePassword = async () => {
    const problem = passwordProblem(next);
    if (!current || problem) {
      setPwError(problem ?? "Saisissez votre mot de passe actuel.");
      return;
    }
    setPwError(null);
    setChanging(true);
    try {
      await authApi.changePassword(current, next);
      setCurrent("");
      setNext("");
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
    } catch (e) {
      setPwError(errorMessage(e));
    } finally {
      setChanging(false);
    }
  };

  const deleteAccount = async () => {
    if (!deletePassword) {
      setDeleteError("Confirmez avec votre mot de passe.");
      return;
    }
    setDeleting(true);
    setDeleteError(null);
    try {
      await authApi.deleteAccount(deletePassword);
      setDeleteOpen(false);
      await forgetSession();
      showToast("Votre compte et vos données ont été supprimés.", "info");
    } catch (e) {
      setDeleteError(errorMessage(e));
      setDeleting(false);
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} subtitle={me?.email} title="Compte" />
      <View style={{ gap: spacing.lg, maxWidth: 640, width: "100%", alignSelf: "center" }}>
        <View style={{ gap: spacing.sm }}>
          <Text tone="muted" variant="overline">
            Changer de mot de passe
          </Text>
          <TextField autoComplete="current-password" label="Mot de passe actuel" onChangeText={setCurrent} secureTextEntry value={current} />
          <TextField autoComplete="new-password" error={pwError} hint="8 caractères minimum, avec une lettre et un chiffre." label="Nouveau mot de passe" onChangeText={setNext} secureTextEntry value={next} />
          <Button label="Mettre à jour" loading={changing} onPress={changePassword} variant="secondary" />
        </View>
        <Card>
          <ListRow icon="log-out-outline" onPress={() => void signOut()} title="Se déconnecter" />
          <ListRow danger icon="trash-outline" onPress={() => setDeleteOpen(true)} subtitle="Profil, photos, matchs et messages seront effacés définitivement." title="Supprimer mon compte" />
        </Card>
      </View>
      <Dialog
        confirmLabel="Supprimer définitivement"
        destructive
        loading={deleting}
        message="Cette action est irréversible. Vos photos, votre profil, vos matchs et vos conversations seront supprimés."
        onCancel={() => {
          setDeleteOpen(false);
          setDeletePassword("");
          setDeleteError(null);
        }}
        onConfirm={deleteAccount}
        title="Supprimer votre compte ?"
        visible={deleteOpen}
      >
        <TextField autoComplete="current-password" error={deleteError} label="Mot de passe" onChangeText={setDeletePassword} secureTextEntry testID="delete-password" value={deletePassword} />
      </Dialog>
    </Screen>
  );
}
