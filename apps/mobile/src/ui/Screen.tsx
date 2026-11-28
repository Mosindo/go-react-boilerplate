import React, { type ReactNode } from "react";
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { SafeAreaView, type Edge } from "react-native-safe-area-context";
import { colors, layout, spacing } from "./theme";

type ScreenProps = {
  children: ReactNode;
  scroll?: boolean;
  edges?: Edge[];
  padded?: boolean;
  footer?: ReactNode;
  contentStyle?: StyleProp<ViewStyle>;
  testID?: string;
};

/** Safe-area aware page container with centred max-width content. */
export function Screen({ children, scroll = false, edges = ["top", "bottom"], padded = true, footer, contentStyle, testID }: ScreenProps) {
  const inner = <View style={[styles.content, padded ? styles.padded : null, contentStyle]}>{children}</View>;
  return (
    <SafeAreaView style={styles.root} edges={edges} testID={testID}>
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        {scroll ? (
          <ScrollView contentContainerStyle={styles.scroll} keyboardShouldPersistTaps="handled">
            {inner}
          </ScrollView>
        ) : (
          inner
        )}
        {footer ? <View style={[styles.footer, padded ? styles.padded : null]}>{footer}</View> : null}
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background },
  flex: { flex: 1 },
  scroll: { flexGrow: 1 },
  content: { flex: 1, width: "100%", maxWidth: layout.maxContentWidth, alignSelf: "center" },
  padded: { paddingHorizontal: spacing.lg },
  footer: { width: "100%", maxWidth: layout.maxContentWidth, alignSelf: "center", paddingVertical: spacing.md }
});
