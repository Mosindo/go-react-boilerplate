import { Platform } from "react-native";

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 24, xxl: 32, xxxl: 48 } as const;

export const radii = { sm: 10, md: 14, lg: 20, xl: 28, pill: 999 } as const;

export const fonts = {
  display: Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" }),
  body: Platform.select({
    ios: "System",
    android: "sans-serif",
    default: "system-ui, -apple-system, 'Segoe UI', sans-serif"
  })
};

export const typography = {
  display: { fontFamily: fonts.display, fontSize: 34, lineHeight: 40, fontWeight: "700" as const },
  title: { fontFamily: fonts.display, fontSize: 26, lineHeight: 32, fontWeight: "700" as const },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "700" as const },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontSize: 13, lineHeight: 17, fontWeight: "400" as const },
  overline: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: "700" as const,
    letterSpacing: 1.1,
    textTransform: "uppercase" as const
  }
};

export type TypographyVariant = keyof typeof typography;

export const shadow = Platform.select({
  web: { boxShadow: "0 10px 30px rgba(20, 10, 15, 0.12)" },
  default: {
    shadowColor: "#1A0F14",
    shadowOpacity: 0.12,
    shadowRadius: 20,
    shadowOffset: { width: 0, height: 10 },
    elevation: 6
  }
}) as object;
