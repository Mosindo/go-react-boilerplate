import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { chatApi, discoveryApi, notificationsApi, profileApi, safetyApi } from "../api/lueur";
import type { Conversation, Message, MessagesPage } from "../api/types";
import { keys } from "./queryClient";

export function useMyProfile(enabled = true) {
  return useQuery({ queryKey: keys.profile, queryFn: profileApi.mine, enabled });
}

export function useInterests() {
  return useQuery({ queryKey: keys.interests, queryFn: profileApi.interests, staleTime: Infinity });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: keys.publicProfile(userId), queryFn: () => profileApi.publicProfile(userId) });
}

export function useDiscovery() {
  return useQuery({ queryKey: keys.discovery, queryFn: () => discoveryApi.feed(10), staleTime: 60_000 });
}

export function useReceivedLikes() {
  return useInfiniteQuery({
    queryKey: keys.likes,
    queryFn: ({ pageParam }) => discoveryApi.receivedLikes(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: keys.conversations,
    queryFn: ({ pageParam }) => chatApi.conversations(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useConversation(id: string) {
  return useQuery({ queryKey: keys.conversation(id), queryFn: () => chatApi.conversation(id) });
}

export function useMessages(conversationId: string) {
  return useInfiniteQuery({
    queryKey: keys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: keys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useBadges(enabled = true) {
  return useQuery({ queryKey: keys.badges, queryFn: notificationsApi.badges, enabled, refetchInterval: 60_000 });
}

export function useBlocks() {
  return useQuery({ queryKey: keys.blocks, queryFn: safetyApi.blocks });
}

type MessagesData = InfiniteData<MessagesPage, string | undefined>;

/** Inserts a message at the top of the newest page if it is not already there. */
export function addMessageToCache(data: MessagesData | undefined, message: Message): MessagesData | undefined {
  if (!data) return data;
  if (data.pages.some((p) => p.messages.some((m) => m.id === message.id))) return data;
  const [first, ...rest] = data.pages;
  return { ...data, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
}

export function useSendMessage(conversationId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: string) => chatApi.send(conversationId, body),
    onSuccess: (message) => {
      qc.setQueryData<MessagesData>(keys.messages(conversationId), (data) => addMessageToCache(data, message));
      void qc.invalidateQueries({ queryKey: keys.conversations });
    }
  });
}

export function flattenConversations(pages: { conversations: Conversation[] }[] | undefined): Conversation[] {
  return pages?.flatMap((p) => p.conversations) ?? [];
}
