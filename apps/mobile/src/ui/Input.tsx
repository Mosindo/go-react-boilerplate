import React, { forwardRef, useState } from "react";
import { StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { radii, spacing, typography, useTheme } from "../theme";
import { Text } from "./Text";

export type InputProps = TextInputProps & {
  label?: string;
  error?: string | null;
  helper?: string;
  showCount?: boolean;
};

export const Input = forwardRef<TextInput, InputProps>(function Input(
  { label, error, helper, showCount, multiline, maxLength, value, style, onFocus, onBlur, ...props },
  ref
) {
  const { colors } = useTheme();
  const [focused, setFocused] = useState(false);
  return (
    <View style={styles.wrap}>
      {label ? (
        <Text variant="label" tone="muted">
          {label}
        </Text>
      ) : null}
      <TextInput
        ref={ref}
        accessibilityLabel={label}
        placeholderTextColor={colors.textSubtle}
        selectionColor={colors.primary}
        multiline={multiline}
        maxLength={maxLength}
        value={value}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        style={[
          typography.body,
          styles.input,
          {
            color: colors.text,
            backgroundColor: colors.surface,
            borderColor: error ? colors.danger : focused ? colors.primary : colors.border
          },
          multiline ? styles.multiline : null,
          style
        ]}
        {...props}
      />
      <View style={styles.footer}>
        {error ? (
          <Text variant="caption" tone="danger" accessibilityLiveRegion="polite">
            {error}
          </Text>
        ) : helper ? (
          <Text variant="caption" tone="subtle">
            {helper}
          </Text>
        ) : (
          <View />
        )}
        {showCount && maxLength ? (
          <Text variant="caption" tone="subtle">
            {(value ?? "").length}/{maxLength}
          </Text>
        ) : null}
      </View>
    </View>
  );
});

const styles = StyleSheet.create({
  wrap: { gap: spacing.xxs + 2 },
  input: {
    minHeight: 52,
    borderWidth: 1.5,
    borderRadius: radii.md,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm
  },
  multiline: { minHeight: 120, textAlignVertical: "top" },
  footer: { flexDirection: "row", justifyContent: "space-between", minHeight: 17 }
});
