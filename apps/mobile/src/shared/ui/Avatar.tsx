import React from "react";
import type { Photo } from "../../api/types";
import { PhotoImage } from "./PhotoImage";

export type AvatarProps = {
  photo: Photo | null | undefined;
  name: string;
  size?: number;
};

export function Avatar({ photo, name, size = 52 }: AvatarProps) {
  return (
    <PhotoImage
      photo={photo}
      fallbackLabel={name}
      accessibilityLabel={`${name}'s photo`}
      style={{ width: size, height: size, borderRadius: size / 2 }}
    />
  );
}
