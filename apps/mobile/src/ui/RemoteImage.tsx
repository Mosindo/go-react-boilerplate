import { Image, type ImageProps } from "expo-image";
import React from "react";
import { absoluteUrl } from "../config";
import { useTheme } from "../theme";

type RemoteImageProps = Omit<ImageProps, "source"> & {
  /** Relative API path or absolute URL. */
  uri: string | null | undefined;
  /** Stable key (photo id) so cached images survive signed-URL rotation. */
  cacheKey?: string;
};

export function RemoteImage({ uri, cacheKey, style, ...props }: RemoteImageProps) {
  const { colors } = useTheme();
  return (
    <Image
      source={uri ? { uri: absoluteUrl(uri), cacheKey } : undefined}
      cachePolicy="memory-disk"
      transition={180}
      contentFit="cover"
      style={[{ backgroundColor: colors.surfaceAlt }, style]}
      {...props}
    />
  );
}

/** Extracts the photo id from a signed media URL to use as cache key. */
export function photoCacheKey(url: string | null | undefined): string | undefined {
  const match = url?.match(/\/media\/photos\/([0-9a-f-]{36})/);
  return match?.[1];
}
