import { createNavigationContainerRef } from "@react-navigation/native";
import type { MainStackParamList } from "./types";

export const navigationRef = createNavigationContainerRef<MainStackParamList>();

export function openConversation(params: MainStackParamList["Conversation"]) {
  if (navigationRef.isReady()) {
    navigationRef.navigate("Conversation", params);
  }
}
