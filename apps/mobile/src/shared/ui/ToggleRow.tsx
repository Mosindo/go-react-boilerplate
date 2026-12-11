import React from "react";
import { StyleSheet, Switch, View } from "react-native";
import { Text } from "./Text";
import { colors, spacing } from "./tokens";

export type ToggleRowProps = {
  label: string;
  description?: string;
  value: boolean;
  onChange: (value: boolean) => void;
  testID?: string;
};

export function ToggleRow({ description, label, onChange, testID, value }: ToggleRowProps) {
  return (
    <View style={styles.row}>
      <View style={styles.copy}>
        <Text weight="semibold">{label}</Text>
        {description ? (
          <Text tone="muted" variant="caption">
            {description}
          </Text>
        ) : null}
      </View>
      <Switch
        accessibilityLabel={label}
        onValueChange={onChange}
        testID={testID}
        thumbColor={value ? colors.text : colors.textMuted}
        trackColor={{ false: colors.surfaceSubtle, true: colors.primary }}
        value={value}
        // react-native-web only: thumb color when the switch is on.
        {...({ activeThumbColor: colors.text } as object)}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingVertical: spacing.xs
  },
  copy: {
    flex: 1,
    gap: 2
  }
});
