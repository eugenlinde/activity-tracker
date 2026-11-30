# Apple Shortcut "Tracker Health Sync"

Weight and body fat from Apple Health are pushed to the app by an Apple
Shortcut on your iPhone. The app cannot read Apple Health itself. This page
is the recipe for building that Shortcut by hand.

**Not tried on a real phone.** The steps below are written from the
documentation of the Shortcuts app and of the app's sync endpoint. Expect to
adjust names and menus on the first real run, and update this page when you
do.

## Before you start

1. Open the app in a browser, go to **Apple Health** in the sidebar and press
   **Create token**.
2. Press **Copy**. The token is shown only once; if you lose it, press
   **Replace token** and use the new one.
3. Know the address of the app, for example `https://your-app.example`.

## Build the Shortcut

Open the Shortcuts app, press **+** and name the Shortcut exactly
`Tracker Health Sync`. The **Sync now** button on the page opens it by that
name.

1. **Text**: paste the sync token. (Or use **Ask for Input** with the prompt
   "Sync token" so that the token is not kept inside the Shortcut; then pass
   its result on instead of this text.) Name the result `Token`.
2. **Find Health Samples**: type **Body Mass**, sort by **Start Date**,
   **Latest First**, limit **On** with a limit of **30**.
3. **Repeat with Each** item of the samples:
   - **Dictionary** with two keys: `date` = the sample's **Start Date**
     formatted with **Format Date** → **ISO 8601** (keep the local time zone
     offset), and `value` = the sample's **Value** in **kg** (set the unit
     to kilograms in the Health sample's value, not pounds).
   - **Add to Variable** `Weights`.
4. **Find Health Samples**: type **Body Fat Percentage**, the same sorting
   and limit.
5. **Repeat with Each** item: **Dictionary** with `date` (ISO 8601 as above)
   and `value` (the sample's value; Health gives a fraction such as 0.179,
   the app understands both a fraction and a percentage). **Add to
   Variable** `BodyFat`.
6. **Dictionary** with two keys: `weights` = the variable `Weights` and
   `bodyFat` = the variable `BodyFat`.
7. **Get Contents of URL**:
   - URL: `https://your-app.example/api/apple-health/sync`
   - Method: **POST**
   - Headers: `Authorization` = `Bearer ` followed by the variable `Token`
     (the word Bearer, one space, then the token).
   - Request Body: **JSON**, with the dictionary from step 6. (If the
     Shortcuts app wants the body field by field, add the keys `weights` and
     `bodyFat` with the type **Array**.)
8. **Show Result** with the contents of the answer (optional, it shows the
   counts).

## What the app expects

```json
{
  "weights": [{ "date": "2026-11-30T07:15:00+01:00", "value": 73.9 }],
  "bodyFat": [{ "date": "2026-11-30T07:15:00+01:00", "value": 0.179 }]
}
```

- `date` starts with `yyyy-MM-dd`. A full date and time with or without a
  time zone offset, or just the date, all work. The day is taken as written;
  nothing is converted between time zones.
- `value` is a number, or text with a dot or comma (`"73.9"`, `"73,9"`).
- Weight in kilograms only: 20.0 to 400.0.
- Body fat as a percentage (3.0 to 60.0) or as a fraction below 1 (0.179
  becomes 17.9).
- Several samples on one day: the one with the latest time is used.
- Days you typed in yourself, or imported, are never overwritten.
- At most 1000 entries in one sync. Thirty latest samples of each kind is
  plenty for a daily run.

The answer says how many entries were `saved`, `unchanged` or `skipped` for
weight and for body fat, for example:

```json
{
  "weights": { "saved": 2, "unchanged": 1, "skipped": 0 },
  "bodyFat": { "saved": 2, "unchanged": 0, "skipped": 1 }
}
```

## First run

1. Run the Shortcut from the Shortcuts app and allow access to Body Mass and
   Body Fat Percentage in Health when asked.
2. Open the Apple Health page in the app: **Last sync** shows the time and
   the counts.
3. Check the dashboard: the weight chart and the new **Body fat** card.

## If something goes wrong

- **401 Unauthorized**: the token is wrong, was replaced or was removed. Create
  a new one on the page and paste it into the Shortcut.
- **400 Sync body is not readable**: the request body is not a JSON object
  with lists in `weights` and `bodyFat`. Check step 6 and the request body in
  step 7.
- **400 A sync carries at most 1000 entries**: lower the limit in steps 2 and
  4.
- **Everything is `skipped`**: the dates or values are not in the shape above,
  for example weight in pounds or a date without a year.

To stop syncing, press **Remove token** on the page. Data already synced
stays.
