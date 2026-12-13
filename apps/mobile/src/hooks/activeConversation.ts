/** Tracks which conversation is on screen so incoming messages are not counted as unread. */
let active: string | null = null;

export function setActiveConversation(id: string | null) {
  active = id;
}

export function getActiveConversation(): string | null {
  return active;
}
