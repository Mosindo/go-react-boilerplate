import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { chatApi, discoveryApi, notificationsApi, profileApi, safetyApi } from "../api/endpoints";
import type { Conversation, Message, MessagesPage, OwnProfile, Page } from "../api/types";
import { emitDeckEvent } from "../screens/discover/deckEvents";
import { keys } from "./queryClient";

export function useOwnProfile() {
  return useQuery({ queryKey: keys.profile, queryFn: profileApi.getOwn });
}

/** Writes a fresh OwnProfile returned by a mutation into the cache and renews the deck, which depends on it. */
export function useSetProfile() {
  const client = useQueryClient();
  return (profile: OwnProfile) => {
    client.setQueryData(keys.profile, profile);
    emitDeckEvent({ type: "stale" });
  };
}

export function useInterests() {
  return useQuery({ queryKey: keys.interests, queryFn: profileApi.interests, staleTime: 60 * 60_000 });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: keys.publicProfile(userId), queryFn: () => profileApi.getPublic(userId) });
}

export function useLikes() {
  return useInfiniteQuery({
    queryKey: keys.likes,
    queryFn: ({ pageParam }) => discoveryApi.likes(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: keys.conversations,
    queryFn: ({ pageParam }) => chatApi.conversations(pageParam),
    initialPageParam: null as string | null,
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
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: keys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useUnreadNotifications() {
  return useQuery({ queryKey: keys.unread, queryFn: notificationsApi.unreadCount, refetchInterval: 60_000 });
}

export function useBlocks() {
  return useQuery({ queryKey: keys.blocks, queryFn: safetyApi.blocks });
}

export function useEndedMatches() {
  // Always checked on opening: the other person may have just left.
  return useQuery({ queryKey: keys.endedMatches, queryFn: safetyApi.endedMatches, staleTime: 0 });
}

/** Total unread messages across loaded conversations (tab badge). */
export function useUnreadMessages(): number {
  const { data } = useConversations();
  return (data?.pages ?? []).reduce((sum, page) => sum + page.items.reduce((s, c) => s + c.unreadCount, 0), 0);
}

// --- Cache helpers used by realtime events and optimistic updates ---------

type MessagesData = InfiniteData<MessagesPage, string | null>;
type ConversationsData = InfiniteData<Page<Conversation>, string | null>;

/**
 * Inserts a message at the top of the first page (newest first). A message
 * already listed is updated in place: a retry may return an older one.
 */
export function insertMessage(data: MessagesData | undefined, message: Message, replaceId?: string): MessagesData | undefined {
  if (!data) {
    return data;
  }
  const known = data.pages.some((page) => page.messages.some((m) => m.id === message.id));
  const pages = data.pages.map((page) => ({
    ...page,
    messages: page.messages.filter((m) => m.id !== replaceId).map((m) => (m.id === message.id ? message : m))
  }));
  if (known) {
    return { ...data, pages };
  }
  pages[0] = { ...pages[0], messages: [message, ...pages[0].messages] };
  return { ...data, pages };
}

/**
 * Inserts a message received in realtime. The sender also gets their own
 * message this way, often before the HTTP response: it then takes the place of
 * the oldest identical optimistic copy instead of showing twice.
 */
export function receiveMessage(data: MessagesData | undefined, message: Message): MessagesData | undefined {
  const pending = data?.pages[0]?.messages.filter((m) => m.pending && m.senderId === message.senderId && m.body === message.body);
  return insertMessage(data, message, pending?.at(-1)?.id);
}

export function removeMessage(data: MessagesData | undefined, id: string): MessagesData | undefined {
  if (!data) {
    return data;
  }
  return { ...data, pages: data.pages.map((page) => ({ ...page, messages: page.messages.filter((m) => m.id !== id) })) };
}

export function setPeerRead(data: MessagesData | undefined, readAt: string): MessagesData | undefined {
  if (!data) {
    return data;
  }
  return { ...data, pages: data.pages.map((page, i) => (i === 0 ? { ...page, peerLastReadAt: readAt } : page)) };
}

/** Moves a conversation to the top with its new last message. */
export function bumpConversation(
  data: ConversationsData | undefined,
  message: Message,
  currentUserId: string,
  activeConversationId: string | null
): ConversationsData | undefined {
  if (!data) {
    return data;
  }
  let found: Conversation | undefined;
  const pages = data.pages.map((page) => ({
    ...page,
    items: page.items.filter((c) => {
      if (c.id === message.conversationId) {
        found = c;
        return false;
      }
      return true;
    })
  }));
  if (!found) {
    return undefined; // unknown conversation: caller refetches
  }
  const incoming = message.senderId !== currentUserId && activeConversationId !== message.conversationId;
  const updated: Conversation = {
    ...found,
    lastMessage: message,
    lastActivityAt: message.createdAt,
    unreadCount: incoming ? found.unreadCount + 1 : 0
  };
  pages[0] = { ...pages[0], items: [updated, ...pages[0].items] };
  return { ...data, pages };
}

export function clearUnread(data: ConversationsData | undefined, conversationId: string): ConversationsData | undefined {
  if (!data) {
    return data;
  }
  return {
    ...data,
    pages: data.pages.map((page) => ({
      ...page,
      items: page.items.map((c) => (c.id === conversationId ? { ...c, unreadCount: 0 } : c))
    }))
  };
}

export function useMarkNotificationRead() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: notificationsApi.markRead,
    onSettled: () => {
      void client.invalidateQueries({ queryKey: keys.notifications });
    }
  });
}
