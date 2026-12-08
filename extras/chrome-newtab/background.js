// The Heimdeck icon in the toolbar opens the dashboard; right after
// installing, the setup page opens once.
chrome.action.onClicked.addListener(() => {
  chrome.storage.sync.get({ url: '' }, ({ url }) => {
    if (url) chrome.tabs.create({ url });
    else chrome.runtime.openOptionsPage();
  });
});

chrome.runtime.onInstalled.addListener(({ reason }) => {
  if (reason === 'install') chrome.runtime.openOptionsPage();
});
