import { createNavigationContainerRef } from "@react-navigation/native";
import type { AppStackParamList } from "./types";

/** Lets components rendered outside a navigator (match overlay) navigate. */
export const navigationRef = createNavigationContainerRef<AppStackParamList>();
