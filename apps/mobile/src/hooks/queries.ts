import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type InfiniteData,
  type QueryClient
} from "@tanstack/react-query";
import { chatApi, discoveryApi, notificationsApi, photosApi, profileApi, safetyApi } from "../api/endpoints";
import type {
  Conversation,
  ConversationsPage,
  Message,
  MessagesPage,
  MyProfileResponse,
  NotificationsPage,
  ProfileInput
} from "../api/types";

export const keys = {
  myProfile: ["profile", "me"] as const,
  photos: ["photos"] as const,
  interests: ["interests"] as const,
  deck: ["discovery"] as const,
  profile: (userId: string) => ["profile", userId] as const,
  conversations: ["conversations"] as const,
  conversation: (id: string) => ["conversation", id] as const,
  messages: (id: string) => ["messages", id] as const,
  notifications: ["notifications"] as const,
  blocked: ["blocked"] as const
};

export function useMyProfile() {
  return useQuery({ queryKey: keys.myProfile, queryFn: profileApi.mine, staleTime: 60_000 });
}

export function useSaveProfile() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: ProfileInput) => profileApi.save(input),
    onSuccess: (data: MyProfileResponse) => {
      client.setQueryData(keys.myProfile, data);
      void client.invalidateQueries({ queryKey: keys.deck });
    }
  });
}

export function useInterests() {
  return useQuery({
    queryKey: keys.interests,
    queryFn: async () => (await profileApi.interests()).interests,
    staleTime: Infinity
  });
}

export function usePhotos() {
  return useQuery({ queryKey: keys.photos, queryFn: async () => (await photosApi.list()).photos });
}

export function useProfileView(userId: string) {
  return useQuery({ queryKey: keys.profile(userId), queryFn: () => profileApi.view(userId), retry: false });
}

export function useDeck(enabled: boolean) {
  return useQuery({
    queryKey: keys.deck,
    queryFn: async () => (await discoveryApi.deck(15)).profiles,
    enabled,
    staleTime: Infinity,
    retry: false
  });
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: keys.conversations,
    queryFn: ({ pageParam }) => chatApi.list(pageParam, 20),
    initialPageParam: 0,
    getNextPageParam: (last: ConversationsPage, pages) =>
      last.hasMore ? pages.reduce((n, p) => n + p.conversations.length, 0) : undefined
  });
}

export function useConversation(conversationId: string) {
  return useQuery({ queryKey: keys.conversation(conversationId), queryFn: () => chatApi.get(conversationId), retry: false });
}

export function useMessages(conversationId: string) {
  return useInfiniteQuery({
    queryKey: keys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam || undefined, 30),
    initialPageParam: "",
    getNextPageParam: (last: MessagesPage) =>
      last.hasMore && last.messages.length > 0 ? last.messages[last.messages.length - 1].id : undefined,
    retry: false
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: keys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam, 20),
    initialPageParam: 0,
    getNextPageParam: (last: NotificationsPage, pages) =>
      last.hasMore ? pages.reduce((n, p) => n + p.notifications.length, 0) : undefined
  });
}

export function useBlocked() {
  return useQuery({ queryKey: keys.blocked, queryFn: async () => (await safetyApi.blocked()).blocked });
}

/* ---------- cache helpers used by realtime events and mutations ---------- */

export function insertMessage(client: QueryClient, message: Message): void {
  client.setQueryData<InfiniteData<MessagesPage>>(keys.messages(message.conversationId), (data) => {
    if (!data || data.pages.length === 0) {
      return data;
    }
    if (data.pages.some((page) => page.messages.some((m) => m.id === message.id))) {
      return data;
    }
    const [first, ...rest] = data.pages;
    return { ...data, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
  });
}

export function setOtherLastReadAt(client: QueryClient, conversationId: string, readAt: string): void {
  client.setQueryData<InfiniteData<MessagesPage>>(keys.messages(conversationId), (data) =>
    data ? { ...data, pages: data.pages.map((page) => ({ ...page, otherLastReadAt: readAt })) } : data
  );
}

export function patchConversation(
  client: QueryClient,
  conversationId: string,
  patch: (conversation: Conversation) => Conversation
): void {
  client.setQueryData<InfiniteData<ConversationsPage>>(keys.conversations, (data) =>
    data
      ? {
          ...data,
          pages: data.pages.map((page) => ({
            ...page,
            conversations: page.conversations.map((c) => (c.id === conversationId ? patch(c) : c))
          }))
        }
      : data
  );
}

export function removeConversationByMatch(client: QueryClient, matchId: string): string | null {
  let removed: string | null = null;
  client.setQueryData<InfiniteData<ConversationsPage>>(keys.conversations, (data) =>
    data
      ? {
          ...data,
          pages: data.pages.map((page) => ({
            ...page,
            conversations: page.conversations.filter((c) => {
              if (c.matchId === matchId) {
                removed = c.id;
                return false;
              }
              return true;
            })
          }))
        }
      : data
  );
  return removed;
}

export function unreadConversations(data: InfiniteData<ConversationsPage> | undefined): number {
  if (!data) {
    return 0;
  }
  return data.pages.reduce((n, page) => n + page.conversations.filter((c) => c.unreadCount > 0).length, 0);
}
