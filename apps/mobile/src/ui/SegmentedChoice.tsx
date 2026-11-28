import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Text } from "./Text";
import { colors, radii, spacing } from "./theme";

type Option<T extends string> = { value: T; label: string; description?: string };

type ChoiceListProps<T extends string> = {
  options: Option<T>[];
  selected: T[];
  onToggle: (value: T) => void;
  multiple?: boolean;
  testIDPrefix?: string;
};

/** Large, tappable option rows (radio or checkbox semantics). */
export function ChoiceList<T extends string>({ options, selected, onToggle, multiple = false, testIDPrefix }: ChoiceListProps<T>) {
  return (
    <View style={styles.list} accessibilityRole={multiple ? undefined : "radiogroup"}>
      {options.map((option) => {
        const isSelected = selected.includes(option.value);
        return (
          <Pressable
            key={option.value}
            accessibilityRole={multiple ? "checkbox" : "radio"}
            accessibilityState={multiple ? { checked: isSelected } : { selected: isSelected }}
            accessibilityLabel={option.label}
            onPress={() => onToggle(option.value)}
            testID={testIDPrefix ? `${testIDPrefix}-${option.value}` : undefined}
            style={({ pressed }) => [styles.row, isSelected ? styles.selected : null, pressed ? styles.pressed : null]}
          >
            <View style={styles.texts}>
              <Text variant="bodyStrong">{option.label}</Text>
              {option.description ? (
                <Text variant="caption" tone="muted">
                  {option.description}
                </Text>
              ) : null}
            </View>
            <View style={[multiple ? styles.checkbox : styles.radio, isSelected ? styles.markOn : null]} />
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  list: { gap: spacing.sm },
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.md
  },
  selected: { borderColor: colors.primary, backgroundColor: colors.primarySoft },
  pressed: { opacity: 0.85 },
  texts: { flex: 1, gap: 2 },
  radio: { width: 22, height: 22, borderRadius: 11, borderWidth: 2, borderColor: colors.borderStrong },
  checkbox: { width: 22, height: 22, borderRadius: 6, borderWidth: 2, borderColor: colors.borderStrong },
  markOn: { borderColor: colors.primary, backgroundColor: colors.primary }
});
