import React from "react";
import { PhotoManager } from "../features/profile/PhotoManager";
import { useMyProfile } from "../hooks/queries";
import { FormScreen } from "../shared/layout";
import { Loader, Notice, Text } from "../shared/ui";

export default function EditPhotosScreen() {
  const me = useMyProfile();
  if (!me.data) {
    return <Loader fullScreen />;
  }
  return (
    <FormScreen testID="edit-photos-screen">
      <Text tone="muted">Votre première photo est celle que les autres membres voient en premier.</Text>
      <PhotoManager photos={me.data.photos} />
      {me.data.photos.length === 0 ? (
        <Notice description="Sans photo, votre profil n'apparaît plus dans la découverte." title="Ajoutez au moins une photo" tone="warning" />
      ) : null}
    </FormScreen>
  );
}
