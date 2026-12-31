self.addEventListener("install", event => event.waitUntil(self.skipWaiting()));

self.addEventListener("push", event => {
  let body = event.data ? event.data.text() : "画面を確認してください。";
  let screen="main",stopEvent = null, custom = false;
  try {
    const message = JSON.parse(body);
    if (/^[a-f0-9]{16}$/.test(message.screen)) screen=message.screen;
    if (message.screen) body="画面の動きが止まりました。状況を確認してください。";
    if (typeof message.body === "string") {body = message.body;custom=!message.test;}
    if (/^[a-f0-9]{32}$/.test(message.stopEvent)) stopEvent = message.stopEvent;
  } catch {
    // Existing test notifications are plain text.
  }
  if (!custom && new URL(self.location.href).searchParams.get('lang') === 'en') {
    body = body === 'テスト通知です。' ? 'Test notification.' : 'The screen has stopped moving. Check the stream.';
  }
  event.waitUntil(self.registration.showNotification("Tailtomy Browser", {
    body, icon:"/play/tailtomy-192.png", tag:"Tailtomy Browser-"+screen, data:{stopEvent,screen}
  }));
});

async function showStream(stopEvent,screen="main") {
  const url = new URL((screen==="main"?"/play/":"/play/p/"+screen+"/")+"?view=stream", self.registration.scope);
  const intent = {id: crypto.randomUUID(), stopEvent, screen, openedAt: Date.now()};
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
    if (current.origin !== url.origin || current.pathname !== url.pathname) continue;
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
  event.waitUntil(showStream(event.notification.data?.stopEvent,event.notification.data?.screen));
});
