import React from "react";
import { StyleSheet, View } from "react-native";
import { useAuth } from "../hooks/useAuth";
import type { AppScreenProps } from "../navigation/types";
import { FormScreen } from "../shared/layout";
import { MenuRow, Text, spacing } from "../shared/ui";

export default function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const { signOut, user } = useAuth();
  return (
    <FormScreen testID="settings-screen">
      <Text tone="muted">Connecté avec {user?.email}</Text>
      <View style={styles.menu}>
        <MenuRow icon="shield-checkmark-outline" label="Confidentialité" description="Visibilité, distance, confirmations de lecture" onPress={() => navigation.navigate("Preferences")} />
        <MenuRow icon="ban-outline" label="Membres bloqués" onPress={() => navigation.navigate("BlockedUsers")} testID="settings-blocked" />
        <MenuRow icon="key-outline" label="Changer de mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
        <MenuRow icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} testID="settings-logout" />
        <MenuRow destructive icon="trash-outline" label="Supprimer mon compte" description="Efface définitivement vos données" onPress={() => navigation.navigate("DeleteAccount")} testID="settings-delete" />
      </View>
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  menu: {
    gap: spacing.sm
  }
});
