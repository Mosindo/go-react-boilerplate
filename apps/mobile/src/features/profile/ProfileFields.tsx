import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { Gender, RelationshipGoal } from "../../api/types";
import { genderOptions, goalOptions } from "../../lib/labels";
import { useInterests } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Chip, Text, TextField } from "../../ui";

export const MAX_INTERESTS = 8;

export function BirthdateFields({
  day,
  month,
  year,
  onChange,
  error
}: {
  day: string;
  month: string;
  year: string;
  onChange: (part: "day" | "month" | "year", value: string) => void;
  error?: string | null;
}) {
  const styles = useStyles(makeStyles);
  const digits = (v: string) => v.replace(/\D/g, "");
  return (
    <View style={styles.gap}>
      <Text color="textMuted" variant="label">
        Date de naissance
      </Text>
      <View style={styles.row}>
        <View style={styles.small}>
          <TextField
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={2}
            onChangeText={(v) => onChange("day", digits(v))}
            placeholder="JJ"
            testID="birth-day"
            value={day}
          />
        </View>
        <View style={styles.small}>
          <TextField
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={2}
            onChangeText={(v) => onChange("month", digits(v))}
            placeholder="MM"
            testID="birth-month"
            value={month}
          />
        </View>
        <View style={styles.large}>
          <TextField
            inputMode="numeric"
            keyboardType="number-pad"
            maxLength={4}
            onChangeText={(v) => onChange("year", digits(v))}
            placeholder="AAAA"
            testID="birth-year"
            value={year}
          />
        </View>
      </View>
      {error ? (
        <Text color="danger" variant="caption">
          {error}
        </Text>
      ) : (
        <Text color="textSubtle" variant="caption">
          Seul votre âge est visible. La date ne pourra plus être modifiée.
        </Text>
      )}
    </View>
  );
}

function OptionRow({
  label,
  selected,
  onPress,
  testID,
  multi
}: {
  label: string;
  selected: boolean;
  onPress: () => void;
  testID?: string;
  multi?: boolean;
}) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const icon = multi ? (selected ? "checkbox" : "square-outline") : selected ? "radio-button-on" : "radio-button-off";
  return (
    <Pressable
      accessibilityRole={multi ? "checkbox" : "radio"}
      accessibilityState={multi ? { checked: selected } : { selected }}
      onPress={onPress}
      style={[styles.option, selected ? styles.optionSelected : null]}
      testID={testID}
    >
      <Text style={styles.flex}>{label}</Text>
      <Ionicons color={selected ? theme.colors.primary : theme.colors.textSubtle} name={icon} size={22} />
    </Pressable>
  );
}

export function GenderSelect({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.gap}>
      {genderOptions.map((g) => (
        <OptionRow
          key={g.value}
          label={g.label}
          onPress={() => onChange(g.value)}
          selected={value === g.value}
          testID={`gender-${g.value}`}
        />
      ))}
    </View>
  );
}

export function InterestedInSelect({ value, onChange }: { value: Gender[]; onChange: (g: Gender[]) => void }) {
  const styles = useStyles(makeStyles);
  const toggle = (g: Gender) => {
    const next = value.includes(g) ? value.filter((v) => v !== g) : [...value, g];
    if (next.length > 0) {
      onChange(next);
    }
  };
  return (
    <View style={styles.gap}>
      {genderOptions.map((g) => (
        <OptionRow
          key={g.value}
          label={g.plural}
          multi
          onPress={() => toggle(g.value)}
          selected={value.includes(g.value)}
          testID={`interested-${g.value}`}
        />
      ))}
    </View>
  );
}

export function GoalSelect({ value, onChange }: { value: RelationshipGoal; onChange: (g: RelationshipGoal) => void }) {
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.gap}>
      {goalOptions.map((g) => (
        <OptionRow
          key={g.value}
          label={`${g.emoji}  ${g.label}`}
          onPress={() => onChange(g.value)}
          selected={value === g.value}
          testID={`goal-${g.value}`}
        />
      ))}
    </View>
  );
}

export function InterestPicker({ value, onChange }: { value: string[]; onChange: (slugs: string[]) => void }) {
  const styles = useStyles(makeStyles);
  const interests = useInterests();
  const toggle = (slug: string) => {
    if (value.includes(slug)) {
      onChange(value.filter((s) => s !== slug));
    } else if (value.length < MAX_INTERESTS) {
      onChange([...value, slug]);
    }
  };
  return (
    <View style={styles.gap}>
      <Text color="textMuted" variant="caption">
        {value.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      <View style={styles.chips}>
        {(interests.data ?? []).map((i) => (
          <Chip
            key={i.slug}
            label={i.label}
            onPress={() => toggle(i.slug)}
            selected={value.includes(i.slug)}
            testID={`interest-${i.slug}`}
          />
        ))}
      </View>
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    gap: { gap: t.spacing.xs },
    row: { flexDirection: "row", gap: t.spacing.xs },
    small: { flex: 1 },
    large: { flex: 1.6 },
    flex: { flex: 1 },
    chips: { flexDirection: "row", flexWrap: "wrap", gap: t.spacing.xs },
    option: {
      flexDirection: "row",
      alignItems: "center",
      minHeight: 54,
      paddingHorizontal: t.spacing.md,
      borderRadius: t.radius.md,
      borderWidth: 1,
      borderColor: t.colors.border,
      backgroundColor: t.colors.surface
    },
    optionSelected: { borderColor: t.colors.primary, backgroundColor: t.colors.primarySoft }
  });
