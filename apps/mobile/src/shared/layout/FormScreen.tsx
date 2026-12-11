import React, { type ReactNode } from "react";
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { colors, spacing } from "../ui";

type FormScreenProps = {
  children: ReactNode;
  testID?: string;
  contentStyle?: StyleProp<ViewStyle>;
  /** Set when the screen has no native header and needs the top inset. */
  topInset?: boolean;
};

/** Scrollable, keyboard-aware container with a readable max width. */
export function FormScreen({ children, contentStyle, testID, topInset = false }: FormScreenProps) {
  return (
    <SafeAreaView edges={topInset ? ["top", "left", "right"] : ["left", "right"]} style={styles.safe}>
      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={styles.flex}>
        <ScrollView contentContainerStyle={styles.scroll} keyboardShouldPersistTaps="handled" testID={testID}>
          <View style={[styles.content, contentStyle]}>{children}</View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background
  },
  flex: {
    flex: 1
  },
  scroll: {
    flexGrow: 1,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.xl
  },
  content: {
    width: "100%",
    maxWidth: 560,
    alignSelf: "center",
    gap: spacing.lg
  }
});
