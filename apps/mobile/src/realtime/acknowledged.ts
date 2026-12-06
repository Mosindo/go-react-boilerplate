// Matches already celebrated on screen (match modal), so the realtime echo of
// the same match does not also raise a toast.
const acknowledged = new Set<string>();

export function acknowledgeMatch(matchId: string): void {
  acknowledged.add(matchId);
}

export function isMatchAcknowledged(matchId: string): boolean {
  return acknowledged.has(matchId);
}
