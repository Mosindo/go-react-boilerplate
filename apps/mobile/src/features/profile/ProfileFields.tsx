import React, { useRef } from "react";
import { Pressable, StyleSheet, TextInput, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { Gender, Interest, LookingFor } from "../../api/types";
import { radii, spacing, useTheme } from "../../theme";
import { Chip, Text } from "../../ui";
import { genderOptions, lookingForOptions } from "../../utils/labels";
import type { BirthDateParts } from "../../utils/validation";

export function BirthDateField({
  value,
  onChange,
  error
}: {
  value: BirthDateParts;
  onChange: (next: BirthDateParts) => void;
  error?: string | null;
}) {
  const { colors } = useTheme();
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const input = (
    key: keyof BirthDateParts,
    placeholder: string,
    maxLength: number,
    next?: React.RefObject<TextInput | null>,
    ref?: React.RefObject<TextInput | null>
  ) => (
    <TextInput
      ref={ref}
      testID={`birth-${key}`}
      accessibilityLabel={{ day: "Jour", month: "Mois", year: "Année" }[key]}
      value={value[key]}
      placeholder={placeholder}
      placeholderTextColor={colors.textSubtle}
      keyboardType="number-pad"
      maxLength={maxLength}
      onChangeText={(text) => {
        const digits = text.replace(/\D/g, "");
        onChange({ ...value, [key]: digits });
        if (digits.length === maxLength) {
          next?.current?.focus();
        }
      }}
      style={[
        styles.dateInput,
        key === "year" ? styles.yearInput : null,
        { color: colors.text, backgroundColor: colors.surfaceAlt, borderColor: error ? colors.danger : colors.border }
      ]}
    />
  );
  return (
    <View style={styles.field}>
      <Text variant="label" tone="muted">
        Date de naissance
      </Text>
      <View style={styles.dateRow}>
        {input("day", "JJ", 2, monthRef)}
        <Text tone="subtle">/</Text>
        {input("month", "MM", 2, yearRef, monthRef)}
        <Text tone="subtle">/</Text>
        {input("year", "AAAA", 4, undefined, yearRef)}
      </View>
      {error ? (
        <Text variant="caption" tone="danger">
          {error}
        </Text>
      ) : (
        <Text variant="caption" tone="subtle">
          Seul votre âge est visible, jamais votre date de naissance.
        </Text>
      )}
    </View>
  );
}

export function OptionRow({
  label,
  selected,
  onPress,
  multi,
  testID
}: {
  label: string;
  selected: boolean;
  onPress: () => void;
  multi?: boolean;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <Pressable
      testID={testID}
      accessibilityRole={multi ? "checkbox" : "radio"}
      accessibilityState={{ checked: selected }}
      onPress={onPress}
      style={({ pressed }) => [
        styles.option,
        {
          backgroundColor: selected ? colors.primarySoft : colors.surfaceAlt,
          borderColor: selected ? colors.primary : colors.border,
          opacity: pressed ? 0.85 : 1
        }
      ]}
    >
      <Text style={styles.optionLabel}>{label}</Text>
      <Ionicons
        name={multi ? (selected ? "checkbox" : "square-outline") : selected ? "radio-button-on" : "radio-button-off"}
        size={22}
        color={selected ? colors.primary : colors.textSubtle}
      />
    </Pressable>
  );
}

export function GenderPicker({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  return (
    <View style={styles.options}>
      {genderOptions.map((o) => (
        <OptionRow
          key={o.value}
          testID={`gender-${o.value}`}
          label={o.label}
          selected={value === o.value}
          onPress={() => onChange(o.value)}
        />
      ))}
    </View>
  );
}

export function InterestedInPicker({ value, onChange }: { value: Gender[]; onChange: (g: Gender[]) => void }) {
  return (
    <View style={styles.options}>
      {genderOptions.map((o) => {
        const selected = value.includes(o.value);
        return (
          <OptionRow
            key={o.value}
            testID={`interested-${o.value}`}
            multi
            label={o.plural}
            selected={selected}
            onPress={() => onChange(selected ? value.filter((g) => g !== o.value) : [...value, o.value])}
          />
        );
      })}
    </View>
  );
}

export function LookingForPicker({ value, onChange }: { value: LookingFor; onChange: (v: LookingFor) => void }) {
  return (
    <View style={styles.options}>
      {lookingForOptions.map((o) => (
        <OptionRow
          key={o.value}
          label={`${o.emoji}  ${o.label}`}
          selected={value === o.value}
          onPress={() => onChange(o.value)}
        />
      ))}
    </View>
  );
}

export const MAX_INTERESTS = 10;

export function InterestPicker({
  interests,
  selected,
  onChange
}: {
  interests: Interest[];
  selected: string[];
  onChange: (slugs: string[]) => void;
}) {
  const categories = Array.from(new Set(interests.map((i) => i.category)));
  const full = selected.length >= MAX_INTERESTS;
  return (
    <View style={styles.categories}>
      <Text variant="caption" tone="muted">
        {selected.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      {categories.map((category) => (
        <View key={category} style={styles.category}>
          <Text variant="label" tone="muted">
            {category}
          </Text>
          <View style={styles.chips}>
            {interests
              .filter((i) => i.category === category)
              .map((interest) => {
                const isOn = selected.includes(interest.slug);
                return (
                  <Chip
                    key={interest.slug}
                    testID={`interest-${interest.slug}`}
                    label={interest.label}
                    selected={isOn}
                    disabled={!isOn && full}
                    onPress={() => onChange(isOn ? selected.filter((s) => s !== interest.slug) : [...selected, interest.slug])}
                  />
                );
              })}
          </View>
        </View>
      ))}
    </View>
  );
}

export function Stepper({
  label,
  value,
  min,
  max,
  step = 1,
  suffix,
  onChange
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (v: number) => void;
}) {
  const { colors } = useTheme();
  const button = (icon: "remove" | "add", disabled: boolean, next: number) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${icon === "add" ? "Augmenter" : "Diminuer"} ${label}`}
      disabled={disabled}
      onPress={() => onChange(Math.max(min, Math.min(max, next)))}
      style={[styles.stepButton, { backgroundColor: colors.surfaceRaised, opacity: disabled ? 0.4 : 1 }]}
    >
      <Ionicons name={icon} size={18} color={colors.text} />
    </Pressable>
  );
  return (
    <View style={styles.stepper} accessibilityLabel={`${label} : ${value}${suffix ?? ""}`}>
      <Text style={styles.flex}>{label}</Text>
      {button("remove", value <= min, value - step)}
      <Text weight="700" style={styles.stepValue}>
        {value}
        {suffix}
      </Text>
      {button("add", value >= max, value + step)}
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  field: { gap: spacing.xs },
  dateRow: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  dateInput: {
    width: 64,
    height: 56,
    borderRadius: radii.md,
    borderWidth: 1,
    textAlign: "center",
    fontSize: 20,
    fontWeight: "600"
  },
  yearInput: { width: 96 },
  options: { gap: spacing.xs },
  option: {
    minHeight: 54,
    borderRadius: radii.md,
    borderWidth: 1,
    paddingHorizontal: spacing.md,
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm
  },
  optionLabel: { flex: 1 },
  categories: { gap: spacing.md },
  category: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  stepper: { flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingVertical: spacing.xs },
  stepButton: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
  stepValue: { minWidth: 64, textAlign: "center" }
});
