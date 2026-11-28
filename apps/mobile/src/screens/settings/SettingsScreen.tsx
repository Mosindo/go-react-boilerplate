import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { ActionSheet } from "../../components/ActionSheet";
import type { AppStackParamList } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { Screen, Text, colors, radii, spacing } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "Settings">;
type IconName = React.ComponentProps<typeof Ionicons>["name"];

export default function SettingsScreen({ navigation }: Props) {
  const { user, signOut } = useAuth();
  const [confirmLogout, setConfirmLogout] = useState(false);

  const rows: { icon: IconName; label: string; onPress: () => void; danger?: boolean; testID?: string }[] = [
    { icon: "key-outline", label: "Changer de mot de passe", onPress: () => navigation.navigate("ChangePassword") },
    { icon: "ban-outline", label: "Personnes bloquées", onPress: () => navigation.navigate("BlockedUsers"), testID: "settings-blocked" },
    { icon: "log-out-outline", label: "Se déconnecter", onPress: () => setConfirmLogout(true), testID: "settings-logout" },
    {
      icon: "trash-outline",
      label: "Supprimer mon compte",
      onPress: () => navigation.navigate("DeleteAccount"),
      danger: true,
      testID: "settings-delete"
    }
  ];

  return (
    <Screen scroll edges={["bottom"]}>
      <View style={styles.body}>
        <View style={styles.card}>
          <Text variant="overline" tone="subtle">
            Compte
          </Text>
          <Text>{user?.email}</Text>
          <Text variant="caption" tone="muted">
            Votre e-mail n’est jamais montré aux autres membres.
          </Text>
        </View>
        <View style={styles.menu}>
          {rows.map((row) => (
            <Pressable
              key={row.label}
              onPress={row.onPress}
              accessibilityRole="button"
              style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
              testID={row.testID}
            >
              <Ionicons name={row.icon} size={22} color={row.danger ? colors.danger : colors.textMuted} />
              <Text variant="bodyStrong" tone={row.danger ? "danger" : "default"} style={styles.rowLabel}>
                {row.label}
              </Text>
              <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
            </Pressable>
          ))}
        </View>
        <View style={styles.card}>
          <Text variant="overline" tone="subtle">
            À propos de Braise
          </Text>
          <Text tone="muted">
            Braise est entièrement gratuit : pas d’abonnement, pas d’option payante, pas de publicité, likes illimités. Vos données servent uniquement
            à faire fonctionner le service et sont supprimées avec votre compte.
          </Text>
        </View>
      </View>
      <ActionSheet
        visible={confirmLogout}
        title="Se déconnecter ?"
        onClose={() => setConfirmLogout(false)}
        actions={[{ label: "Se déconnecter", destructive: true, onPress: () => void signOut(), testID: "confirm-action" }]}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.lg, paddingVertical: spacing.md },
  card: { backgroundColor: colors.surface, borderRadius: radii.lg, padding: spacing.md, gap: spacing.xs },
  menu: { borderRadius: radii.lg, backgroundColor: colors.surface, overflow: "hidden" },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    padding: spacing.md,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border
  },
  rowLabel: { flex: 1 },
  pressed: { backgroundColor: colors.surfaceMuted }
});
