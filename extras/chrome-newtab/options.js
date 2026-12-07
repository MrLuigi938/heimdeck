const input = document.getElementById('url');
const msg = document.getElementById('msg');

chrome.storage.sync.get({ url: '' }, ({ url }) => (input.value = url));

document.getElementById('form').addEventListener('submit', (e) => {
  e.preventDefault();
  let url = input.value.trim();
  if (!/^https?:\/\//i.test(url)) {
    msg.style.color = '#c0392b';
    msg.textContent = 'Die Adresse muss mit http:// oder https:// beginnen.';
    return;
  }
  chrome.storage.sync.set({ url }, () => {
    msg.style.color = '';
    msg.textContent = 'Gespeichert – öffne einen neuen Tab zum Ausprobieren.';
  });
});
