self.addEventListener("push", (event) => {
  event.waitUntil(self.registration.showNotification("Fenlow", {
    body: "You have an unread workspace message.",
    tag: "fenlow-messages",
    icon: "/icon.svg",
    data: { path: "/workspace" },
  }));
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil((async () => {
    const windows = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
    const workspace = windows.find((client) => new URL(client.url).origin === self.location.origin);
    if (workspace) {
      await workspace.navigate("/workspace");
      return workspace.focus();
    }
    return self.clients.openWindow("/workspace");
  })());
});
