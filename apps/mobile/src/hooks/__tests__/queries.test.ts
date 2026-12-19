import { applyReadReceipt, insertMessage, type MessagesCache } from "../queries";
import type { Message } from "../../api/types";

const msg = (id: string, senderId: string, createdAt: string): Message => ({
  id,
  matchId: "m",
  senderId,
  body: id,
  createdAt,
  read: false
});

const cache = (): MessagesCache => ({
  pageParams: [undefined],
  pages: [
    {
      hasMore: false,
      peerLastReadAt: null,
      messages: [msg("2", "me", "2026-01-01T10:01:00Z"), msg("1", "me", "2026-01-01T10:00:00Z")]
    }
  ]
});

describe("message cache helpers", () => {
  it("prepends new messages once", () => {
    const next = insertMessage(cache(), msg("3", "peer", "2026-01-01T10:02:00Z"));
    expect(next?.pages[0].messages.map((m) => m.id)).toEqual(["3", "2", "1"]);
    const again = insertMessage(next, msg("3", "peer", "2026-01-01T10:02:00Z"));
    expect(again?.pages[0].messages).toHaveLength(3);
  });

  it("applies read receipts to own messages up to the read time", () => {
    const next = applyReadReceipt(cache(), "me", "2026-01-01T10:00:30Z");
    const read = next?.pages[0].messages.map((m) => [m.id, m.read]);
    expect(read).toEqual([
      ["2", false],
      ["1", true]
    ]);
  });
});
