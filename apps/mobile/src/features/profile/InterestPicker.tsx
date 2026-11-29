import React from "react";
import { View } from "react-native";
import { useInterests } from "../../state/profile";
import { Chip, ChipRow, LoadingState, Text } from "../../ui";

const MAX = 10;

export function InterestPicker({ selected, onChange }: { selected: number[]; onChange: (ids: number[]) => void }) {
  const interests = useInterests();
  if (interests.isPending) return <LoadingState />;
  if (interests.isError) {
    return (
      <Text tone="danger" variant="caption">
        Impossible de charger les centres d’intérêt.
      </Text>
    );
  }
  const toggle = (id: number) => {
    if (selected.includes(id)) onChange(selected.filter((x) => x !== id));
    else if (selected.length < MAX) onChange([...selected, id]);
  };
  return (
    <View style={{ gap: 10 }}>
      <Text variant="caption" tone="muted">
        {selected.length}/{MAX} sélectionnés
      </Text>
      <ChipRow>
        {interests.data.map((interest) => {
          const isSelected = selected.includes(interest.id);
          return (
            <Chip
              key={interest.id}
              label={interest.label}
              selected={isSelected}
              disabled={!isSelected && selected.length >= MAX}
              onPress={() => toggle(interest.id)}
              testID={`interest-${interest.slug}`}
            />
          );
        })}
      </ChipRow>
    </View>
  );
}
