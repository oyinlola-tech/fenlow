import { fenlowFetch } from "./fenlow-fetch";
const api = `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1`;

export async function notificationRequest(path: string, body?: unknown) {
  const response = await fenlowFetch(api + path, {
    method: body === undefined ? "GET" : "POST",
    credentials: "include",
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) throw new Error("Notification request failed.");
  return response.status === 204 ? {} : response.json();
}

export async function enableBrowserPush(publicKey: string) {
  if (
    !publicKey ||
    !("serviceWorker" in navigator) ||
    !("PushManager" in window) ||
    !("Notification" in window)
  ) {
    throw new Error("Browser push is unavailable or not configured.");
  }
  const permission = await Notification.requestPermission();
  if (permission !== "granted") throw new Error("Notification permission was not granted.");
  const registration = await navigator.serviceWorker.register("/fenlow-push-sw.js");
  await navigator.serviceWorker.ready;
  const bytes = Uint8Array.from(atob(publicKey.replace(/-/g, "+").replace(/_/g, "/")), (c) =>
    c.charCodeAt(0),
  );
  const subscription =
    (await registration.pushManager.getSubscription()) ??
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: bytes,
    }));
  await notificationRequest("/push-subscriptions", subscription.toJSON());
}

export async function removeBrowserPush() {
  if (!("serviceWorker" in navigator)) return;
  const registration = await navigator.serviceWorker.getRegistration("/fenlow-push-sw.js");
  const subscription = await registration?.pushManager.getSubscription();
  if (!subscription) return;
  await notificationRequest("/push-subscriptions/remove", { endpoint: subscription.endpoint });
  await subscription.unsubscribe();
}
