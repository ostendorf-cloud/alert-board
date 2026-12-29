// Content, all rights reserved. See NOTICE.
import { productName } from '../../shared/product'

// The own sections of the privacy page of alert-board, and what the browser stores for the app and
// the documentation beyond the shared text of the library. They describe the code as it is: a change
// of what the service stores, sends or deletes changes this text in both languages. The German text
// is the binding one.

export interface PrivacySection {
  id: string
  title: string
  paragraphs: readonly string[]
}

export const privacySections: Record<'de-DE' | 'en-US', readonly PrivacySection[]> = {
  'de-DE': [
    {
      id: 'scope',
      title: 'Geltungsbereich',
      paragraphs: [
        `Diese Datenschutzerklärung gilt für die Startseite, die App und die Dokumentation von ${productName}. In der App sehen angemeldete Personen die Alerts ihrer Systeme. Anmelden können sich nur die E-Mail-Adressen, die auf der Liste der zugelassenen Adressen stehen.`,
      ],
    },
    {
      id: 'account',
      title: 'Konto und Anmeldung',
      paragraphs: [
        `Sie melden sich über einen Anmeldedienst nach dem Standard OpenID Connect an. Ihr Browser leitet Sie dorthin weiter, sodass der Dienst erfährt, dass Sie sich bei ${productName} anmelden. Zu Ihrem Konto speichern wir die Adresse des Dienstes, die Kennung, unter der er Sie führt, Ihre E-Mail-Adresse, Ihren Namen und die Zeitpunkte, zu denen das Konto angelegt und zuletzt geändert wurde. Außerdem speichern wir eine Organisation und Ihre Mitgliedschaft darin.`, // spelling-ok: German text
        'Für jede Anmeldung speichern wir eine Sitzung, von deren Schlüssel bei uns nur ein Hash steht, also ein Prüfwert, der den Schlüssel nicht enthält. Die Sitzung gilt standardmäßig 7 Tage. Der Server löscht sie, wenn Sie sich abmelden oder wenn sie nach ihrem Ende oder nach dem Streichen Ihrer Adresse von der Liste benutzt wird. Eine abgelaufene Sitzung, die niemand mehr benutzt, löscht er bei der nächsten Anmeldung einer beliebigen Person.',
        'Für eine begonnene Anmeldung speichern wir Prüfwerte und die Sprache. Sie gilt 10 Minuten. Der Server löscht den Eintrag, wenn er benutzt wird oder wenn nach seinem Ablauf jemand eine neue Anmeldung beginnt.',
        'Wir verarbeiten diese Daten, um Ihnen das Konto bereitzustellen (Art. 6 Abs. 1 lit. b DSGVO) und um es vor fremdem Zugriff zu schützen (Art. 6 Abs. 1 lit. f DSGVO).',
      ],
    },
    {
      id: 'setup',
      title: 'Was Sie einrichten',
      paragraphs: [
        'Von API-Token, Token der Quellen und Adressen der Heartbeats speichern wir nur Hashes, dazu die Namen, die Einstellungen und wann sie zuletzt benutzt wurden.',
        'Zu einem Telegram-Kanal speichern wir Name, Chat-ID, Sprache und den Bot-Token, den wir verschlüsseln. Zu einem GitHub-Repository speichern wir seinen Namen, seine Nummer und die Nummer der Installation der GitHub App. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO.',
      ],
    },
    {
      id: 'alerts',
      title: 'Alerts',
      paragraphs: [
        'Zu jedem Alert speichern wir Titel, Beschreibung, Schweregrad, Labels, Link und Zeitpunkte sowie für jedes Mal, das er offen war, den Verlauf. Dazu kommen Quittierungen, Stummschaltungen, Einschätzungen mit ihrer Begründung, die je Tag verbrauchten Tokens des Sprachmodells, der Stand und der letzte Fehler jeder Nachricht und Links zu angelegten Issues.',
        'Die Alerts kommen aus anderen Systemen und können Daten von Personen enthalten, etwa Namen oder Rechnernamen. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO, für die Daten anderer Personen Art. 6 Abs. 1 lit. f DSGVO. Das berechtigte Interesse ist, dass Störungen an den Systemen erkannt und behoben werden.',
      ],
    },
    {
      id: 'retention',
      title: 'Wie lange Daten gespeichert bleiben',
      paragraphs: [
        'Für Alerts, ihren Verlauf, Nachrichten und Einschätzungen gibt es keine automatische Löschfrist.',
        'Wenn Sie eine Quelle, einen Heartbeat, einen Kanal oder ein Repository entfernen oder einen Token widerrufen, wird der Eintrag nur als entfernt markiert. Bei einem entfernten Kanal löschen wir den Bot-Token, während Name und Chat-ID gespeichert bleiben.',
        'Die App hat keine Funktion, ein Konto zu löschen. Wenden Sie sich dafür an den Verantwortlichen. Sicherungskopien enthalten gelöschte Daten noch, bis die Kopien ablaufen.',
      ],
    },
    {
      id: 'telegram',
      title: 'Nachrichten über Telegram',
      paragraphs: [
        'Nur wenn ein Telegram-Kanal eingerichtet ist, gehen Daten an Telegram. Eine Nachricht zu einem Alert enthält seinen Zustand, den Schweregrad, den Titel, die Quelle, die Zeitpunkte und einen Link in die App. Die tägliche Übersicht enthält Anzahlen und höchstens 15 Alerts mit Titel, Schweregrad, Quelle und Zustand. Empfänger ist Telegram. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO, für die Daten anderer Personen Art. 6 Abs. 1 lit. f DSGVO.',
      ],
    },
    {
      id: 'model',
      title: 'Sprachmodell',
      paragraphs: [
        'Ohne eingeschaltete Sortierung senden wir keine Alertdaten an ein Modell. Die Organisation wählt den Empfänger. Beim gemeinsamen Modell ist es der vom Betreiber genannte Anbieter. Beim eigenen Modell ist es der Anbieter, den die Organisation unter ihrem eigenen Vertrag einträgt. Er kann die Daten auch außerhalb Deutschlands verarbeiten. Vor dem Einschalten sieht der Eigentümer den Empfänger und das Land der Verarbeitung. Ein Test sendet nur ein künstliches Beispiel.', // spelling-ok: German text
        'Die Alertdaten können personenbezogene Daten enthalten. Das Modell schätzt ein, ob jemand eingreifen muss. Es erhält Titel, Beschreibung, Schweregrad, Labels und Beginn des Alerts, Art und Name seiner Quelle und höchstens 10 frühere Male, die der Alert offen war. Von höchstens 50 anderen offenen Alerts erhält es Titel, Schweregrad, Quelle und Beginn. Den Link erhält es nicht. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO, für die Daten anderer Personen Art. 6 Abs. 1 lit. f DSGVO.',
      ],
    },
    {
      id: 'github',
      title: 'Issues bei GitHub',
      paragraphs: [
        'Nur wenn die GitHub App eingerichtet ist und eine Person handelt, gehen Daten an GitHub. Wenn Sie ein Repository hinzufügen, bestätigt GitHub, wer Sie sind und ob Sie darin schreiben dürfen. Einen Token von GitHub speichern wir nicht.',
        'Wenn Sie ein Issue anlegen, gehen Titel und Text so an GitHub, wie Sie sie absenden. Alle, die das Repository lesen können, können das Issue lesen. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO, für die Daten anderer Personen Art. 6 Abs. 1 lit. f DSGVO.',
      ],
    },
    {
      id: 'tokens',
      title: 'Zugriff mit API-Token',
      paragraphs: [
        'Wer einen API-Token Ihrer Organisation hat, kann damit tun, was der Scope des Tokens erlaubt. Mit dem Scope „read“ kann er ihre Alerts, Heartbeats und die Zusammenfassung lesen, auch über die Schnittstelle MCP. Mit dem Scope „judge“ kann er auch Einschätzungen schreiben. Mit dem Scope „manage“ kann er Quellen, Heartbeats und Telegram-Kanäle samt Chat-ID lesen, anlegen, ändern und löschen und so auch Nachrichten in einen anderen Chat umleiten, aber keine Alerts lesen. Geben Sie einen Token deshalb nur an Personen und Programme weiter, die diese Daten sehen und ändern dürfen.', // spelling-ok: German text
      ],
    },
    {
      id: 'ip-and-logs',
      title: 'IP-Adresse und Protokolle',
      paragraphs: [
        'Um Aufrufe zu begrenzen, zählt der Server sie je IP-Adresse, bei IPv6 je /64-Netz. Die Adresse steht dafür nur im Arbeitsspeicher und nicht in der Datenbank.',
        'Im Protokoll des Servers stehen je Anfrage Methode, Muster des Pfads, Statuscode, Größe, Dauer und eine Anfrage-Kennung. Wird eine Quelle, ein Heartbeat oder ein Kanal angelegt, geändert oder gelöscht, stehen dort auch die Kennungen des Eintrags und der Organisation und wer es getan hat: die Kennung der angemeldeten Person oder Name und Kennung des API-Tokens. Grundlage ist unser berechtigtes Interesse am Schutz vor Missbrauch und an einem störungsfreien Betrieb nach Art. 6 Abs. 1 lit. f DSGVO.', // spelling-ok: German text
      ],
    },
    {
      id: 'cookies',
      title: 'Cookies',
      paragraphs: [
        'Die Startseite setzt keine Cookies. Die App setzt diese Cookies: „__Host-alert-board_session“ hält Sie angemeldet, gilt standardmäßig 7 Tage und wird beim Abmelden gelöscht. „__Host-alert-board_login_…“ gilt 10 Minuten und merkt sich während der Anmeldung, zu welcher Anfrage die Antwort gehört. „alert-board_locale“ enthält Ihre Sprache. Die App setzt es schon beim ersten Aufruf, und es gilt 1 Jahr. „sidebar_state“ merkt sich, ob die Seitenleiste offen ist. Die App setzt es nur, wenn Sie die Seitenleiste auf einem breiten Bildschirm ein- oder ausklappen, und es gilt 7 Tage.',
        'Die Dokumentation setzt schon beim ersten Aufruf „duxt_locale“ mit der Sprache der Seite. Wenn Sie in der API-Referenz eine Auswahl treffen, setzt sie „duxt-request-sample“ für die Programmiersprache der Beispiele und „duxt-request-body-view“ für die Ansicht der Eingabe. Diese drei Cookies gelten 1 Jahr.',
        'Die Cookies sind für die Funktionen nötig, die Sie aufrufen (§ 25 Abs. 2 Nr. 2 TDDDG). Sie können sie in den Einstellungen Ihres Browsers löschen.',
      ],
    },
  ],
  'en-US': [
    {
      id: 'scope',
      title: 'Scope',
      paragraphs: [
        `This privacy policy applies to the landing page, the app and the documentation of ${productName}. In the app, signed-in people see the alerts of their systems. Only the email addresses on the list of allowed addresses can sign in.`,
      ],
    },
    {
      id: 'account',
      title: 'Account and sign-in',
      paragraphs: [
        `You sign in through a sign-in service that follows the OpenID Connect standard. Your browser takes you there, so the service learns that you sign in to ${productName}. For your account we store the address of the service, the identifier under which it knows you, your email address, your name and the times at which the account was created and last changed. We also store an organization and your membership in it.`,
        'For each sign-in we store a session. We hold its key only as a hash, a check value that does not contain the key. The session is valid for 7 days by default. The server deletes it when you sign out, or when it is used after its end or after your address was removed from the list. An expired session that no one uses any more is deleted at the next sign-in of any person.',
        'For a sign-in that has started we store check values and the language. It is valid for 10 minutes. The server deletes the entry when it is used, or when someone starts a new sign-in after it has expired.',
        'We process this data to provide the account to you (Art. 6(1)(b) GDPR) and to protect it against access by others (Art. 6(1)(f) GDPR).',
      ],
    },
    {
      id: 'setup',
      title: 'What you set up',
      paragraphs: [
        'Of API tokens, tokens of sources and addresses of Heartbeats we store hashes only, together with the names, the settings and the time of their last use.',
        'For a Telegram channel we store its name, chat ID, language and the bot token, which we encrypt. For a GitHub repository we store its name, its number and the number of the installation of the GitHub App. The basis is Art. 6(1)(b) GDPR.',
      ],
    },
    {
      id: 'alerts',
      title: 'Alerts',
      paragraphs: [
        'For each alert we store title, description, severity, labels, link and times, and the history of each time it was open. We also store acknowledgments, silences, judgments with their reason, the tokens of the language model used per day, the state and last error of each message and links to created issues.',
        'The alerts come from other systems and can hold data of people, such as names or host names. The basis is Art. 6(1)(b) GDPR, for the data of other people Art. 6(1)(f) GDPR. The legitimate interest is that faults of the systems are noticed and fixed.',
      ],
    },
    {
      id: 'retention',
      title: 'How long data is stored',
      paragraphs: [
        'There is no automatic deletion period for alerts, their history, messages and judgments.',
        'If you remove a source, a Heartbeat, a channel or a repository, or revoke a token, the entry is only marked as removed. Of a removed channel we erase the bot token, while its name and chat ID stay stored.',
        'The app has no function to delete an account. Write to the controller for that. Backups still hold deleted data until the copies expire.',
      ],
    },
    {
      id: 'telegram',
      title: 'Messages through Telegram',
      paragraphs: [
        'Data goes to Telegram only if a Telegram channel is set up. A message about an alert holds its state, severity, title, source, times and a link into the app. The daily summary holds counts and up to 15 alerts with title, severity, source and state. The recipient is Telegram. The basis is Art. 6(1)(b) GDPR, for the data of other people Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'model',
      title: 'Language model',
      paragraphs: [
        'When sorting is off, we send no alert data to a model. The organization chooses the recipient. For the shared model this is the provider named by the operator. For its own model the organization enters a provider under its own contract. This provider may process data outside Germany. The owner sees the recipient and processing country before enabling sorting. A test sends only a synthetic example.',
        'Alert data may contain personal data. The model judges whether a person has to act. It receives title, description, severity, labels and start of the alert, kind and name of its source and up to 10 earlier times the alert was open. Of up to 50 other open alerts it receives title, severity, source and start. It does not receive the link. The basis is Art. 6(1)(b) GDPR, for the data of other people Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'github',
      title: 'Issues at GitHub',
      paragraphs: [
        'Data goes to GitHub only if the GitHub App is set up and a person acts. When you add a repository, GitHub confirms who you are and whether you have write access to it. We store no token of GitHub.',
        'When you create an issue, its title and text go to GitHub as you send them. Everyone who can read the repository can read the issue. The basis is Art. 6(1)(b) GDPR, for the data of other people Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'tokens',
      title: 'Access with API tokens',
      paragraphs: [
        'Whoever has an API token of your organization can do what the scope of the token allows. With the scope "read" they can read its alerts, Heartbeats and summary, also through the MCP interface. With the scope "judge" they can also write judgments. With the scope "manage" they can read, create, change and delete sources, Heartbeats and Telegram channels with their chat ID, and so also send messages to another chat, but read no alerts. So give a token only to people and programs that may see and change this data.',
      ],
    },
    {
      id: 'ip-and-logs',
      title: 'IP address and logs',
      paragraphs: [
        'To limit requests, the server counts them per IP address, for IPv6 per /64 network. For this the address is only in the working memory and not in the database.',
        'The log of the server holds method, path pattern, status code, size, duration and a request ID of each request. When a source, a Heartbeat or a channel is created, changed or deleted, it also holds the IDs of the entry and the organization and who did it: the ID of the signed-in person, or the name and ID of the API token. The basis is our legitimate interest in protection against abuse and in operation without faults under Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'cookies',
      title: 'Cookies',
      paragraphs: [
        'The landing page sets no cookies. The app sets these cookies: "__Host-alert-board_session" keeps you signed in, lasts 7 days by default and is deleted when you sign out. "__Host-alert-board_login_…" lasts 10 minutes and remembers during the sign-in which request the answer belongs to. "alert-board_locale" holds your language. The app sets it on your first visit, and it lasts 1 year. "sidebar_state" remembers whether the sidebar is open. The app sets it only when you collapse or expand the sidebar on a wide screen, and it lasts 7 days.',
        'The documentation sets "duxt_locale" with the language of the page on your first visit. If you make a choice in the API reference, it sets "duxt-request-sample" for the programming language of the examples and "duxt-request-body-view" for the view of the input. These three cookies last 1 year.',
        'The cookies are necessary for the functions you call up (Section 25(2) no. 2 TDDDG). You can delete them in the settings of your browser.',
      ],
    },
  ],
}

export const browserStorage: Record<'de-DE' | 'en-US', readonly string[]> = {
  'de-DE': [
    `Die App und die Dokumentation von ${productName} setzen außerdem die Cookies, die im Abschnitt „Cookies“ stehen.`,
    'Die Dokumentation legt eigene Einträge im lokalen Speicher an. Schon beim ersten Aufruf speichert Ihr Browser unter „nuxt-color-mode“ die Farbdarstellung, unter „duxt:recent-pages“ die Adressen und Titel der Seiten, die Sie zuletzt gelesen haben, und unter „duxt:announcements“ die Hinweise, die Sie geschlossen haben. Wenn Sie die Suche öffnen, speichert Ihr Browser den Suchindex unter Schlüsseln, die mit „content_“ beginnen. Die Suche läuft in Ihrem Browser, und Ihre Suchbegriffe werden nicht an unseren Server gesendet. Die Einträge bleiben gespeichert, bis Sie sie in den Einstellungen Ihres Browsers löschen.',
  ],
  'en-US': [
    `The app and the documentation of ${productName} also set the cookies named in the section "Cookies".`,
    'The documentation creates entries of its own in the local storage. From the first visit on, your browser stores the color scheme under "nuxt-color-mode", the addresses and titles of the pages you read last under "duxt:recent-pages", and the notices you have closed under "duxt:announcements". If you open the search, your browser stores the search index under keys that start with "content_". The search runs in your browser, and your search terms are not sent to our server. The entries stay stored until you delete them in the settings of your browser.',
  ],
}
