import React, { forwardRef, useState } from "react";
import { StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type InputProps = TextInputProps & {
  label?: string;
  hint?: string;
  error?: string | null;
};

export const Input = forwardRef<TextInput, InputProps>(function Input(
  { label, hint, error, style, multiline, onFocus, onBlur, ...props },
  ref
) {
  const { colors, radii, spacing, typography } = useTheme();
  const [focused, setFocused] = useState(false);
  const borderColor = error ? colors.danger : focused ? colors.accent : colors.border;

  return (
    <View style={styles.wrap}>
      {label ? (
        <Text variant="label" style={{ marginBottom: spacing.xs }}>
          {label}
        </Text>
      ) : null}
      <TextInput
        ref={ref}
        accessibilityLabel={props.accessibilityLabel ?? label}
        placeholderTextColor={colors.textSubtle}
        multiline={multiline}
        onFocus={(event) => {
          setFocused(true);
          onFocus?.(event);
        }}
        onBlur={(event) => {
          setFocused(false);
          onBlur?.(event);
        }}
        style={[
          typography.body,
          {
            color: colors.text,
            backgroundColor: colors.surface,
            borderColor,
            borderRadius: radii.md,
            paddingHorizontal: spacing.md,
            paddingVertical: spacing.sm,
            minHeight: multiline ? 112 : 52,
            textAlignVertical: multiline ? "top" : "center"
          },
          styles.input,
          style
        ]}
        {...props}
      />
      {error ? (
        <Text variant="caption" tone="danger" style={{ marginTop: spacing.xxs }} accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : hint ? (
        <Text variant="caption" tone="muted" style={{ marginTop: spacing.xxs }}>
          {hint}
        </Text>
      ) : null}
    </View>
  );
});

const styles = StyleSheet.create({
  wrap: { alignSelf: "stretch" },
  input: { borderWidth: 1.5 }
});
