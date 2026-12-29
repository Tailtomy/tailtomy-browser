'use strict';
// No content scripts, history, or page events. Only respond to a local request.
function webAddress(raw) {
  if (typeof raw !== 'string' || !/^https?:\/\/[^/?#]/i.test(raw) || /[\x00-\x20\x7f\\]/.test(raw)) return null;
  try {
    const u = new URL(raw);
    return !u.username && !u.password && u.href.length <= 4096 ? u.href : null;
  } catch { return null; }
}
// Sanitize before sending anything across the native messaging boundary.
function displayAddress(raw) {
  const u = new URL(raw);
  if (!['http:', 'https:'].includes(u.protocol)) return '';
  return u.hostname;
}
let port;
function connect() {
  if (port) return;
  const channel = chrome.runtime.connectNative('jp.remote_browser.tabs');
  port = channel;
  channel.onDisconnect.addListener(() => {
    void chrome.runtime.lastError;
    port = null;
    setTimeout(connect, 3000);
  });
  channel.onMessage.addListener(async message => {
    const reading = message === 'current' || message === 'location';
    let reply = reading ? '' : false;
    try {
      const [tab] = await chrome.tabs.query({active:true,lastFocusedWindow:true});
      if (tab && !tab.incognito && Number.isInteger(tab.id) && tab.id >= 0) {
        if (message === 'location') {
          reply = displayAddress(tab.url);
        } else if (reading) {
          reply = webAddress(tab.url) || '';
        } else if (message === 'reload') {
          await chrome.tabs.reload(tab.id);
          reply = true;
        } else if (message === 'back' || message === 'forward') {
          if (message === 'back') await chrome.tabs.goBack(tab.id);
          else await chrome.tabs.goForward(tab.id);
          reply = true;
        } else if (message?.open) {
          const url = webAddress(message.open);
          if (!url) throw Error('Invalid web address');
          const updated = await chrome.tabs.update(tab.id, {url});
          reply = updated?.id === tab.id;
        }
      }
    } catch {}
    if (channel === port) channel.postMessage(reply);
  });
}
chrome.runtime.onInstalled.addListener(connect);
chrome.runtime.onStartup.addListener(connect);
connect();
