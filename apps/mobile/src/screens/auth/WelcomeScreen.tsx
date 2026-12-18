import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Screen, Text, colors, spacing } from "../../shared/ui";

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  return (
    <Screen
      footer={
        <View style={styles.actions}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
          <Button
            label="J'ai déjà un compte"
            onPress={() => navigation.navigate("Login")}
            testID="welcome-login"
            variant="secondary"
          />
        </View>
      }
      testID="welcome-screen"
    >
      <View style={styles.hero}>
        <View style={styles.logo}>
          <Ionicons color={colors.onPrimary} name="flame" size={44} />
        </View>
        <Text center variant="display">
          Lueur
        </Text>
        <Text center style={styles.tagline} tone="muted">
          Des rencontres sincères, près de chez vous. Entièrement gratuit, sans abonnement ni publicité.
        </Text>
        <View style={styles.points}>
          {[
            ["heart-outline", "Likes illimités, pour tout le monde"],
            ["chatbubbles-outline", "Discussion uniquement après un match"],
            ["shield-checkmark-outline", "Position approximative, jamais exacte"]
          ].map(([icon, label]) => (
            <View key={label} style={styles.point}>
              <Ionicons color={colors.primary} name={icon as React.ComponentProps<typeof Ionicons>["name"]} size={20} />
              <Text tone="muted" variant="caption">
                {label}
              </Text>
            </View>
          ))}
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: spacing.xl,
    gap: spacing.lg
  },
  logo: {
    width: 96,
    height: 96,
    borderRadius: 32,
    backgroundColor: colors.primary,
    alignItems: "center",
    justifyContent: "center",
    transform: [{ rotate: "-6deg" }]
  },
  tagline: {
    maxWidth: 340
  },
  points: {
    marginTop: spacing.lg,
    gap: spacing.md
  },
  point: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm
  },
  actions: {
    width: "100%",
    maxWidth: 560,
    gap: spacing.sm
  }
});
