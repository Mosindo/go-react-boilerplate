import React, { forwardRef, useState } from "react";
import { Pressable, StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export type TextFieldProps = TextInputProps & {
  label: string;
  error?: string | null;
  hint?: string;
  counter?: boolean;
};

export const TextField = forwardRef<TextInput, TextFieldProps>(function TextField(
  { label, error, hint, counter, secureTextEntry, multiline, maxLength, value, style, ...rest },
  ref
) {
  const { colors, radii, spacing, type } = useTheme();
  const [focused, setFocused] = useState(false);
  const [revealed, setRevealed] = useState(false);
  const borderColor = error ? colors.danger : focused ? colors.primary : colors.border;
  return (
    <View style={{ gap: 6 }}>
      <Text variant="label" tone="muted">
        {label}
      </Text>
      <View
        style={[
          styles.box,
          { borderColor, borderRadius: radii.md, backgroundColor: colors.surface, paddingHorizontal: spacing.md, minHeight: multiline ? 112 : 52 }
        ]}
      >
        <TextInput
          ref={ref}
          accessibilityLabel={label}
          placeholderTextColor={colors.textSubtle}
          selectionColor={colors.primary}
          secureTextEntry={secureTextEntry && !revealed}
          multiline={multiline}
          maxLength={maxLength}
          value={value}
          onFocus={(e) => {
            setFocused(true);
            rest.onFocus?.(e);
          }}
          onBlur={(e) => {
            setFocused(false);
            rest.onBlur?.(e);
          }}
          style={[
            type.body,
            styles.input,
            { color: colors.text, textAlignVertical: multiline ? "top" : "center", paddingVertical: multiline ? spacing.sm : 0 },
            style
          ]}
          {...rest}
        />
        {secureTextEntry ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={revealed ? "Masquer le mot de passe" : "Afficher le mot de passe"}
            onPress={() => setRevealed((v) => !v)}
            hitSlop={10}
          >
            <Text variant="label" tone="primary">
              {revealed ? "Masquer" : "Afficher"}
            </Text>
          </Pressable>
        ) : null}
      </View>
      <View style={styles.footer}>
        {error ? (
          <Text variant="caption" tone="danger" accessibilityLiveRegion="polite">
            {error}
          </Text>
        ) : hint ? (
          <Text variant="caption" tone="subtle">
            {hint}
          </Text>
        ) : (
          <View />
        )}
        {counter && maxLength ? (
          <Text variant="caption" tone="subtle">
            {(value ?? "").length}/{maxLength}
          </Text>
        ) : null}
      </View>
    </View>
  );
});

const styles = StyleSheet.create({
  box: { borderWidth: 1.5, flexDirection: "row", alignItems: "center", gap: 8 },
  input: { flex: 1, minHeight: 48 },
  footer: { flexDirection: "row", justifyContent: "space-between", minHeight: 4 }
});
