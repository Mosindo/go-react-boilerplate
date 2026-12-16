import React from "react";
import { Pressable, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Props = {
  icon?: keyof typeof Ionicons.glyphMap;
  title: string;
  subtitle?: string;
  onPress?: () => void;
  danger?: boolean;
  toggle?: { value: boolean; onChange: (value: boolean) => void; disabled?: boolean };
  right?: React.ReactNode;
};

export function ListRow({ icon, title, subtitle, onPress, danger, toggle, right }: Props) {
  const { colors, spacing } = useTheme();
  const content = (
    <View style={{ flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingVertical: 14 }}>
      {icon ? <Ionicons color={danger ? colors.danger : colors.textMuted} name={icon} size={21} /> : null}
      <View style={{ flex: 1, gap: 2 }}>
        <Text tone={danger ? "danger" : "default"} variant="body" style={{ fontWeight: "500" }}>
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
          accessibilityLabel={title}
          disabled={toggle.disabled}
          onValueChange={toggle.onChange}
          thumbColor="#FFFFFF"
          trackColor={{ true: colors.primary, false: colors.border }}
          value={toggle.value}
        />
      ) : null}
      {right}
      {onPress && !toggle ? <Ionicons color={colors.textSubtle} name="chevron-forward" size={18} /> : null}
    </View>
  );
  if (!onPress) {
    return content;
  }
  return (
    <Pressable accessibilityRole="button" onPress={onPress} style={({ pressed }) => ({ opacity: pressed ? 0.6 : 1 })}>
      {content}
    </Pressable>
  );
}

export function Card({ children, padded = true }: { children: React.ReactNode; padded?: boolean }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={{
        backgroundColor: colors.surface,
        borderRadius: radii.lg,
        borderWidth: 1,
        borderColor: colors.border,
        paddingHorizontal: padded ? spacing.md : 0,
        paddingVertical: padded ? spacing.xs : 0
      }}
    >
      {children}
    </View>
  );
}
