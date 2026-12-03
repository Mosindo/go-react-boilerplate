import React from "react";
import { StyleSheet, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import { MAX_INTERESTS } from "../../lib/validation";
import { AppText, Button, Chip, LoadingState } from "../../ui";

type Props = { value: string[]; onChange: (next: string[]) => void };

export function InterestPicker({ value, onChange }: Props) {
  const interests = useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: Infinity });
  if (interests.isPending) {
    return <LoadingState />;
  }
  if (interests.isError) {
    return <Button label="Recharger les centres d'intérêt" onPress={() => interests.refetch()} variant="secondary" />;
  }
  const full = value.length >= MAX_INTERESTS;
  const toggle = (slug: string) =>
    onChange(value.includes(slug) ? value.filter((s) => s !== slug) : full ? value : [...value, slug]);
  return (
    <View style={styles.wrap}>
      <AppText tone="muted" variant="caption">
        {value.length}/{MAX_INTERESTS} sélectionnés
      </AppText>
      <View style={styles.chips}>
        {interests.data.map((i) => (
          <Chip
            disabled={full && !value.includes(i.slug)}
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

const styles = StyleSheet.create({
  wrap: { gap: 10 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
