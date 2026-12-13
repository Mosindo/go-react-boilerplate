import { Ionicons } from "@expo/vector-icons";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import React from "react";
import { StyleSheet, View } from "react-native";
import type { AuthStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Welcome">;

const promises: { icon: keyof typeof Ionicons.glyphMap; text: string }[] = [
  { icon: "gift-outline", text: "100 % gratuit : pas d'abonnement, pas de boost, likes illimités." },
  { icon: "eye-outline", text: "Voyez qui vous a liké, sans rien payer." },
  { icon: "shield-checkmark-outline", text: "Position approximative, blocage et signalement en un geste." }
];

export default function WelcomeScreen({ navigation }: Props) {
  const { colors, spacing } = useTheme();
  return (
    <Screen
      testID="welcome-screen"
      footer={
        <View style={{ gap: spacing.sm }}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} size="lg" testID="welcome-register" />
          <Button label="J'ai déjà un compte" variant="ghost" onPress={() => navigation.navigate("Login")} testID="welcome-login" />
        </View>
      }
    >
      <View style={styles.hero}>
        <View style={[styles.logo, { backgroundColor: colors.primary }]}>
          <Ionicons name="heart" size={34} color={colors.onPrimary} />
        </View>
        <Text variant="display" align="center">
          Meetsme
        </Text>
        <Text tone="muted" align="center" style={styles.tagline}>
          Des rencontres sincères, près de chez vous. Gratuitement, pour de vrai.
        </Text>
      </View>
      <View style={{ gap: spacing.md }}>
        {promises.map((p) => (
          <View key={p.icon} style={styles.promise}>
            <View style={[styles.promiseIcon, { backgroundColor: colors.accentSoft }]}>
              <Ionicons name={p.icon} size={20} color={colors.accent} />
            </View>
            <Text style={styles.promiseText}>{p.text}</Text>
          </View>
        ))}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, alignItems: "center", justifyContent: "center", gap: 14, minHeight: 260 },
  logo: { width: 76, height: 76, borderRadius: 26, alignItems: "center", justifyContent: "center", transform: [{ rotate: "-8deg" }] },
  tagline: { maxWidth: 300 },
  promise: { flexDirection: "row", alignItems: "center", gap: 14 },
  promiseIcon: { width: 40, height: 40, borderRadius: 14, alignItems: "center", justifyContent: "center" },
  promiseText: { flex: 1 }
});
