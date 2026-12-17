import React, { useCallback, useRef, useState } from "react";
import { Modal, Pressable, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { Text } from "./Text";

type ConfirmOptions = {
  title: string;
  message?: string;
  confirmLabel?: string;
  destructive?: boolean;
};

/**
 * Cross-platform confirmation dialog (Alert.alert is a no-op on web).
 * Usage: const [dialog, confirm] = useConfirm(); if (await confirm({...})) ...
 */
export function useConfirm(): [React.ReactNode, (options: ConfirmOptions) => Promise<boolean>] {
  const { colors, radii, spacing } = useTheme();
  const [options, setOptions] = useState<ConfirmOptions | null>(null);
  const resolver = useRef<((value: boolean) => void) | null>(null);

  const confirm = useCallback((opts: ConfirmOptions) => {
    setOptions(opts);
    return new Promise<boolean>((resolve) => {
      resolver.current = resolve;
    });
  }, []);

  const close = (value: boolean) => {
    resolver.current?.(value);
    resolver.current = null;
    setOptions(null);
  };

  const dialog = (
    <Modal visible={options !== null} transparent animationType="fade" onRequestClose={() => close(false)}>
      <Pressable style={{ flex: 1, backgroundColor: colors.overlay, justifyContent: "center", padding: spacing.xl }} onPress={() => close(false)}>
        <Pressable
          onPress={() => undefined}
          style={{ backgroundColor: colors.elevated, borderRadius: radii.xl, padding: spacing.xl, gap: spacing.md }}
          accessibilityViewIsModal
        >
          <Text variant="heading">{options?.title}</Text>
          {options?.message ? <Text tone="muted">{options.message}</Text> : null}
          <View style={{ gap: spacing.xs, marginTop: spacing.xs }}>
            <Button label={options?.confirmLabel ?? "Confirmer"} variant={options?.destructive ? "danger" : "primary"} size="md" onPress={() => close(true)} />
            <Button label="Annuler" variant="ghost" size="md" onPress={() => close(false)} />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
  return [dialog, confirm];
}
