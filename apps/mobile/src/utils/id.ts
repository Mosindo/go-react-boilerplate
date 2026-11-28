/**
 * RFC 4122 v4-shaped identifier used as an idempotency key for chat messages
 * (not a security token, so Math.random is sufficient).
 */
export function clientId(): string {
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === "x" ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}
