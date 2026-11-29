import React, { type ReactNode } from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { Header, Screen, Text } from "../../ui";

export function AuthLayout({
  title,
  subtitle,
  children,
  footer,
  testID
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
  footer?: ReactNode;
  testID?: string;
}) {
  const { spacing } = useTheme();
  return (
    <Screen scroll keyboard footer={footer} testID={testID}>
      <Header back />
      <View style={[styles.content, { gap: spacing.lg }]}>
        <View style={{ gap: spacing.xs }}>
          <Text variant="title" accessibilityRole="header">
            {title}
          </Text>
          {subtitle ? <Text tone="muted">{subtitle}</Text> : null}
        </View>
        {children}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 480, width: "100%", alignSelf: "center", paddingTop: 8 }
});
