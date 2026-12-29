self.addEventListener("install", event => event.waitUntil(self.skipWaiting()));

self.addEventListener("push", event => {
  let body = event.data ? event.data.text() : "画面を確認してください。";
  let stopEvent = null, custom = false;
  try {
    const message = JSON.parse(body);
    if (typeof message.body === "string") {body = message.body;custom=true;}
    if (/^[a-f0-9]{32}$/.test(message.stopEvent)) stopEvent = message.stopEvent;
  } catch {
    // Existing test notifications are plain text.
  }
  if (!custom && new URL(self.location.href).searchParams.get('lang') === 'en') {
    body = body === 'テスト通知です。' ? 'Test notification.' : 'The screen has stopped moving. Check the stream.';
  }
  event.waitUntil(self.registration.showNotification("Tailtomy Browser", {
    body, icon:"/play/tailtomy-192.png", tag:"Tailtomy Browser", data:{stopEvent}
  }));
});

async function showStream(stopEvent) {
  const url = new URL("/play/?view=stream", self.registration.scope);
  const intent = {id: crypto.randomUUID(), stopEvent, openedAt: Date.now()};
  if (stopEvent) url.searchParams.set("stop", stopEvent);
  url.searchParams.set("notice", intent.id);

  try {
    const pending = await caches.open("remote-browser-notification-intent");
    await pending.put("/play/notification-intent", new Response(JSON.stringify(intent)));
  } catch {
    // The URL and message still support clients without Cache Storage.
  }

  const windows = await clients.matchAll({type:"window", includeUncontrolled:true});
  for (const client of windows) {
    const current = new URL(client.url);
    if (current.origin !== url.origin || !["/play", "/play/"].includes(current.pathname)) continue;
    try {
      await client.focus();
      client.postMessage({type:"show-stream", intent});
      return;
    } catch {
      // Try another existing client before opening the app.
    }
  }
  await clients.openWindow(url.href);
}

self.addEventListener("notificationclick", event => {
  event.notification.close();
  event.waitUntil(showStream(event.notification.data?.stopEvent));
});
