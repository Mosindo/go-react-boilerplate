import React from "react";
import { StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import type { RootScreenProps } from "../../navigation/types";
import { colors, spacing } from "../../theme/tokens";
import { Button, Text } from "../../ui";

export default function WelcomeScreen({ navigation }: RootScreenProps<"Welcome">) {
  return (
    <SafeAreaView style={styles.root} testID="welcome-screen">
      <View style={styles.hero}>
        <View style={styles.logo}>
          <Ionicons name="flame" size={42} color={colors.accent} />
        </View>
        <Text variant="display" center>
          Braise
        </Text>
        <Text tone="muted" center style={styles.tagline}>
          Des rencontres sincères, près de chez vous.{"\n"}Gratuit. Vraiment. Pour tout le monde.
        </Text>
      </View>
      <View style={styles.points}>
        {[
          { icon: "heart-outline" as const, text: "Likes illimités, aucun abonnement" },
          { icon: "chatbubbles-outline" as const, text: "Discussion en temps réel après un match" },
          { icon: "shield-checkmark-outline" as const, text: "Position approximative, blocage et signalement" }
        ].map((p) => (
          <View key={p.text} style={styles.point}>
            <Ionicons name={p.icon} size={20} color={colors.gold} />
            <Text tone="muted">{p.text}</Text>
          </View>
        ))}
      </View>
      <View style={styles.actions}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
        <Button
          label="J'ai déjà un compte"
          variant="secondary"
          onPress={() => navigation.navigate("Login")}
          testID="welcome-login"
        />
        <Text variant="caption" tone="subtle" center>
          Réservé aux personnes majeures (18 ans et plus).
        </Text>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background, padding: spacing.xl, justifyContent: "space-between" },
  hero: { alignItems: "center", gap: spacing.md, marginTop: spacing.xxxl },
  logo: {
    width: 84,
    height: 84,
    borderRadius: 42,
    backgroundColor: colors.accentSoft,
    alignItems: "center",
    justifyContent: "center"
  },
  tagline: { maxWidth: 320 },
  points: { gap: spacing.md, alignSelf: "center", maxWidth: 380, width: "100%" },
  point: { flexDirection: "row", gap: spacing.sm, alignItems: "center" },
  actions: { gap: spacing.sm, width: "100%", maxWidth: 420, alignSelf: "center" }
});
