import React from "react";
import { StyleSheet, View } from "react-native";
import { MAX_INTERESTS } from "../lib/validation";
import { useInterests } from "../state/hooks";
import { spacing } from "../theme";
import { Chip, Text } from "../ui";

export function InterestPicker({ value, onChange }: { value: string[]; onChange: (next: string[]) => void }) {
  const { data, isLoading, isError } = useInterests();
  if (isLoading) {
    return <Text tone="muted">Chargement des centres dâintérêt…</Text>;
  }
  if (isError || !data) {
    return <Text tone="danger">Impossible de charger les centres dâintérêt.</Text>;
  }
  const full = value.length >= MAX_INTERESTS;
  return (
    <View style={styles.wrap}>
      <Text tone="muted" variant="caption">
        {value.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      <View style={styles.chips}>
        {data.map((interest) => {
          const selected = value.includes(interest.slug);
          return (
            <Chip
              disabled={full && !selected}
              key={interest.slug}
              label={interest.label}
              onPress={() => onChange(selected ? value.filter((s) => s !== interest.slug) : [...value, interest.slug])}
              selected={selected}
              testID={`interest-${interest.slug}`}
            />
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
