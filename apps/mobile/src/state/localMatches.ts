// Conversations of matches the member just created themselves (they already see the
// match screen, so the realtime "new match" toast would be redundant).
const recent = new Map<string, number>();

export function rememberLocalMatch(conversationId: string): void {
  recent.set(conversationId, Date.now());
}

export function isRecentLocalMatch(conversationId: string): boolean {
  const at = recent.get(conversationId);
  return at !== undefined && Date.now() - at < 30_000;
}
