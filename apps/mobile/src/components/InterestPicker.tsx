import React from "react";
import { StyleSheet, View } from "react-native";
import type { Interest } from "../api/types";
import { Chip, Text } from "../ui";

export const MAX_INTERESTS = 10;

type Props = {
  catalog: Interest[];
  selected: string[];
  onChange: (next: string[]) => void;
};

export function InterestPicker({ catalog, selected, onChange }: Props) {
  const toggle = (slug: string) => {
    if (selected.includes(slug)) {
      onChange(selected.filter((s) => s !== slug));
    } else if (selected.length < MAX_INTERESTS) {
      onChange([...selected, slug]);
    }
  };
  return (
    <View style={styles.wrap}>
      <Text variant="caption" tone="muted">
        {selected.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      <View style={styles.chips}>
        {catalog.map((interest) => (
          <Chip
            key={interest.slug}
            label={interest.label}
            selected={selected.includes(interest.slug)}
            disabled={!selected.includes(interest.slug) && selected.length >= MAX_INTERESTS}
            onPress={() => toggle(interest.slug)}
            testID={`interest-${interest.slug}`}
          />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 10 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
