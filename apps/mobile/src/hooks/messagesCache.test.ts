import type { Message, MessagesPage } from "../api/types";
import { setOtherLastReadAt, upsertMessage, type MessagesCache } from "./queries";

function message(partial: Partial<Message>): Message {
  return {
    id: "m1",
    conversationId: "c1",
    senderId: "u1",
    body: "hello",
    clientMessageId: null,
    createdAt: "2026-12-05T10:00:00.000Z",
    ...partial
  };
}

function cache(pages: MessagesPage[]): MessagesCache {
  return { pages, pageParams: pages.map(() => undefined) };
}

describe("messages cache", () => {
  it("replaces an optimistic message by the server copy (same clientMessageId)", () => {
    const optimistic = message({
      id: "local-1",
      clientMessageId: "k1",
      pending: true,
      createdAt: "2026-12-05T10:05:00.000Z"
    });
    const start = cache([{ messages: [message({}), optimistic], hasMore: false, otherLastReadAt: null }]);
    const saved = message({ id: "m2", clientMessageId: "k1", createdAt: "2026-12-05T10:05:01.000Z" });
    const next = upsertMessage(start, saved);
    expect(next?.pages[0].messages.map((m) => m.id)).toEqual(["m1", "m2"]);
  });

  it("deduplicates realtime echoes and keeps chronological order", () => {
    const start = cache([
      { messages: [message({ id: "m3", createdAt: "2026-12-05T11:00:00.000Z" })], hasMore: true, otherLastReadAt: null }
    ]);
    const once = upsertMessage(start, message({ id: "m2", createdAt: "2026-12-05T10:30:00.000Z" }));
    const twice = upsertMessage(once, message({ id: "m2", createdAt: "2026-12-05T10:30:00.000Z" }));
    expect(twice?.pages[0].messages.map((m) => m.id)).toEqual(["m2", "m3"]);
  });

  it("ignores events for conversations that are not loaded", () => {
    expect(upsertMessage(undefined, message({}))).toBeUndefined();
  });

  it("stores read receipts on the newest page", () => {
    const start = cache([{ messages: [], hasMore: false, otherLastReadAt: null }]);
    expect(setOtherLastReadAt(start, "2026-12-05T12:00:00.000Z")?.pages[0].otherLastReadAt).toBe(
      "2026-12-05T12:00:00.000Z"
    );
  });
});
