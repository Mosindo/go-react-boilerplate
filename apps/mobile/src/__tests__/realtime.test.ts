import type { InfiniteData } from "@tanstack/react-query";
import type { Message, MessagesPage } from "../api/types";

jest.mock("expo-secure-store", () => ({
  getItemAsync: jest.fn(async () => null),
  setItemAsync: jest.fn(async () => undefined),
  deleteItemAsync: jest.fn(async () => undefined)
}));

// eslint-disable-next-line import/first
import { appendMessage } from "../state/realtime";

const msg = (id: string): Message => ({
  id,
  conversationId: "c1",
  senderUserId: "u1",
  content: `m${id}`,
  createdAt: new Date(2026, 0, 1, 12, Number(id)).toISOString()
});

describe("appendMessage", () => {
  const data: InfiniteData<MessagesPage, string | undefined> = {
    pages: [
      { messages: [msg("3"), msg("4")], hasMore: true },
      { messages: [msg("1"), msg("2")], hasMore: false }
    ],
    pageParams: [undefined, "3"]
  };

  it("appends to the newest page", () => {
    const next = appendMessage(data, msg("5"));
    expect(next?.pages[0].messages.map((m) => m.id)).toEqual(["3", "4", "5"]);
    expect(next?.pages[1]).toBe(data.pages[1]);
  });

  it("ignores duplicates delivered by both the HTTP response and the socket", () => {
    expect(appendMessage(data, msg("2"))).toBe(data);
  });

  it("leaves an unloaded conversation untouched", () => {
    expect(appendMessage(undefined, msg("9"))).toBeUndefined();
  });
});
