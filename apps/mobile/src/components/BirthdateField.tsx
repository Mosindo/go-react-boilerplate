import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text, TextField } from "../ui";

type Props = {
  day: string;
  month: string;
  year: string;
  onChange: (next: { day: string; month: string; year: string }) => void;
  error?: string | null;
};

export function BirthdateField({ day, month, year, onChange, error }: Props) {
  const t = useTheme();
  const digits = (v: string, n: number) => v.replace(/\D/g, "").slice(0, n);
  return (
    <View style={{ gap: t.spacing.xs }}>
      <Text variant="label" tone="muted">
        Birthdate
      </Text>
      <View style={{ flexDirection: "row", gap: t.spacing.sm }}>
        <View style={{ flex: 1 }}>
          <TextField
            placeholder="DD"
            accessibilityLabel="Day of birth"
            value={day}
            keyboardType="number-pad"
            onChangeText={(v) => onChange({ day: digits(v, 2), month, year })}
            testID="birth-day"
          />
        </View>
        <View style={{ flex: 1 }}>
          <TextField
            placeholder="MM"
            accessibilityLabel="Month of birth"
            value={month}
            keyboardType="number-pad"
            onChangeText={(v) => onChange({ day, month: digits(v, 2), year })}
            testID="birth-month"
          />
        </View>
        <View style={{ flex: 1.5 }}>
          <TextField
            placeholder="YYYY"
            accessibilityLabel="Year of birth"
            value={year}
            keyboardType="number-pad"
            onChangeText={(v) => onChange({ day, month, year: digits(v, 4) })}
            testID="birth-year"
          />
        </View>
      </View>
      {error ? (
        <Text variant="caption" tone="danger">
          {error}
        </Text>
      ) : (
        <Text variant="caption" tone="subtle">
          Only your age is shown on your profile.
        </Text>
      )}
    </View>
  );
}
