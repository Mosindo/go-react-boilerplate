import React from "react";
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View, type ViewStyle } from "react-native";
import { SafeAreaView, type Edge } from "react-native-safe-area-context";
import { spacing, useTheme } from "../theme";

type ScreenProps = {
  children: React.ReactNode;
  scroll?: boolean;
  padded?: boolean;
  edges?: Edge[];
  footer?: React.ReactNode;
  header?: React.ReactNode;
  contentStyle?: ViewStyle;
  testID?: string;
};

/** Safe-area aware page shell with optional scrolling and sticky footer. */
export function Screen({
  children,
  scroll,
  padded = true,
  edges = ["top", "left", "right"],
  footer,
  header,
  contentStyle,
  testID
}: ScreenProps) {
  const { colors } = useTheme();
  const inner = [padded ? styles.padded : null, styles.content, contentStyle];
  return (
    <SafeAreaView edges={edges} style={[styles.flex, { backgroundColor: colors.background }]} testID={testID}>
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {header}
        {scroll ? (
          <ScrollView
            contentContainerStyle={[inner, styles.scrollContent]}
            keyboardShouldPersistTaps="handled"
            showsVerticalScrollIndicator={false}
          >
            {children}
          </ScrollView>
        ) : (
          <View style={[styles.flex, inner]}>{children}</View>
        )}
        {footer ? <View style={[styles.footer, { borderTopColor: colors.border }]}>{footer}</View> : null}
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  content: { width: "100%", maxWidth: 640, alignSelf: "center" },
  padded: { paddingHorizontal: spacing.lg },
  scrollContent: { paddingBottom: spacing.xxxl, flexGrow: 1 },
  footer: {
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.sm,
    paddingBottom: spacing.md,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  }
});
