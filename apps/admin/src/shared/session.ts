import type { StaffPrincipal } from "@fenlow/admin-api-client";

export type StaffSession = {
  token: string;
  principal: StaffPrincipal;
};
