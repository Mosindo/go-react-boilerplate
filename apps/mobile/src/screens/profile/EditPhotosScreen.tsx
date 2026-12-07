import React from "react";
import { View } from "react-native";
import type { Photo, MyProfile } from "../../api/types";
import { PhotoGrid } from "../../components/PhotoGrid";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient } from "../../state/AuthProvider";
import { keys, useMyProfile } from "../../state/queries";
import { Banner, Header, Loading, Screen, Text } from "../../ui";

export function EditPhotosScreen({ navigation }: RootScreenProps<"EditPhotos">) {
  const profile = useMyProfile();
  const photos = profile.data?.photos ?? [];

  const update = (next: Photo[]) => {
    queryClient.setQueryData<MyProfile | null>(keys.profile, (p) => (p ? { ...p, photos: next, isComplete: next.length > 0 } : p));
  };

  return (
    <Screen scroll>
      <Header onBack={navigation.goBack} title="Mes photos" />
      {profile.isLoading ? (
        <Loading />
      ) : (
        <View style={{ gap: 16 }}>
          <Text tone="muted">
            Touchez une photo pour la déplacer, la remplacer ou la supprimer. La première est votre photo principale.
          </Text>
          {photos.length === 0 ? <Banner message="Sans photo, votre profil n'apparaît pas dans la découverte." /> : null}
          <PhotoGrid photos={photos} onChange={update} />
        </View>
      )}
    </Screen>
  );
}
