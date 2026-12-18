import React, { forwardRef, useState } from "react";
import { StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { Text } from "./Text";
import { colors, radii, spacing, typography } from "./tokens";

export type InputProps = TextInputProps & {
  label?: string;
  hint?: string;
  error?: string | null;
};

export const Input = forwardRef<TextInput, InputProps>(function Input(
  { label, hint, error, multiline, style, onFocus, onBlur, ...props },
  ref
) {
  const [focused, setFocused] = useState(false);
  return (
    <View style={styles.field}>
      {label ? (
        <Text tone="muted" variant="label">
          {label}
        </Text>
      ) : null}
      <TextInput
        accessibilityLabel={label ?? props.placeholder}
        multiline={multiline}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        placeholderTextColor={colors.textSubtle}
        ref={ref}
        selectionColor={colors.primary}
        style={[
          styles.input,
          multiline ? styles.multiline : null,
          focused ? styles.focused : null,
          error ? styles.error : null,
          style
        ]}
        {...props}
      />
      {error ? (
        <Text accessibilityLiveRegion="polite" tone="danger" variant="caption">
          {error}
        </Text>
      ) : hint ? (
        <Text tone="subtle" variant="caption">
          {hint}
        </Text>
      ) : null}
    </View>
  );
});

const styles = StyleSheet.create({
  field: {
    gap: spacing.xs
  },
  input: {
    ...typography.body,
    color: colors.text,
    backgroundColor: colors.surface,
    borderColor: colors.border,
    borderWidth: 1,
    borderRadius: radii.md,
    minHeight: 52,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md
  },
  multiline: {
    minHeight: 120,
    textAlignVertical: "top"
  },
  focused: {
    borderColor: colors.primary,
    backgroundColor: colors.surfaceMuted
  },
  error: {
    borderColor: colors.danger
  }
});
