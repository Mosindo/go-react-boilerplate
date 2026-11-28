import { DarkTheme, type Theme } from "@react-navigation/native";
import { colors } from "../ui/theme";

export const navigationTheme: Theme = {
  ...DarkTheme,
  colors: {
    ...DarkTheme.colors,
    primary: colors.primary,
    background: colors.background,
    card: colors.backgroundElevated,
    text: colors.text,
    border: colors.border,
    notification: colors.primary
  }
};

export const stackScreenOptions = {
  headerStyle: { backgroundColor: colors.background },
  headerTintColor: colors.text,
  headerShadowVisible: false,
  headerTitleStyle: { fontWeight: "600" as const },
  contentStyle: { backgroundColor: colors.background },
  headerBackTitle: "Retour"
};
