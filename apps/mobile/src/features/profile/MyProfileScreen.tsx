import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useNavigation } from "@react-navigation/native";
import { useAuth, useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Avatar, Button, Header, LoadingState, Screen, Section } from "../../ui";

type Link = { label: string; icon: keyof typeof Ionicons.glyphMap; route: keyof MainStackParamList; testID: string };

const LINKS: Link[] = [
  { label: "Modifier mon profil", icon: "create-outline", route: "EditProfile", testID: "link-edit-profile" },
  { label: "Mes photos", icon: "images-outline", route: "Photos", testID: "link-photos" },
  { label: "Critères de recherche", icon: "options-outline", route: "Preferences", testID: "link-preferences" },
  {
    label: "Confidentialité et localisation",
    icon: "shield-checkmark-outline",
    route: "Privacy",
    testID: "link-privacy"
  },
  { label: "Notifications", icon: "notifications-outline", route: "Notifications", testID: "link-notifications" },
  { label: "Personnes bloquées", icon: "ban-outline", route: "Blocked", testID: "link-blocked" }
];

export default function MyProfileScreen() {
  const t = useTheme();
  const navigation = useNavigation();
  const { signOut } = useAuth();
  const me = useMe().data;
  if (!me?.profile) {
    return <LoadingState />;
  }
  return (
    <Screen padded={false} scroll testID="me-screen">
      <Header title="Mon profil" />
      <View style={styles.content}>
        <View style={styles.identity}>
          <View style={[styles.ring, { borderColor: t.colors.primary }]}>
            <Avatar name={me.profile.firstName} size={104} url={me.photos[0]?.url} />
          </View>
          <AppText variant="title">
            {me.profile.firstName}, {me.profile.age}
          </AppText>
          <AppText tone="muted" variant="label">
            {me.user.email}
          </AppText>
          {!me.profile.isDiscoverable ? (
            <AppText tone="primary" variant="label">
              Profil en pause : vous n’apparaissez pas dans la découverte.
            </AppText>
          ) : null}
        </View>

        <Section>
          {LINKS.map((link) => (
            <Pressable
              accessibilityRole="button"
              key={link.route}
              onPress={() => navigation.navigate(link.route as never)}
              style={({ pressed }) => [
                styles.link,
                { borderBottomColor: t.colors.border, backgroundColor: pressed ? t.colors.surfaceAlt : "transparent" }
              ]}
              testID={link.testID}
            >
              <Ionicons color={t.colors.primary} name={link.icon} size={20} />
              <AppText style={styles.linkLabel}>{link.label}</AppText>
              <Ionicons color={t.colors.textSubtle} name="chevron-forward" size={18} />
            </Pressable>
          ))}
        </Section>

        <View style={[styles.free, { backgroundColor: t.colors.primarySoft }]}>
          <Ionicons color={t.colors.primary} name="gift-outline" size={20} />
          <AppText style={styles.linkLabel} variant="label">
            Lueur est 100 % gratuit : likes illimités, pas d’abonnement, pas de publicité.
          </AppText>
        </View>

        <Button
          icon="log-out-outline"
          label="Se déconnecter"
          onPress={() => void signOut()}
          testID="sign-out"
          variant="secondary"
        />
        <Button
          icon="trash-outline"
          label="Supprimer mon compte"
          onPress={() => navigation.navigate("DeleteAccount")}
          testID="link-delete-account"
          variant="danger"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { padding: 20, gap: 18, width: "100%", maxWidth: 560, alignSelf: "center" },
  identity: { alignItems: "center", gap: 6 },
  ring: { borderWidth: 3, borderRadius: 60, padding: 3, marginBottom: 6 },
  link: {
    flexDirection: "row",
    alignItems: "center",
    gap: 14,
    paddingHorizontal: 16,
    paddingVertical: 15,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  linkLabel: { flex: 1 },
  free: { flexDirection: "row", alignItems: "center", gap: 12, padding: 14, borderRadius: 16 }
});
