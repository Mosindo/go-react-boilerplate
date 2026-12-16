import type { Message, MessagesPage } from "../../../api/types";
import { queryClient, queryKeys } from "../../../state/queryClient";
import { applyReadReceipt, markMessageFailed, upsertMessage } from "../cache";

const base: Message = {
  id: "m1",
  matchId: "match-1",
  senderId: "alice",
  recipientId: "bob",
  body: "Salut",
  createdAt: "2026-12-16T10:00:00Z",
  readAt: null
};

function messages(): Message[] {
  const data = queryClient.getQueryData<{ pages: MessagesPage[] }>(queryKeys.messages("match-1"));
  return data?.pages.flatMap((p) => p.messages) ?? [];
}

describe("chat cache", () => {
  afterAll(() => queryClient.clear());

  beforeEach(() => {
    queryClient.setQueryData(queryKeys.messages("match-1"), { pages: [{ messages: [base], hasMore: false }], pageParams: [undefined] });
  });

  it("reconciles an optimistic message with the server copy (no duplicate)", () => {
    upsertMessage({ ...base, id: "tmp", clientId: "c1", body: "Hello", pending: true });
    expect(messages()).toHaveLength(2);
    upsertMessage({ ...base, id: "m2", clientId: "c1", body: "Hello" });
    upsertMessage({ ...base, id: "m2", clientId: "c1", body: "Hello" }); // realtime echo
    expect(messages()).toHaveLength(2);
    expect(messages()[0]).toMatchObject({ id: "m2", pending: false });
  });

  it("marks failed sends and applies read receipts", () => {
    upsertMessage({ ...base, id: "tmp", clientId: "c2", pending: true });
    markMessageFailed("match-1", "c2");
    expect(messages()[0].failed).toBe(true);

    applyReadReceipt({ matchId: "match-1", readerId: "bob", readAt: "2026-12-16T10:05:00Z", count: 1 });
    expect(messages().every((m) => m.readAt === "2026-12-16T10:05:00Z")).toBe(true);
  });
});
