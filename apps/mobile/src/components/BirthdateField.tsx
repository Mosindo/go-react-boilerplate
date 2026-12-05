import React, { useRef } from "react";
import { StyleSheet, TextInput, View } from "react-native";
import { colors, radii, spacing, typography } from "../theme/tokens";
import { Text } from "../ui";
import type { BirthdateParts } from "../utils/validation";

type Props = {
  value: BirthdateParts;
  onChange: (value: BirthdateParts) => void;
  error?: string | null;
  disabled?: boolean;
};

export function BirthdateField({ value, onChange, error, disabled }: Props) {
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const digits = (v: string) => v.replace(/\D/g, "");

  const field = (
    key: keyof BirthdateParts,
    placeholder: string,
    maxLength: number,
    ref?: React.RefObject<TextInput | null>,
    next?: React.RefObject<TextInput | null>
  ) => (
    <TextInput
      ref={ref}
      value={value[key]}
      editable={!disabled}
      onChangeText={(text) => {
        const clean = digits(text).slice(0, maxLength);
        onChange({ ...value, [key]: clean });
        if (clean.length === maxLength) {
          next?.current?.focus();
        }
      }}
      placeholder={placeholder}
      placeholderTextColor={colors.textSubtle}
      keyboardType="number-pad"
      maxLength={maxLength}
      accessibilityLabel={placeholder}
      testID={`birthdate-${key}`}
      style={[
        styles.input,
        maxLength === 4 ? styles.year : null,
        error ? styles.errored : null,
        disabled ? styles.disabled : null
      ]}
    />
  );

  return (
    <View style={styles.wrap}>
      <Text variant="label" tone="muted">
        Date de naissance
      </Text>
      <View style={styles.row}>
        {field("day", "JJ", 2, undefined, monthRef)}
        {field("month", "MM", 2, monthRef, yearRef)}
        {field("year", "AAAA", 4, yearRef)}
      </View>
      {error ? (
        <Text variant="caption" tone="danger">
          {error}
        </Text>
      ) : (
        <Text variant="caption" tone="subtle">
          {disabled ? "La date de naissance ne peut plus être modifiée." : "Seul votre âge sera affiché."}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.xs },
  row: { flexDirection: "row", gap: spacing.xs },
  input: {
    ...typography.body,
    color: colors.text,
    backgroundColor: colors.surface,
    borderColor: colors.border,
    borderWidth: 1,
    borderRadius: radii.md,
    width: 64,
    height: 52,
    textAlign: "center"
  },
  year: { width: 92 },
  errored: { borderColor: colors.danger },
  disabled: { opacity: 0.6 }
});
