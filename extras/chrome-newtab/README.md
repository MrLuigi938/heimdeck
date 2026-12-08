# Heimdeck für Chrome

Chrome setzt den Cursor bei einem neuen Tab immer in die Adressleiste – auch
wenn Heimdeck als Seite für neue Tabs eingestellt ist. Das Heimdeck-Plugin
öffnet dein Dashboard in jedem neuen Tab so, dass der Cursor in der Suche von
Heimdeck steht und du sofort lostippen kannst. Das Heimdeck-Symbol in der
Leiste öffnet dein Dashboard jederzeit. Für Chrome und Edge.

Es speichert nur die Adresse deines Heimdeck (in Chrome selbst) und schickt
nichts irgendwohin.

## Einrichten

1. Das Plugin herunterladen: in Heimdeck unter *Einstellungen → Allgemein →
   Plugin herunterladen*, oder `heimdeck-chrome-extension.zip` an der Release.
   Den ZIP-Ordner entpacken.
2. In Chrome `chrome://extensions` öffnen (Edge: `edge://extensions`) und oben
   rechts den **Entwicklermodus** einschalten.
3. **Entpackte Erweiterung laden** und den entpackten Ordner wählen.
4. Auf der Seite, die sich öffnet, die Adresse deines Heimdeck eintragen,
   z. B. `http://192.168.178.20:3000`, und speichern. *Verbindung prüfen*
   zeigt, ob Heimdeck dort antwortet.

Beim ersten neuen Tab fragt Chrome, ob die Seite für neue Tabs so bleiben soll –
mit **Änderungen beibehalten** bestätigen. Die Adresse lässt sich später über
einen Rechtsklick auf das Heimdeck-Symbol → *Optionen* ändern.

## Wie es funktioniert

Eine Seite für neue Tabs bekommt in Chrome nie den Cursor. Ein Tab, den eine
Erweiterung selbst öffnet, dagegen schon. Das Plugin öffnet Heimdeck deshalb
als neuen Tab an derselben Stelle und schließt den leeren – das geht so
schnell, dass man es kaum sieht. Heimdeck setzt dann beim Laden den Cursor in
die Suche (nicht auf Handys und Tablets).

---

# Heimdeck for Chrome

Chrome always puts the cursor of a new tab in the address bar. The Heimdeck
extension opens your dashboard in every new tab with the cursor in Heimdeck's
search, and its toolbar icon opens the dashboard any time. Download it in
Heimdeck (*Settings → General → Download extension*) or as
`heimdeck-chrome-extension.zip` from the release, unpack it, load it with
**Load unpacked** on `chrome://extensions` (developer mode on), then enter
your Heimdeck's address on the page that opens. It stores only that address
and sends nothing anywhere.
