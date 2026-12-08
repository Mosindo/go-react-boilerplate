import React, { forwardRef, useState } from "react";
import { TextInput, View, type TextInputProps } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type TextFieldProps = TextInputProps & {
  label?: string;
  error?: string | null;
  hint?: string;
  counter?: boolean;
};

export const TextField = forwardRef<TextInput, TextFieldProps>(function TextField(
  { label, error, hint, counter, style, multiline, maxLength, value, onFocus, onBlur, ...rest },
  ref
) {
  const t = useTheme();
  const [focused, setFocused] = useState(false);
  return (
    <View style={{ gap: t.spacing.xs }}>
      {label ? (
        <Text variant="label" tone="muted">
          {label}
        </Text>
      ) : null}
      <TextInput
        ref={ref}
        accessibilityLabel={label}
        placeholderTextColor={t.colors.textSubtle}
        value={value}
        maxLength={maxLength}
        multiline={multiline}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        style={[
          t.typography.body,
          {
            color: t.colors.text,
            backgroundColor: t.colors.surface,
            borderWidth: 1.5,
            borderColor: error ? t.colors.danger : focused ? t.colors.primary : t.colors.border,
            borderRadius: t.radii.md,
            paddingHorizontal: t.spacing.md,
            paddingVertical: multiline ? t.spacing.sm : 0,
            minHeight: multiline ? 110 : 52,
            textAlignVertical: multiline ? "top" : "center"
          },
          style
        ]}
        {...rest}
      />
      {error ? (
        <Text variant="caption" tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : hint || (counter && maxLength) ? (
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text variant="caption" tone="subtle">
            {hint ?? ""}
          </Text>
          {counter && maxLength ? (
            <Text variant="caption" tone="subtle">
              {(value ?? "").length}/{maxLength}
            </Text>
          ) : null}
        </View>
      ) : null}
    </View>
  );
});
