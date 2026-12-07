# Heimdeck als neuer Tab (Chrome, Edge)

Chrome setzt den Cursor bei einem neuen Tab immer in die Adressleiste – auch
wenn Heimdeck als Seite für neue Tabs eingestellt ist. Diese kleine
Erweiterung öffnet Heimdeck so, dass der Cursor in der Suche von Heimdeck
landet und du sofort lostippen kannst.

Sie speichert nur die Adresse deines Heimdeck (in Chrome selbst) und schickt
nichts irgendwohin.

## Einrichten

1. Diesen Ordner (`extras/chrome-newtab`) auf den Rechner kopieren.
2. In Chrome `chrome://extensions` öffnen (Edge: `edge://extensions`) und oben
   rechts den **Entwicklermodus** einschalten.
3. **Entpackte Erweiterung laden** und den Ordner wählen.
4. Es öffnet sich die Einstellungsseite: die Adresse deines Heimdeck eintragen,
   z. B. `http://192.168.178.20:3000`, und speichern.

Beim ersten neuen Tab fragt Chrome, ob die Seite für neue Tabs so bleiben soll –
mit **Änderungen beibehalten** bestätigen.

Die Adresse lässt sich später über das Puzzle-Symbol → Heimdeck als neuer Tab →
Optionen ändern.

## Wie es funktioniert

Eine Seite für neue Tabs bekommt in Chrome nie den Cursor. Ein Tab, den eine
Erweiterung selbst öffnet, dagegen schon. Die Erweiterung öffnet Heimdeck
deshalb als neuen Tab an derselben Stelle und schließt den leeren – das
geht so schnell, dass man es kaum sieht. Heimdeck setzt dann beim Laden den
Cursor in die Suche (nicht auf Handys und Tablets).

---

# Heimdeck as the new tab (Chrome, Edge)

Chrome always puts the cursor in the address bar of a new tab. This small
extension opens Heimdeck so that the cursor lands in Heimdeck's search
instead. Load it with **Load unpacked** on `chrome://extensions` (developer
mode on), then enter your Heimdeck's address on the options page that opens.
It stores only that address and sends nothing anywhere.
