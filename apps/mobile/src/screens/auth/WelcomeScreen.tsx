import React from "react";
import { StyleSheet, View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import type { AuthScreenProps } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors } = useTheme();
  return (
    <Screen
      edges={["top", "bottom", "left", "right"]}
      footer={
        <>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
          <Button
            label="Jâai déjà un compte"
            onPress={() => navigation.navigate("Login")}
            testID="welcome-login"
            variant="secondary"
          />
        </>
      }
    >
      <View style={styles.hero}>
        <LinearGradient colors={[colors.accent, colors.primary]} end={{ x: 1, y: 1 }} start={{ x: 0, y: 0 }} style={styles.logo}>
          <Ionicons color="#FFFFFF" name="sparkles" size={40} />
        </LinearGradient>
        <Text center variant="display">
          Lueur
        </Text>
        <Text center style={styles.tagline} tone="muted">
          Des rencontres sincères, près de chez vous.{"\n"}Entièrement gratuit, sans abonnement ni publicité.
        </Text>
        <View style={styles.points}>
          {[
            ["heart-outline", "Likes illimités pour tout le monde"],
            ["chatbubbles-outline", "Discussion en temps réel après un match"],
            ["shield-checkmark-outline", "Position jamais révélée, blocage et signalement en un geste"]
          ].map(([icon, label]) => (
            <View key={label} style={styles.point}>
              <Ionicons color={colors.primary} name={icon as keyof typeof Ionicons.glyphMap} size={20} />
              <Text style={styles.pointText}>{label}</Text>
            </View>
          ))}
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, justifyContent: "center", alignItems: "center", gap: spacing.md },
  logo: { width: 88, height: 88, borderRadius: 28, alignItems: "center", justifyContent: "center", marginBottom: spacing.xs },
  tagline: { maxWidth: 340 },
  points: { gap: spacing.sm, marginTop: spacing.lg, alignSelf: "stretch" },
  point: { flexDirection: "row", gap: spacing.sm, alignItems: "center" },
  pointText: { flex: 1 }
});
