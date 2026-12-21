import { Configuration, DefaultApi } from "@fenlow/api-client";

export const api = new DefaultApi(new Configuration({
  basePath: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080",
  credentials: "include",
}));
