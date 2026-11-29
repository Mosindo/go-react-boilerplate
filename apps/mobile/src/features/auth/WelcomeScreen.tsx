import React from "react";
import { StyleSheet, View } from "react-native";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Icon, LogoMark, Screen, Text } from "../../ui";

const promises = [
  { icon: "gift-outline" as const, text: "100 % gratuit : pas d'abonnement, pas de boost payant" },
  { icon: "heart-outline" as const, text: "Likes illimités, et vous voyez qui vous a aimé" },
  { icon: "shield-checkmark-outline" as const, text: "Position jamais partagée : seulement une distance approximative" }
];

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors, spacing } = useTheme();
  return (
    <Screen
      testID="welcome-screen"
      footer={
        <View style={{ gap: spacing.sm }}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("SignUp")} testID="welcome-signup" />
          <Button
            label="J'ai déjà un compte"
            variant="secondary"
            onPress={() => navigation.navigate("SignIn")}
            testID="welcome-signin"
          />
        </View>
      }
    >
      <View style={styles.hero}>
        <LogoMark size={96} />
        <Text variant="display" align="center" style={{ marginTop: spacing.xl }}>
          hearth
        </Text>
        <Text variant="subheading" tone="muted" align="center" style={styles.tagline}>
          Des rencontres sincères, près de chez vous. Gratuites, pour de vrai.
        </Text>
      </View>
      <View style={[styles.promises, { gap: spacing.sm }]}>
        {promises.map((p) => (
          <View key={p.text} style={styles.promise}>
            <View style={[styles.promiseIcon, { backgroundColor: colors.accentSoft }]}>
              <Icon name={p.icon} size={18} color={colors.accent} />
            </View>
            <Text variant="body" tone="muted" style={styles.flex}>
              {p.text}
            </Text>
          </View>
        ))}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, alignItems: "center", justifyContent: "center", paddingTop: 24 },
  tagline: { marginTop: 10, maxWidth: 320 },
  promises: { paddingBottom: 16, maxWidth: 480, width: "100%", alignSelf: "center" },
  promise: { flexDirection: "row", alignItems: "center", gap: 12 },
  promiseIcon: { width: 34, height: 34, borderRadius: 17, alignItems: "center", justifyContent: "center" },
  flex: { flex: 1 }
});
