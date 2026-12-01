# Apple Shortcut "Tracker Health Sync"

Weight and body fat from Apple Health are pushed to the app by an Apple
Shortcut on the iPhone. The app cannot read Apple Health itself.

The Shortcut is a signed file that the app serves itself:
`frontend/public/Tracker Health Sync.shortcut` for production and
`frontend/public/Tracker Health Sync Staging.shortcut` for staging. The
page "Apple Health" links to the one of the site it is opened on: it
asks the site for the Shortcut's name (`/apple-health-shortcut-name`,
answered by the web server from the setting `APPLE_HEALTH_SHORTCUT_NAME`;
unset means `Tracker Health Sync`, staging's compose file sets the
staging name). No address of a site is written in the code. The
file's name becomes the Shortcut's name on the phone, and "Sync now"
starts the Shortcut by that name, so the files are not renamed.

First runs against a real iPhone: 2026-12-01. The request arrived but the
values were wrong: the filter on the kind of sample lacked its date row
and the phone dropped it. With the corrected file here the developer ran
it against production the same day and reported the right values. The
version that takes the token from the page has not run on a phone yet.

## Installing it

1. On the iPhone, open **Apple Health** in the app and press **Add the
   Shortcut**. Safari downloads a file.
2. Open the downloaded file (the download arrow in Safari, or the Files
   app under Downloads). It opens in the Shortcuts app: press **Add
   Shortcut**. It asks nothing.
3. Back on the page, press **Sync now**.
4. On the first run, allow reading Health and sending to the app.

The same file works for every user: it holds no token. At every press of
**Sync now** the page creates a new sync token and hands it to the
Shortcut as its input
(`shortcuts://run-shortcut?name=<name>&input=text&text=<token>`). The
token before it stops working. The Shortcut only works when started from
the page: started from the Shortcuts app or by an automation it has no
token and the app answers Unauthorized. The address of the app is written
into the file, which is why there are two: one sends to production, the
other to staging. Both can sit on one phone.

## What it does

1. Takes the token from its input.
2. Finds the 30 latest **Weight** samples of the last 90 days in Health
   and turns each into
   `{"date":"<ISO 8601 with time>","value":"<value>"}`.
3. The same for the 30 latest **Body Fat Percentage** samples.
4. Sends `{"weights":[...],"bodyFat":[...]}` as the body of
   `POST <address>/api/apple-health/sync` with the header
   `Authorization: Bearer <token>`.
5. Shows the answer (`Answer: {"weights":{"saved":...},...}`) and opens
   the Apple Health page of the app.

Values are sent as text; the app accepts a dot or a comma. What the app
does with them is in `docs/ARCHITECTURE.md`, "Apple Health sync".

## Changing it

The Shortcut is not edited by hand. It is generated:

```
python3 docs/shortcut/build-shortcut.py /tmp/prod.shortcut https://<production address>
shortcuts sign --mode anyone --input /tmp/prod.shortcut --output "frontend/public/Tracker Health Sync.shortcut"
python3 docs/shortcut/build-shortcut.py /tmp/staging.shortcut https://<staging address>
shortcuts sign --mode anyone --input /tmp/staging.shortcut --output "frontend/public/Tracker Health Sync Staging.shortcut"
```

- `build-shortcut.py` writes the list of actions as a property list, the
  format the Shortcuts app stores.
- `shortcuts sign` is part of macOS. It needs a Mac that is signed in to
  iCloud; an iPhone refuses an unsigned file. This is why the factory
  cannot produce the file: its agents run no commands and GitHub's
  machines are not Macs.
- The signature carries Apple's certificate chain and an opaque
  identifier of the signing account; no name or email in readable form.

Users who already have the Shortcut keep their copy; to get a changed
one they delete it and add it again.

## If something goes wrong

- **The answer is empty**: the app did not answer. Check that the site
  is up.
- **Answer: Unauthorized**: the Shortcut was not started from the page's
  **Sync now**, or two presses followed each other and the first one's
  token was replaced. Press **Sync now** again.
- **Everything is `skipped`**: the values are out of range (weight in
  pounds, for example) or the days are in the future.
- **"Could not find the shortcut"** after pressing Sync now: the Shortcut
  is not on this phone, or it was renamed. Its name must stay
  `Tracker Health Sync` (`Tracker Health Sync Staging` on staging).

To stop syncing, press **Disconnect** on the page. Data already synced
stays.
