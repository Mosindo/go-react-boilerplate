import React from "react";
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Switch,
  View,
  type StyleProp,
  type ViewStyle
} from "react-native";
import { SafeAreaView, type Edge } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { IconButton } from "./Button";
import { AppText } from "./Text";

type ScreenProps = {
  children: React.ReactNode;
  scroll?: boolean;
  padded?: boolean;
  edges?: Edge[];
  contentStyle?: StyleProp<ViewStyle>;
  keyboard?: boolean;
  testID?: string;
};

/** Root container of every screen: safe area, background, optional scroll. */
export function Screen({
  children,
  scroll,
  padded = true,
  edges = ["top"],
  contentStyle,
  keyboard,
  testID
}: ScreenProps) {
  const t = useTheme();
  const inner = scroll ? (
    <ScrollView
      contentContainerStyle={[styles.scrollContent, padded && { padding: t.spacing.lg }, contentStyle]}
      keyboardShouldPersistTaps="handled"
    >
      <View style={styles.maxWidth}>{children}</View>
    </ScrollView>
  ) : (
    <View style={[styles.fill, padded && { padding: t.spacing.lg }, contentStyle]}>{children}</View>
  );
  return (
    <SafeAreaView edges={edges} style={[styles.fill, { backgroundColor: t.colors.background }]} testID={testID}>
      {keyboard ? (
        <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={styles.fill}>
          {inner}
        </KeyboardAvoidingView>
      ) : (
        inner
      )}
    </SafeAreaView>
  );
}

type HeaderProps = { title: string; onBack?: () => void; right?: React.ReactNode; large?: boolean };

export function Header({ title, onBack, right, large }: HeaderProps) {
  const t = useTheme();
  return (
    <View style={[styles.header, { paddingHorizontal: onBack ? t.spacing.xs : t.spacing.lg }]}>
      <View style={styles.headerLeft}>
        {onBack ? <IconButton icon="chevron-back" label="Retour" onPress={onBack} testID="back-button" /> : null}
        <AppText numberOfLines={1} style={styles.headerTitle} variant={large ? "display" : "title"}>
          {title}
        </AppText>
      </View>
      <View style={styles.headerRight}>{right}</View>
    </View>
  );
}

export function Section({
  title,
  children,
  style
}: {
  title?: string;
  children: React.ReactNode;
  style?: StyleProp<ViewStyle>;
}) {
  const t = useTheme();
  return (
    <View style={[styles.section, style]}>
      {title ? (
        <AppText style={{ letterSpacing: 1, textTransform: "uppercase" }} tone="subtle" variant="caption">
          {title}
        </AppText>
      ) : null}
      <View
        style={{
          backgroundColor: t.colors.surface,
          borderRadius: t.radii.lg,
          borderWidth: StyleSheet.hairlineWidth,
          borderColor: t.colors.border,
          overflow: "hidden"
        }}
      >
        {children}
      </View>
    </View>
  );
}

type ToggleRowProps = {
  label: string;
  description?: string;
  value: boolean;
  onChange: (v: boolean) => void;
  testID?: string;
};

export function ToggleRow({ label, description, value, onChange, testID }: ToggleRowProps) {
  const t = useTheme();
  return (
    <View style={[styles.row, { borderBottomColor: t.colors.border }]}>
      <View style={styles.rowText}>
        <AppText variant="body">{label}</AppText>
        {description ? (
          <AppText tone="muted" variant="caption">
            {description}
          </AppText>
        ) : null}
      </View>
      <Switch
        accessibilityLabel={label}
        onValueChange={onChange}
        testID={testID}
        thumbColor="#FFFFFF"
        trackColor={{ false: t.colors.surfaceRaised, true: t.colors.primary }}
        value={value}
      />
    </View>
  );
}

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (v: number) => void;
  testID?: string;
};

/** Accessible numeric control (replaces a slider, works on every platform). */
export function Stepper({ label, value, min, max, step = 1, unit, onChange, testID }: StepperProps) {
  const t = useTheme();
  return (
    <View style={[styles.row, { borderBottomColor: t.colors.border }]} testID={testID}>
      <AppText style={styles.rowText}>{label}</AppText>
      <View style={styles.stepper}>
        <IconButton
          background={t.colors.surfaceAlt}
          disabled={value <= min}
          icon="remove"
          label={`Diminuer ${label}`}
          onPress={() => onChange(Math.max(min, value - step))}
          size={36}
          testID={testID ? `${testID}-minus` : undefined}
        />
        <AppText accessibilityLiveRegion="polite" style={styles.stepperValue} variant="heading">
          {value}
          {unit ? ` ${unit}` : ""}
        </AppText>
        <IconButton
          background={t.colors.surfaceAlt}
          disabled={value >= max}
          icon="add"
          label={`Augmenter ${label}`}
          onPress={() => onChange(Math.min(max, value + step))}
          size={36}
          testID={testID ? `${testID}-plus` : undefined}
        />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  scrollContent: { flexGrow: 1, alignItems: "center" },
  maxWidth: { width: "100%", maxWidth: 560, gap: 18 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", minHeight: 56, gap: 8 },
  headerLeft: { flexDirection: "row", alignItems: "center", flex: 1, gap: 4 },
  headerTitle: { flexShrink: 1 },
  headerRight: { flexDirection: "row", alignItems: "center", gap: 4, paddingRight: 8 },
  section: { gap: 8 },
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: 16,
    paddingVertical: 12,
    gap: 12,
    borderBottomWidth: StyleSheet.hairlineWidth
  },
  rowText: { flex: 1, gap: 2 },
  stepper: { flexDirection: "row", alignItems: "center", gap: 10 },
  stepperValue: { minWidth: 64, textAlign: "center" }
});
