import React from "react";
import { View } from "react-native";
import { useInterestsCatalog } from "../api/hooks";
import { useTheme } from "../theme/ThemeProvider";
import { Button, Chip, ChipGroup, LoadingState, Text } from "../ui";

export const MAX_INTERESTS = 10;

type Props = {
  selected: number[];
  onChange: (ids: number[]) => void;
};

export function InterestPicker({ selected, onChange }: Props) {
  const t = useTheme();
  const catalog = useInterestsCatalog();
  if (catalog.isLoading) {
    return <LoadingState />;
  }
  if (catalog.isError || !catalog.data) {
    return <Button label="Reload interests" variant="secondary" onPress={() => void catalog.refetch()} />;
  }
  const toggle = (id: number) => {
    if (selected.includes(id)) {
      onChange(selected.filter((x) => x !== id));
    } else if (selected.length < MAX_INTERESTS) {
      onChange([...selected, id]);
    }
  };
  return (
    <View style={{ gap: t.spacing.sm }}>
      <Text variant="caption" tone="muted">
        {selected.length}/{MAX_INTERESTS} selected
      </Text>
      <ChipGroup>
        {catalog.data.map((i) => (
          <Chip key={i.id} label={i.label} selected={selected.includes(i.id)} onPress={() => toggle(i.id)} testID={`interest-${i.slug}`} />
        ))}
      </ChipGroup>
    </View>
  );
}
