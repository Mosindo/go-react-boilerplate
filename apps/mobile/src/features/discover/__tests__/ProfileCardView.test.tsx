import React from "react";
import { fireEvent, render, screen } from "@testing-library/react-native";
import type { ProfileCard } from "../../../api/types";
import { ProfileCardView } from "../ProfileCardView";

jest.mock("../../../config", () => ({ API_BASE_URL: "http://api.test" }));

const profile: ProfileCard = {
  userId: "u1",
  firstName: "Camille",
  age: 29,
  gender: "woman",
  bio: "Bonjour",
  jobTitle: "Architecte",
  city: "",
  lookingFor: "serious",
  distanceKm: 1,
  interests: [
    { slug: "hiking", label: "Randonnée", category: "Plein air" },
    { slug: "coffee", label: "Café", category: "Gastronomie" }
  ],
  photos: [
    { id: "p1", url: "/media/photos/p1?exp=1&sig=a", position: 0 },
    { id: "p2", url: "/media/photos/p2?exp=1&sig=b", position: 1 }
  ],
  isDemo: true
};

describe("ProfileCardView", () => {
  it("shows the essentials without revealing a precise location", () => {
    const onOpen = jest.fn();
    render(<ProfileCardView profile={profile} onOpenDetails={onOpen} />);
    expect(screen.getByText("Camille, 29")).toBeTruthy();
    expect(screen.getByText("Architecte · À moins de 1 km")).toBeTruthy();
    expect(screen.getByText("Randonnée")).toBeTruthy();
    expect(screen.getByText("DÉMO")).toBeTruthy();

    fireEvent.press(screen.getByLabelText("Voir le profil complet de Camille"));
    expect(onOpen).toHaveBeenCalled();
  });

  it("browses photos with the tap zones", () => {
    render(<ProfileCardView profile={profile} />);
    const first = screen.getByLabelText("Photo de Camille");
    expect(first.props.source).toEqual({ uri: "http://api.test/media/photos/p1?exp=1&sig=a" });
    fireEvent.press(screen.getByLabelText("Photo suivante"));
    expect(screen.getByLabelText("Photo de Camille").props.source).toEqual({
      uri: "http://api.test/media/photos/p2?exp=1&sig=b"
    });
  });
});
