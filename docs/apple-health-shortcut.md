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
it against production the same day and reported the right values.

## Installing it

1. In the app, open **Apple Health**, press **Create token** and copy it.
2. On the iPhone, press **Add the Shortcut** on that page and add it to
   the Shortcuts app.
3. It asks for the sync token: paste it.
4. On the first run, allow reading Health and sending to the app.
5. Press **Sync now** on the page, or run the Shortcut from the Shortcuts
   app.

The same file works for every user: the token is asked at installation
and lives only in that phone's copy. The address of the app is written
into the file, which is why there are two: one sends to production, the
other to staging. Both can sit on one phone, each with its own token.

## What it does

1. Keeps the token typed at installation.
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
- **Answer: Unauthorized**: the token is wrong, was replaced or was
  removed. Create a new one and add the Shortcut again.
- **Everything is `skipped`**: the values are out of range (weight in
  pounds, for example) or the days are in the future.
- **"Could not find the shortcut"** after pressing Sync now: the Shortcut
  is not on this phone, or it was renamed. Its name must stay
  `Tracker Health Sync` (`Tracker Health Sync Staging` on staging).

To stop syncing, press **Remove token** on the page. Data already synced
stays.
