import React, { useRef } from "react";
import { StyleSheet, TextInput, View } from "react-native";
import { Input, Text, spacing } from "../shared/ui";
import type { BirthdateParts } from "../utils/validation";

type Props = {
  value: BirthdateParts;
  onChange: (value: BirthdateParts) => void;
  error?: string | null;
};

const digits = (v: string) => v.replace(/\D/g, "");

export function BirthdateInput({ value, onChange, error }: Props) {
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  return (
    <View style={styles.wrap}>
      <Text tone="muted" variant="label">
        Date de naissance
      </Text>
      <View style={styles.row}>
        <View style={styles.small}>
          <Input
            accessibilityLabel="Jour de naissance"
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={2}
            onChangeText={(t) => {
              onChange({ ...value, day: digits(t) });
              if (digits(t).length === 2) monthRef.current?.focus();
            }}
            placeholder="JJ"
            testID="birth-day"
            value={value.day}
          />
        </View>
        <View style={styles.small}>
          <Input
            accessibilityLabel="Mois de naissance"
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={2}
            onChangeText={(t) => {
              onChange({ ...value, month: digits(t) });
              if (digits(t).length === 2) yearRef.current?.focus();
            }}
            placeholder="MM"
            ref={monthRef}
            testID="birth-month"
            value={value.month}
          />
        </View>
        <View style={styles.large}>
          <Input
            accessibilityLabel="Année de naissance"
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={4}
            onChangeText={(t) => onChange({ ...value, year: digits(t) })}
            placeholder="AAAA"
            ref={yearRef}
            testID="birth-year"
            value={value.year}
          />
        </View>
      </View>
      {error ? (
        <Text tone="danger" variant="caption">
          {error}
        </Text>
      ) : (
        <Text tone="subtle" variant="caption">
          Seul votre âge est affiché sur votre profil.
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.xs },
  row: { flexDirection: "row", gap: spacing.sm },
  small: { flex: 1 },
  large: { flex: 1.6 }
});
