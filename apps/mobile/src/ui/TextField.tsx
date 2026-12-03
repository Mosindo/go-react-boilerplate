import React, { forwardRef, useState } from "react";
import { Pressable, StyleSheet, TextInput, View, type TextInputProps } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { AppText } from "./Text";

type TextFieldProps = TextInputProps & {
  label: string;
  error?: string | null;
  hint?: string;
  maxCount?: number;
  secure?: boolean;
};

export const TextField = forwardRef<TextInput, TextFieldProps>(function TextField(
  { label, error, hint, maxCount, secure, multiline, style, value, ...rest },
  ref
) {
  const t = useTheme();
  const [focused, setFocused] = useState(false);
  const [hidden, setHidden] = useState(true);
  const borderColor = error ? t.colors.danger : focused ? t.colors.primary : t.colors.border;
  return (
    <View style={styles.wrap}>
      <AppText tone="muted" variant="label">
        {label}
      </AppText>
      <View
        style={[
          styles.field,
          { borderColor, backgroundColor: t.colors.surface, borderRadius: t.radii.md },
          multiline && styles.multiline
        ]}
      >
        <TextInput
          accessibilityLabel={label}
          multiline={multiline}
          onBlur={(e) => {
            setFocused(false);
            rest.onBlur?.(e);
          }}
          onFocus={(e) => {
            setFocused(true);
            rest.onFocus?.(e);
          }}
          placeholderTextColor={t.colors.textSubtle}
          ref={ref}
          secureTextEntry={secure ? hidden : undefined}
          style={[styles.input, { color: t.colors.text }, multiline && styles.multilineInput, style]}
          value={value}
          {...rest}
        />
        {secure ? (
          <Pressable
            accessibilityLabel={hidden ? "Afficher le mot de passe" : "Masquer le mot de passe"}
            accessibilityRole="button"
            hitSlop={10}
            onPress={() => setHidden((h) => !h)}
          >
            <Ionicons color={t.colors.textMuted} name={hidden ? "eye-outline" : "eye-off-outline"} size={20} />
          </Pressable>
        ) : null}
      </View>
      <View style={styles.footer}>
        {error ? (
          <AppText accessibilityLiveRegion="polite" tone="danger" variant="caption">
            {error}
          </AppText>
        ) : hint ? (
          <AppText tone="subtle" variant="caption">
            {hint}
          </AppText>
        ) : (
          <View />
        )}
        {maxCount ? (
          <AppText tone="subtle" variant="caption">
            {(value ?? "").length}/{maxCount}
          </AppText>
        ) : null}
      </View>
    </View>
  );
});

const styles = StyleSheet.create({
  wrap: { gap: 6 },
  field: { flexDirection: "row", alignItems: "center", borderWidth: 1.5, paddingHorizontal: 14, minHeight: 52 },
  multiline: { alignItems: "flex-start", paddingVertical: 10 },
  input: { flex: 1, fontSize: 16, paddingVertical: 12 },
  multilineInput: { minHeight: 110, textAlignVertical: "top", paddingVertical: 4 },
  footer: { flexDirection: "row", justifyContent: "space-between", minHeight: 16 }
});
