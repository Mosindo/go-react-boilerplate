import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { AuthScreenProps } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors } = useTheme();
  return (
    <Screen edges={["top", "bottom", "left", "right"]} testID="welcome-screen">
      <View style={styles.hero}>
        <View style={[styles.logo, { backgroundColor: colors.primarySoft }]}>
          <Ionicons name="sparkles" size={40} color={colors.primary} />
        </View>
        <Text variant="display" center>
          Lueur
        </Text>
        <Text variant="heading" tone="muted" center style={styles.tagline}>
          Des rencontres sincères, près de chez vous.
        </Text>
        <View style={styles.points}>
          {[
            ["heart-outline", "100 % gratuit, sans abonnement ni pub"],
            ["shield-checkmark-outline", "Blocage et signalement en un geste"],
            ["navigate-outline", "Distance approximative, jamais votre position"]
          ].map(([icon, label]) => (
            <View key={label} style={styles.point}>
              <Ionicons name={icon as keyof typeof Ionicons.glyphMap} size={20} color={colors.primary} />
              <Text tone="muted">{label}</Text>
            </View>
          ))}
        </View>
      </View>
      <View style={styles.actions}>
        <Button label="Créer un compte" testID="welcome-signup" onPress={() => navigation.navigate("SignUp")} />
        <Button
          label="J'ai déjà un compte"
          variant="ghost"
          testID="welcome-signin"
          onPress={() => navigation.navigate("SignIn")}
        />
        <Text variant="caption" tone="subtle" center>
          Réservé aux personnes majeures.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, justifyContent: "center", alignItems: "center", gap: spacing.md },
  logo: { width: 88, height: 88, borderRadius: 44, alignItems: "center", justifyContent: "center" },
  tagline: { maxWidth: 300 },
  points: { gap: spacing.sm, marginTop: spacing.lg },
  point: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  actions: { gap: spacing.sm, paddingBottom: spacing.md }
});
