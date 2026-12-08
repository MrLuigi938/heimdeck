// Chrome keeps the cursor in the address bar for its new tab page, whatever
// that page does. A tab that an extension opens itself gets the page focused
// instead – so this page opens Heimdeck as a new tab in its own place and
// closes itself. Heimdeck then puts the cursor in its search.
chrome.storage.sync.get({ url: '' }, ({ url }) => {
  if (!url) {
    location.replace('options.html?first=1');
    return;
  }
  chrome.tabs.getCurrent((tab) => {
    if (!tab) {
      location.replace(url);
      return;
    }
    chrome.tabs.create({ url, index: tab.index, windowId: tab.windowId, active: true }, () => chrome.tabs.remove(tab.id));
  });
});
