import React from "react";
import { Pressable, StyleSheet, type PressableProps, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type IconButtonProps = Omit<PressableProps, "style" | "children"> & {
  glyph: string;
  accessibilityLabel: string;
  size?: number;
  tone?: "neutral" | "accent" | "pass";
  style?: StyleProp<ViewStyle>;
};

/** Round button rendering a Unicode glyph; used for discovery actions and headers. */
export function IconButton({ glyph, size = 44, tone = "neutral", style, ...props }: IconButtonProps) {
  const { colors } = useTheme();
  const bg = tone === "accent" ? colors.accent : colors.surface;
  const fg = tone === "accent" ? colors.onAccent : tone === "pass" ? colors.textMuted : colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      hitSlop={8}
      style={({ pressed }) => [
        styles.base,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: bg,
          borderColor: tone === "accent" ? colors.accent : colors.border,
          shadowColor: colors.shadow
        },
        pressed ? styles.pressed : null,
        style
      ]}
      {...props}
    >
      <Text style={{ color: fg, fontSize: size * 0.42, lineHeight: size * 0.52 }}>{glyph}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    shadowOpacity: 0.08,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 6 },
    elevation: 3
  },
  pressed: { transform: [{ scale: 0.94 }] }
});
