import type { InfiniteData } from "@tanstack/react-query";
import type { Conversation, Message, MessagesPage, Page } from "../api/types";
import { bumpConversation, clearUnread, insertMessage, receiveMessage, removeMessage, setPeerRead } from "../hooks/queries";

const msg = (id: string, conversationId = "c1", senderId = "peer"): Message => ({
  id,
  conversationId,
  senderId,
  body: id,
  createdAt: "2026-06-15T10:00:00Z"
});

const messages = (...pages: Message[][]): InfiniteData<MessagesPage, string | null> => ({
  pages: pages.map((m) => ({ messages: m, nextCursor: null, peerLastReadAt: null })),
  pageParams: pages.map(() => null)
});

const conversation = (id: string, unreadCount = 0): Conversation => ({
  id,
  matchId: `m-${id}`,
  matchedAt: "2026-06-01T10:00:00Z",
  peer: { userId: `u-${id}`, firstName: id, photoUrl: null, isDemo: false },
  lastMessage: null,
  unreadCount,
  peerLastReadAt: null,
  lastActivityAt: "2026-06-01T10:00:00Z"
});

const conversations = (...items: Conversation[]): InfiniteData<Page<Conversation>, string | null> => ({
  pages: [{ items, nextCursor: null }],
  pageParams: [null]
});

describe("message cache", () => {
  it("prepends new messages without duplicates and replaces optimistic ones", () => {
    let data = insertMessage(messages([msg("m1")]), msg("pending-1", "c1", "me"));
    data = insertMessage(data, msg("m2", "c1", "me"), "pending-1");
    data = insertMessage(data, msg("m2", "c1", "me"));
    expect(data?.pages[0].messages.map((m) => m.id)).toEqual(["m2", "m1"]);
  });

  it("keeps a message in its place when a retry returns it again", () => {
    const data = insertMessage(
      messages([msg("pending-1", "c1", "me"), msg("m3"), msg("m2", "c1", "me")]),
      msg("m2", "c1", "me"),
      "pending-1"
    );
    expect(data?.pages[0].messages.map((m) => m.id)).toEqual(["m3", "m2"]);
  });

  it("replaces one optimistic copy when my own message arrives in realtime first", () => {
    const pending = (id: string) => ({ ...msg(id, "c1", "me"), body: "ok", pending: true });
    let data = receiveMessage(messages([pending("pending-2"), pending("pending-1"), msg("m1")]), { ...msg("m2", "c1", "me"), body: "ok" });
    expect(data?.pages[0].messages.map((m) => m.id)).toEqual(["m2", "pending-2", "m1"]);
    data = insertMessage(data, { ...msg("m2", "c1", "me"), body: "ok" }, "pending-1");
    expect(data?.pages[0].messages.map((m) => m.id)).toEqual(["m2", "pending-2", "m1"]);
  });

  it("removes failed optimistic messages", () => {
    expect(removeMessage(messages([msg("a"), msg("b")]), "a")?.pages[0].messages.map((m) => m.id)).toEqual(["b"]);
  });

  it("stores the peer read receipt on the newest page", () => {
    expect(setPeerRead(messages([msg("a")], [msg("b")]), "2026-06-15T10:01:00Z")?.pages[0].peerLastReadAt).toBe("2026-06-15T10:01:00Z");
  });

  it("ignores caches that are not loaded", () => {
    expect(insertMessage(undefined, msg("a"))).toBeUndefined();
  });
});

describe("conversation cache", () => {
  it("moves the conversation to the top and counts unread incoming messages", () => {
    const data = bumpConversation(conversations(conversation("c0"), conversation("c1", 1)), msg("m", "c1", "peer"), "me", null);
    expect(data?.pages[0].items.map((c) => c.id)).toEqual(["c1", "c0"]);
    expect(data?.pages[0].items[0].unreadCount).toBe(2);
    expect(data?.pages[0].items[0].lastMessage?.id).toBe("m");
  });

  it("does not count messages of the open conversation or sent by me", () => {
    const open = bumpConversation(conversations(conversation("c1", 0)), msg("m", "c1", "peer"), "me", "c1");
    expect(open?.pages[0].items[0].unreadCount).toBe(0);
    const mine = bumpConversation(conversations(conversation("c1", 3)), msg("m", "c1", "me"), "me", null);
    expect(mine?.pages[0].items[0].unreadCount).toBe(0);
  });

  it("asks for a refetch when the conversation is unknown", () => {
    expect(bumpConversation(conversations(conversation("c0")), msg("m", "new"), "me", null)).toBeUndefined();
  });

  it("clears the unread counter", () => {
    expect(clearUnread(conversations(conversation("c1", 4)), "c1")?.pages[0].items[0].unreadCount).toBe(0);
  });
});
