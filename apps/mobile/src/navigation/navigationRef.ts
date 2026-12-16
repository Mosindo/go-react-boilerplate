import { createNavigationContainerRef } from "@react-navigation/native";
import type { RootStackParamList } from "./types";

export const navigationRef = createNavigationContainerRef<RootStackParamList>();

export function openChat(matchId: string) {
  if (navigationRef.isReady()) {
    navigationRef.navigate("Chat", { matchId });
  }
}
