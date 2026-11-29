import React, { useRef } from "react";
import { StyleSheet, TextInput, View } from "react-native";
import type { BirthdateParts } from "../../lib/validation";
import { useTheme } from "../../theme";
import { Text } from "../../ui";

/** DD / MM / YYYY input that works the same on iOS, Android and web. */
export function BirthdateInput({
  value,
  onChange,
  error
}: {
  value: BirthdateParts;
  onChange: (value: BirthdateParts) => void;
  error?: string | null;
}) {
  const { colors, radii, typography } = useTheme();
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const field = (key: keyof BirthdateParts, placeholder: string, length: number, next?: React.RefObject<TextInput | null>, ref?: React.RefObject<TextInput | null>) => (
    <TextInput
      ref={ref}
      accessibilityLabel={{ day: "Jour", month: "Mois", year: "Année" }[key]}
      value={value[key]}
      onChangeText={(text) => {
        const digits = text.replace(/\D/g, "").slice(0, length);
        onChange({ ...value, [key]: digits });
        if (digits.length === length) next?.current?.focus();
      }}
      placeholder={placeholder}
      placeholderTextColor={colors.textSubtle}
      keyboardType="number-pad"
      maxLength={length}
      testID={`birthdate-${key}`}
      style={[
        typography.title,
        styles.input,
        {
          color: colors.text,
          borderColor: error ? colors.danger : colors.border,
          backgroundColor: colors.surface,
          borderRadius: radii.md,
          flex: length === 4 ? 1.6 : 1
        }
      ]}
    />
  );
  return (
    <View style={{ gap: 8 }}>
      <View style={styles.row}>
        {field("day", "JJ", 2, monthRef)}
        {field("month", "MM", 2, yearRef, monthRef)}
        {field("year", "AAAA", 4, undefined, yearRef)}
      </View>
      {error ? (
        <Text variant="caption" tone="danger" accessibilityLiveRegion="polite">
          {error}
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", gap: 10 },
  input: { borderWidth: 1.5, textAlign: "center", paddingVertical: 14, minWidth: 0 }
});
