import { staffFetch } from "./fenlow-fetch";
import { Configuration, DefaultApi } from "@fenlow/admin-api-client";

export function createStaffApi(token?: string) {
  const basePath = import.meta.env.VITE_FENLOW_API_URL as string | undefined;
  if (!basePath)
    throw new Error(
      "Configure VITE_FENLOW_API_URL before building Fenlow Admin.",
    );
  return new DefaultApi(
    new Configuration({
      basePath,
      credentials: "omit",
      accessToken: () => token ?? "",
      fetchApi: async (url, options) => {
        const response = await staffFetch(url, options);
        if (response.status === 401 && token)
          window.dispatchEvent(new Event("fenlow-staff-expired"));
        return response;
      },
    }),
  );
}
