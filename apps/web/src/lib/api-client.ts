import { Configuration, DefaultApi } from "@fenlow/api-client";
import { fenlowFetch } from "./fenlow-fetch";

export const api = new DefaultApi(
  new Configuration({
    basePath: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080",
    credentials: "include",
    fetchApi: fenlowFetch,
  }),
);
