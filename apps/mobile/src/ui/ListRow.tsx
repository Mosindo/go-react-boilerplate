import React from "react";
import { Platform, Pressable, StyleSheet, Switch, View, type SwitchProps } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ListRowProps = {
  icon?: keyof typeof Ionicons.glyphMap;
  title: string;
  subtitle?: string;
  onPress?: () => void;
  danger?: boolean;
  toggle?: { value: boolean; onChange: (v: boolean) => void; disabled?: boolean };
  testID?: string;
};

// react-native-web colours the active thumb through a web-only prop.
type WebSwitchProps = SwitchProps & { activeThumbColor?: string };

export function ListRow({ icon, title, subtitle, onPress, danger, toggle, testID }: ListRowProps) {
  const { colors } = useTheme();
  const fg = danger ? colors.danger : colors.text;
  const switchProps: WebSwitchProps = Platform.OS === "web" ? { activeThumbColor: "#FFFFFF" } : {};
  const content = (
    <>
      {icon ? <Ionicons color={danger ? colors.danger : colors.textMuted} name={icon} size={22} /> : null}
      <View style={styles.text}>
        <Text style={{ color: fg }} variant="label">
          {title}
        </Text>
        {subtitle ? (
          <Text tone="muted" variant="caption">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {toggle ? (
        <Switch
          {...switchProps}
          accessibilityLabel={title}
          disabled={toggle.disabled}
          onValueChange={toggle.onChange}
          thumbColor={colors.surface}
          trackColor={{ true: colors.primary, false: colors.border }}
          value={toggle.value}
        />
      ) : onPress ? (
        <Ionicons color={colors.textSubtle} name="chevron-forward" size={18} />
      ) : null}
    </>
  );
  if (!onPress) {
    return (
      <View style={styles.row} testID={testID}>
        {content}
      </View>
    );
  }
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
      testID={testID}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 14,
    paddingVertical: 14,
    paddingHorizontal: 6,
    borderRadius: 12
  },
  text: {
    flex: 1,
    gap: 2
  }
});
