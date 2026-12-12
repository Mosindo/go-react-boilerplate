import type { Gender, ReportReason } from "../../api/types";

export const genderLabels: Record<Gender, string> = {
  woman: "Woman",
  man: "Man",
  nonbinary: "Non-binary"
};

export const interestedInLabels: Record<Gender, string> = {
  woman: "Women",
  man: "Men",
  nonbinary: "Non-binary people"
};

export const reportReasonLabels: Record<ReportReason, string> = {
  fake_profile: "Fake profile or scam",
  inappropriate_content: "Inappropriate photos or content",
  harassment: "Harassment or threats",
  spam: "Spam or advertising",
  underage: "Appears to be under 18",
  other: "Something else"
};
