import { AppState } from "react-native";

/** Tracks which conversation is on screen so incoming messages are not counted as unread. */
let active: string | null = null;

export function setActiveConversation(id: string | null) {
  active = id;
}

/** False when the app is in the background or its browser tab is hidden: nothing on screen is being read. */
export function isAppVisible(): boolean {
  return AppState.currentState !== "background";
}

export function getActiveConversation(): string | null {
  return isAppVisible() ? active : null;
}
