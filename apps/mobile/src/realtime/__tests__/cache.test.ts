import type { InfiniteData } from "@tanstack/react-query";
import type { Message, MessagesPage } from "../../api/types";
import { addMessageToCache } from "../RealtimeProvider";

const message = (id: string, body = id): Message => ({
  id,
  conversationId: "c1",
  senderId: "u1",
  body,
  createdAt: new Date().toISOString()
});

const cache = (ids: string[][]): InfiniteData<MessagesPage> => ({
  pageParams: ids.map(() => null),
  pages: ids.map((page) => ({ messages: page.map((id) => message(id)), nextCursor: null, peerLastReadAt: null }))
});

describe("addMessageToCache", () => {
  it("prepends new messages to the newest page", () => {
    const next = addMessageToCache(cache([["b", "a"]]), message("c"));
    expect(next?.pages[0].messages.map((m) => m.id)).toEqual(["c", "b", "a"]);
  });

  it("ignores duplicates (HTTP response and realtime echo)", () => {
    const data = cache([["b"], ["a"]]);
    expect(addMessageToCache(data, message("a"))).toBe(data);
  });

  it("leaves an unloaded conversation untouched", () => {
    expect(addMessageToCache(undefined, message("x"))).toBeUndefined();
  });
});
