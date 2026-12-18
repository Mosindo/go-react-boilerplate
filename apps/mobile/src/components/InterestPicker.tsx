import React, { useMemo } from "react";
import { StyleSheet, View } from "react-native";
import { useInterests } from "../hooks/queries";
import { Chip, LoadingState, Text, spacing } from "../shared/ui";

export const MAX_INTERESTS = 10;

type Props = {
  value: number[];
  onChange: (ids: number[]) => void;
};

export function InterestPicker({ value, onChange }: Props) {
  const { data, isLoading } = useInterests();
  const groups = useMemo(() => {
    const map = new Map<string, NonNullable<typeof data>>();
    for (const interest of data ?? []) {
      map.set(interest.category, [...(map.get(interest.category) ?? []), interest]);
    }
    return [...map.entries()];
  }, [data]);

  if (isLoading) {
    return <LoadingState label="Chargement des centres d'intérêt…" />;
  }

  const toggle = (id: number) => {
    if (value.includes(id)) {
      onChange(value.filter((v) => v !== id));
    } else if (value.length < MAX_INTERESTS) {
      onChange([...value, id]);
    }
  };

  return (
    <View style={styles.wrap}>
      <Text tone="subtle" variant="caption">
        {value.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      {groups.map(([category, items]) => (
        <View key={category} style={styles.group}>
          <Text tone="muted" variant="eyebrow">
            {category}
          </Text>
          <View style={styles.row}>
            {items.map((interest) => (
              <Chip
                disabled={!value.includes(interest.id) && value.length >= MAX_INTERESTS}
                key={interest.id}
                label={interest.label}
                onPress={() => toggle(interest.id)}
                selected={value.includes(interest.id)}
                testID={`interest-${interest.slug}`}
              />
            ))}
          </View>
        </View>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.lg },
  group: { gap: spacing.sm },
  row: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm }
});
