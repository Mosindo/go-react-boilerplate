import { act, renderHook } from "@testing-library/react-native";
import type { Match } from "../api/types";
import { celebrateMatch, dismissCelebration, useCelebration } from "../state/celebration";

const match: Match = {
  id: "m1",
  conversationId: "c1",
  createdAt: "2026-01-01T00:00:00Z",
  peer: { userId: "u2", firstName: "Bruno", age: 30, photo: null },
  lastMessage: null,
  unreadCount: 0,
  peerLastReadAt: null
};

it("celebrates a match only once even if announced twice", () => {
  const { result } = renderHook(() => useCelebration());
  act(() => celebrateMatch(match));
  expect(result.current?.id).toBe("m1");
  act(() => dismissCelebration());
  act(() => celebrateMatch(match));
  expect(result.current).toBeNull();
});
