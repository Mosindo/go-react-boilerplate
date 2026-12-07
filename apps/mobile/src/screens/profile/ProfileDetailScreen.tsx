import React, { useState } from "react";
import { ScrollView } from "react-native";
import { errorMessage } from "../../lib/errors";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useProfileCard } from "../../state/queries";
import { useTheme } from "../../theme/ThemeProvider";
import { ErrorState, Header, IconButton, Loading, Screen, Sheet } from "../../ui";
import { ProfileView } from "../../components/ProfileView";

export function ProfileDetailScreen({ navigation, route }: RootScreenProps<"ProfileDetail">) {
  const { userId } = route.params;
  const { user } = useAuth();
  const { spacing } = useTheme();
  const query = useProfileCard(userId);
  const [menu, setMenu] = useState(false);
  const isMe = user?.id === userId;

  return (
    <Screen padded={false} edges={["top", "bottom"]}>
      <ScrollView contentContainerStyle={{ paddingHorizontal: spacing.lg, paddingBottom: spacing.xxl }}>
        <Header
          title={isMe ? "Aperçu de mon profil" : undefined}
          onBack={navigation.goBack}
          right={
            !isMe && query.data ? (
              <IconButton icon="ellipsis-horizontal" label="Options" tone="plain" onPress={() => setMenu(true)} />
            ) : undefined
          }
        />
        {query.isLoading ? <Loading /> : null}
        {query.isError ? <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} /> : null}
        {query.data ? <ProfileView profile={query.data} /> : null}
      </ScrollView>
      {query.data ? (
        <Sheet
          visible={menu}
          title={query.data.firstName}
          onClose={() => setMenu(false)}
          options={[
            {
              label: "Signaler",
              icon: "flag-outline",
              danger: true,
              onPress: () => navigation.navigate("Report", { userId, firstName: query.data.firstName })
            }
          ]}
        />
      ) : null}
    </Screen>
  );
}
