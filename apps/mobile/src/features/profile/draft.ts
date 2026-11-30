import type { Gender, MyProfile, ProfileInput } from "../../api/types";

export type ProfileDraft = {
  firstName: string;
  day: string;
  month: string;
  year: string;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  discoverable: boolean;
  showDistance: boolean;
};

export const emptyDraft: ProfileDraft = {
  firstName: "",
  day: "",
  month: "",
  year: "",
  gender: null,
  bio: "",
  jobTitle: "",
  city: "",
  interestIds: [],
  interestedIn: [],
  ageMin: 18,
  ageMax: 45,
  maxDistanceKm: 50,
  discoverable: true,
  showDistance: true
};

export function draftFromProfile(p: MyProfile): ProfileDraft {
  const [year, month, day] = p.birthdate.split("-");
  return {
    firstName: p.firstName,
    day: String(Number(day)),
    month: String(Number(month)),
    year,
    gender: p.gender,
    bio: p.bio,
    jobTitle: p.jobTitle,
    city: p.city,
    interestIds: p.interests.map((i) => i.id),
    interestedIn: p.preferences.interestedIn,
    ageMin: p.preferences.ageMin,
    ageMax: p.preferences.ageMax,
    maxDistanceKm: p.preferences.maxDistanceKm,
    discoverable: p.settings.discoverable,
    showDistance: p.settings.showDistance
  };
}

export function draftToInput(d: ProfileDraft, birthdate: string): ProfileInput {
  return {
    firstName: d.firstName.trim(),
    birthdate,
    gender: d.gender ?? "woman",
    bio: d.bio.trim(),
    jobTitle: d.jobTitle.trim(),
    city: d.city.trim(),
    interestIds: d.interestIds,
    preferences: {
      interestedIn: d.interestedIn,
      ageMin: d.ageMin,
      ageMax: d.ageMax,
      maxDistanceKm: d.maxDistanceKm
    },
    settings: { discoverable: d.discoverable, showDistance: d.showDistance }
  };
}
