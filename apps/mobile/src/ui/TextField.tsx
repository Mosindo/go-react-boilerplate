import { Ionicons } from "@expo/vector-icons";
import React, { forwardRef, useState } from "react";
import { Pressable, StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

export type TextFieldProps = TextInputProps & {
  label?: string;
  error?: string | null;
  hint?: string;
  secureToggle?: boolean;
  counter?: boolean;
};

export const TextField = forwardRef<TextInput, TextFieldProps>(function TextField(
  { label, error, hint, secureToggle, counter, style, multiline, maxLength, value, secureTextEntry, ...props },
  ref
) {
  const { colors, radii } = useTheme();
  const [focused, setFocused] = useState(false);
  const [hidden, setHidden] = useState(true);
  const borderColor = error ? colors.danger : focused ? colors.primary : colors.border;

  return (
    <View style={styles.wrap}>
      {label ? (
        <Text variant="label" weight="semibold">
          {label}
        </Text>
      ) : null}
      <View
        style={[styles.field, { borderColor, backgroundColor: colors.surface, borderRadius: radii.md, minHeight: multiline ? 110 : 52 }]}
      >
        <TextInput
          ref={ref}
          placeholderTextColor={colors.textSubtle}
          selectionColor={colors.primary}
          onFocus={(e) => {
            setFocused(true);
            props.onFocus?.(e);
          }}
          onBlur={(e) => {
            setFocused(false);
            props.onBlur?.(e);
          }}
          multiline={multiline}
          maxLength={maxLength}
          value={value}
          secureTextEntry={secureToggle ? hidden : secureTextEntry}
          accessibilityLabel={label ?? props.placeholder}
          style={[styles.input, { color: colors.text }, multiline ? styles.multiline : null, style]}
          {...props}
        />
        {secureToggle ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={hidden ? "Afficher le mot de passe" : "Masquer le mot de passe"}
            onPress={() => setHidden((v) => !v)}
            hitSlop={10}
            style={styles.toggle}
          >
            <Ionicons name={hidden ? "eye-outline" : "eye-off-outline"} size={20} color={colors.textMuted} />
          </Pressable>
        ) : null}
      </View>
      {error ? (
        <Text variant="caption" tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : hint || (counter && maxLength) ? (
        <View style={styles.footer}>
          <Text variant="caption" tone="muted" style={styles.hint}>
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

const styles = StyleSheet.create({
  wrap: { gap: 6 },
  field: { borderWidth: 1.5, flexDirection: "row", alignItems: "center", paddingHorizontal: 14 },
  input: { flex: 1, fontSize: 16, paddingVertical: 12, outlineStyle: "none" } as object,
  multiline: { textAlignVertical: "top", minHeight: 96 },
  toggle: { paddingLeft: 8 },
  footer: { flexDirection: "row", justifyContent: "space-between", gap: 8 },
  hint: { flex: 1 }
});
