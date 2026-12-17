import { LinearGradient } from "expo-linear-gradient";
import React from "react";
import { View } from "react-native";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Screen, Text } from "../../ui";

export function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors, spacing, dark } = useTheme();
  return (
    <Screen edges={["top", "bottom", "left", "right"]} padded={false}>
      <LinearGradient
        colors={dark ? ["#2A1820", colors.background] : ["#F6D5C8", colors.background]}
        style={{ flex: 1, paddingHorizontal: spacing.xl, justifyContent: "space-between", paddingVertical: spacing.xxl }}
      >
        <View />
        <View style={{ gap: spacing.md }}>
          <View style={{ width: 64, height: 64, borderRadius: 32, backgroundColor: colors.primary, alignItems: "center", justifyContent: "center" }}>
            <View style={{ width: 24, height: 24, borderRadius: 12, backgroundColor: colors.onPrimary, opacity: 0.9 }} />
          </View>
          <Text variant="display" accessibilityRole="header" style={{ fontSize: 52, lineHeight: 58, fontStyle: "italic" }}>
            lueur
          </Text>
          <Text variant="heading" style={{ fontWeight: "400" }}>
            Des rencontres sincères,{"\n"}près de chez toi.
          </Text>
          <Text tone="muted">100 % gratuit. Pas d&apos;abonnement, pas de likes limités, pas de publicité.</Text>
        </View>
        <View style={{ gap: spacing.sm }}>
          <Button label="Créer un compte" testID="welcome-register" onPress={() => navigation.navigate("Register")} />
          <Button label="J'ai déjà un compte" variant="secondary" testID="welcome-login" onPress={() => navigation.navigate("Login")} />
          <Text variant="caption" tone="subtle" center>
            Réservé aux personnes de 18 ans et plus.
          </Text>
        </View>
      </LinearGradient>
    </Screen>
  );
}
