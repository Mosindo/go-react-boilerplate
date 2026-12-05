import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { chatApi, notificationsApi, photosApi, profileApi, safetyApi } from "../api/endpoints";
import type { ConversationsPage, Message, MessagesPage, MyProfile, Photo } from "../api/types";
import { queryKeys } from "./queryClient";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.myProfile, queryFn: profileApi.mine });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: Infinity });
}

/** Writes a fresh MyProfile returned by any profile mutation into the cache. */
export function useSetMyProfile() {
  const client = useQueryClient();
  return (profile: MyProfile) => client.setQueryData(queryKeys.myProfile, profile);
}

/** Photo endpoints return the photo list; merge it into the cached profile. */
export function useSetMyPhotos() {
  const client = useQueryClient();
  return (photos: Photo[]) =>
    client.setQueryData<MyProfile>(queryKeys.myProfile, (current) =>
      current
        ? {
            ...current,
            photos,
            onboarding: {
              ...current.onboarding,
              hasPhoto: photos.length > 0,
              complete: current.onboarding.hasProfile && current.onboarding.hasPreferences && photos.length > 0
            }
          }
        : current
    );
}

export function usePhotoMutations() {
  const setPhotos = useSetMyPhotos();
  return {
    upload: useMutation({ mutationFn: photosApi.upload, onSuccess: setPhotos }),
    replace: useMutation({
      mutationFn: (args: { photoId: string; image: Parameters<typeof photosApi.replace>[1] }) =>
        photosApi.replace(args.photoId, args.image),
      onSuccess: setPhotos
    }),
    remove: useMutation({ mutationFn: photosApi.remove, onSuccess: setPhotos }),
    reorder: useMutation({ mutationFn: photosApi.reorder, onSuccess: setPhotos })
  };
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: queryKeys.conversations,
    queryFn: ({ pageParam }) => chatApi.conversations(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last: ConversationsPage) => last.nextCursor ?? undefined
  });
}

export function useConversation(id: string) {
  return useQuery({ queryKey: queryKeys.conversation(id), queryFn: () => chatApi.conversation(id) });
}

export function useMessages(conversationId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: undefined as string | undefined,
    // Pages go back in time: the next page starts before the oldest message.
    getNextPageParam: (last: MessagesPage) => (last.hasMore ? last.messages[0]?.id : undefined),
    staleTime: 10_000
  });
}

export type MessagesCache = InfiniteData<MessagesPage, string | undefined>;

/** Inserts or replaces a message in the newest page (dedupe on id/clientMessageId). */
export function upsertMessage(cache: MessagesCache | undefined, message: Message): MessagesCache | undefined {
  if (!cache || cache.pages.length === 0) {
    return cache;
  }
  const pages = cache.pages.map((page, index) => {
    const filtered = page.messages.filter(
      (m) => m.id !== message.id && !(message.clientMessageId && m.clientMessageId === message.clientMessageId)
    );
    if (index !== 0) {
      return filtered.length === page.messages.length ? page : { ...page, messages: filtered };
    }
    const messages = [...filtered, message].sort((a, b) => a.createdAt.localeCompare(b.createdAt));
    return { ...page, messages };
  });
  return { ...cache, pages };
}

export function setOtherLastReadAt(cache: MessagesCache | undefined, readAt: string): MessagesCache | undefined {
  if (!cache || cache.pages.length === 0) {
    return cache;
  }
  const [first, ...rest] = cache.pages;
  return { ...cache, pages: [{ ...first, otherLastReadAt: readAt }, ...rest] };
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor ?? undefined
  });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
}

export function useUnreadCounts(): { messages: number; notifications: number } {
  const conversations = useConversations();
  const notifications = useNotifications();
  const messages =
    conversations.data?.pages.reduce(
      (sum, page) => sum + page.conversations.reduce((n, c) => n + (c.unreadCount > 0 ? 1 : 0), 0),
      0
    ) ?? 0;
  return { messages, notifications: notifications.data?.pages[0]?.unreadCount ?? 0 };
}
