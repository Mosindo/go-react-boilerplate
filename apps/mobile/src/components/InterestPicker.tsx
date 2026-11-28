import React, { useMemo } from "react";
import { StyleSheet, View } from "react-native";
import type { Interest } from "../api/types";
import { useInterests } from "../state/queries";
import { Chip, ErrorState, LoadingState, Text, spacing } from "../ui";

export const MAX_INTERESTS = 10;

type InterestPickerProps = {
  selected: number[];
  onChange: (ids: number[]) => void;
};

export function InterestPicker({ selected, onChange }: InterestPickerProps) {
  const { data, isLoading, isError, refetch } = useInterests();
  const groups = useMemo(() => {
    const map = new Map<string, Interest[]>();
    for (const interest of data ?? []) {
      map.set(interest.category, [...(map.get(interest.category) ?? []), interest]);
    }
    return Array.from(map.entries());
  }, [data]);

  if (isLoading) return <LoadingState />;
  if (isError) return <ErrorState onRetry={() => void refetch()} />;

  const toggle = (id: number) => {
    if (selected.includes(id)) onChange(selected.filter((v) => v !== id));
    else if (selected.length < MAX_INTERESTS) onChange([...selected, id]);
  };

  return (
    <View style={styles.container}>
      <Text variant="caption" tone="subtle">
        {selected.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      {groups.map(([category, interests]) => (
        <View key={category} style={styles.group}>
          <Text variant="overline" tone="subtle">
            {category}
          </Text>
          <View style={styles.chips}>
            {interests.map((interest) => (
              <Chip
                key={interest.id}
                label={interest.label}
                selected={selected.includes(interest.id)}
                disabled={!selected.includes(interest.id) && selected.length >= MAX_INTERESTS}
                onPress={() => toggle(interest.id)}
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
  container: { gap: spacing.md },
  group: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
