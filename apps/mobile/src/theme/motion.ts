import { Platform } from "react-native";

// react-native-web can leave a fading Modal half-visible when navigation
// happens during the exit animation: modals appear instantly on web.
export const MODAL_ANIMATION = Platform.OS === "web" ? "none" : "fade";
