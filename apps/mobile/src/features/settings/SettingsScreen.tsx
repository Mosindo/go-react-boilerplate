import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { keys, useMyProfile } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { spacing } from "../../theme";
import { confirm, Header, ListRow, Screen, Section, Text, showToast } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "Settings">;

export function SettingsScreen({ navigation }: Props) {
  const client = useQueryClient();
  const { user, signOut } = useAuth();
  const profile = useMyProfile().data?.profile;
  const [visible, setVisible] = useState(profile?.isVisible ?? true);

  const toggleVisibility = async (next: boolean) => {
    setVisible(next);
    try {
      await profileApi.setVisibility(next);
      void client.invalidateQueries({ queryKey: keys.myProfile });
      showToast(
        next ? "Votre profil est de nouveau visible." : "Profil en pause : vous n'apparaissez plus dans la découverte.",
        "success"
      );
    } catch (e) {
      setVisible(!next);
      showToast(errorMessage(e), "error");
    }
  };

  const logout = async () => {
    const ok = await confirm({
      title: "Se déconnecter ?",
      message: "Vous pourrez vous reconnecter à tout moment.",
      confirmLabel: "Se déconnecter"
    });
    if (ok) {
      await signOut();
    }
  };

  return (
    <Screen scroll contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Confidentialité et compte" back />
      </View>
      <Section
        title="Confidentialité"
        footer="En pause, vous gardez vos matchs et conversations mais n'apparaissez plus aux nouvelles personnes."
      >
        <ListRow
          icon="eye-outline"
          label="Profil visible dans la découverte"
          toggle={{ value: visible, onChange: (v) => void toggleVisibility(v) }}
        />
        <ListRow icon="location-outline" label="Position et distance" onPress={() => navigation.navigate("Preferences")} />
        <ListRow
          testID="settings-blocked"
          icon="ban-outline"
          label="Personnes bloquées"
          onPress={() => navigation.navigate("Blocked")}
          last
        />
      </Section>
      <Section title="Compte" footer={user ? `Connecté avec ${user.email}` : undefined}>
        <ListRow icon="key-outline" label="Changer de mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
        <ListRow testID="settings-logout" icon="log-out-outline" label="Se déconnecter" onPress={() => void logout()} />
        <ListRow
          testID="settings-delete"
          icon="trash-outline"
          label="Supprimer mon compte"
          danger
          onPress={() => navigation.navigate("DeleteAccount")}
          last
        />
      </Section>
      <Section title="À propos">
        <View style={styles.about}>
          <Text weight="700">Lueur — 100 % gratuit</Text>
          <Text tone="muted" variant="label" weight="400">
            Aucun abonnement, aucun paywall, aucun like limité, aucune publicité. Vos photos sont protégées, votre position n’est
            jamais exacte, et vous pouvez supprimer toutes vos données à tout moment.
          </Text>
        </View>
      </Section>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 640, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg },
  about: { padding: spacing.md, gap: spacing.xs }
});
