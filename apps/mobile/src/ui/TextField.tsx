import React, { forwardRef, useState } from "react";
import { StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { useStyles, useTheme } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Text } from "./Text";

type TextFieldProps = TextInputProps & {
  label?: string;
  error?: string | null;
  hint?: string;
  counter?: boolean;
};

export const TextField = forwardRef<TextInput, TextFieldProps>(function TextField(
  { label, error, hint, counter, style, maxLength, value, multiline, onFocus, onBlur, ...props },
  ref
) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const [focused, setFocused] = useState(false);
  return (
    <View style={styles.wrapper}>
      {label ? (
        <Text color="textMuted" variant="label">
          {label}
        </Text>
      ) : null}
      <TextInput
        ref={ref}
        accessibilityLabel={label ?? props.placeholder}
        maxLength={maxLength}
        multiline={multiline}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        placeholderTextColor={theme.colors.textSubtle}
        style={[
          styles.input,
          multiline ? styles.multiline : null,
          focused ? styles.focused : null,
          error ? styles.errored : null,
          style
        ]}
        value={value}
        {...props}
      />
      {error ? (
        <Text accessibilityLiveRegion="polite" color="danger" variant="caption">
          {error}
        </Text>
      ) : hint || (counter && maxLength) ? (
        <View style={styles.footer}>
          <Text color="textSubtle" variant="caption">
            {hint ?? ""}
          </Text>
          {counter && maxLength ? (
            <Text color="textSubtle" variant="caption">
              {(value ?? "").length}/{maxLength}
            </Text>
          ) : null}
        </View>
      ) : null}
    </View>
  );
});

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    wrapper: { gap: t.spacing.xxs + 2 },
    input: {
      minHeight: 52,
      borderRadius: t.radius.md,
      borderWidth: 1,
      borderColor: t.colors.border,
      backgroundColor: t.colors.surface,
      color: t.colors.text,
      paddingHorizontal: t.spacing.md,
      fontSize: 16
    },
    multiline: { minHeight: 110, paddingTop: t.spacing.sm, textAlignVertical: "top" },
    focused: { borderColor: t.colors.primary },
    errored: { borderColor: t.colors.danger },
    footer: { flexDirection: "row", justifyContent: "space-between" }
  });
