import React from "react";
import { StyleSheet, View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { AuthStackParamList } from "../../navigation/types";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";
import { useAuth } from "../../auth/AuthProvider";

type Props = NativeStackScreenProps<AuthStackParamList, "Welcome">;

export function WelcomeScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const { notice } = useAuth();
  return (
    <Screen edges={["top", "bottom", "left", "right"]}>
      <LinearGradient
        colors={[colors.primarySoft, "transparent"]}
        style={StyleSheet.absoluteFill}
        start={{ x: 0.5, y: 0 }}
        end={{ x: 0.5, y: 0.7 }}
      />
      <View style={styles.container}>
        <View style={styles.hero}>
          <View style={[styles.glow, { backgroundColor: colors.primary, shadowColor: colors.primary }]} />
          <Text variant="display" accessibilityRole="header">
            Lueur
          </Text>
          <Text variant="heading" tone="muted" weight="500">
            {"Des rencontres sincères, 100\u00a0% gratuites."}
          </Text>
          <Text tone="subtle">Pas d’abonnement, pas de likes limités, pas de publicité. Juste des gens.</Text>
        </View>
        {notice ? (
          <Text tone="danger" center>
            {notice}
          </Text>
        ) : null}
        <View style={styles.actions}>
          <Button testID="welcome-signup" label="Créer un compte" onPress={() => navigation.navigate("SignUp")} />
          <Button
            testID="welcome-signin"
            label="J'ai déjà un compte"
            variant="secondary"
            onPress={() => navigation.navigate("SignIn")}
          />
          <Text variant="caption" tone="subtle" center>
            Réservé aux personnes majeures. En continuant, vous vous engagez à respecter les autres membres.
          </Text>
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, padding: spacing.xl, justifyContent: "space-between", maxWidth: 560, width: "100%", alignSelf: "center" },
  hero: { marginTop: spacing.xxl * 2, gap: spacing.sm },
  glow: {
    width: 56,
    height: 56,
    borderRadius: radii.pill,
    marginBottom: spacing.md,
    shadowOpacity: 0.8,
    shadowRadius: 30,
    shadowOffset: { width: 0, height: 0 },
    elevation: 12
  },
  actions: { gap: spacing.sm }
});
