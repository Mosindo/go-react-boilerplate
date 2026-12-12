import React from "react";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export function SectionTitle({ children }: { children: string }) {
  const { spacing } = useTheme();
  return (
    <Text variant="caption" tone="muted" style={{ marginTop: spacing.xl, marginBottom: spacing.xs, textTransform: "uppercase", letterSpacing: 1 }}>
      {children}
    </Text>
  );
}
