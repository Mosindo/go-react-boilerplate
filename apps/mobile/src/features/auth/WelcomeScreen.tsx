import React from "react";
import { View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

const promises = [
  { icon: "heart-outline" as const, text: "Likes illimités, matchs illimités. Tout est gratuit, pour toujours." },
  { icon: "shield-checkmark-outline" as const, text: "Position approximative uniquement, blocage et signalement en un geste." },
  { icon: "chatbubbles-outline" as const, text: "Messagerie en temps réel, uniquement entre personnes qui se plaisent." }
];

export function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors, spacing, dark } = useTheme();
  return (
    <Screen edges={["top", "bottom", "left", "right"]}>
      <LinearGradient
        colors={dark ? ["#2A1A1A", colors.background] : ["#F6DCCF", colors.background]}
        style={{ position: "absolute", top: 0, left: 0, right: 0, height: 380 }}
      />
      <View style={{ flex: 1, justifyContent: "center", gap: spacing.xl, maxWidth: 520, width: "100%", alignSelf: "center" }}>
        <View style={{ gap: spacing.xs }}>
          <Text serif tone="primary" variant="display" style={{ fontSize: 52, lineHeight: 58 }}>
            meetsme
          </Text>
          <Text serif variant="title">
            Des rencontres sincères, sans rien à payer.
          </Text>
        </View>
        <View style={{ gap: spacing.md }}>
          {promises.map((p) => (
            <View key={p.text} style={{ flexDirection: "row", gap: spacing.sm, alignItems: "flex-start" }}>
              <Ionicons color={colors.primary} name={p.icon} size={22} />
              <Text style={{ flex: 1 }} tone="muted">
                {p.text}
              </Text>
            </View>
          ))}
        </View>
      </View>
      <View style={{ gap: spacing.xs, paddingBottom: spacing.md, maxWidth: 520, width: "100%", alignSelf: "center" }}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("SignUp")} testID="welcome-signup" />
        <Button label="J'ai déjà un compte" onPress={() => navigation.navigate("SignIn")} variant="ghost" testID="welcome-signin" />
        <Text align="center" tone="subtle" variant="caption">
          Réservé aux personnes de 18 ans et plus.
        </Text>
      </View>
    </Screen>
  );
}
