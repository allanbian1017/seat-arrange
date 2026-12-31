# Student seat choice — implementation plan

Plan for [Spec v14 · d91c40d9](student-seat-choice-spec.md). R, C and Q numbers point to that spec. Everything here is built and tested on this computer. The Google Cloud and Cloudflare parts have not been run yet; [infra-setup-guide.md](infra-setup-guide.md) is the guide for that.

**In short:** a Go server on one small, always-on Google machine keeps its data in Firestore, a NoSQL database. The React website is separate: only files, which Cloudflare serves for free. The machine and database fit Google's free tier, but the machine's internet address does not, so expect **about US$3.65 a month**. The work is seven pull requests. The first six can be built and tested on this computer without a Google Cloud account, but an early trial at the school after step 3 is worth doing.

**Contents:** [Decided](#decided) · [How it works](#how-it-works) · [How the data is stored](#how-the-data-is-stored) · [Database schema](#database-schema) · [Pages](#pages) · [Server addresses](#server-addresses) · [Monthly cost](#monthly-cost) · [Steps](#steps) · [Where each requirement is built](#where-each-requirement-is-built)

## Decided

Answers from chat on 2026-12-24. **Record** links to the decision record with the reasons and the options turned down. All of them are in the [index](adr/README.md).

| Question | Decision | What follows | Record |
|---|---|---|---|
| Where is the data? | It does not have to be in Taiwan | Oregon, USA (`us-west1`). Google's free machine exists only in three US regions, and Oregon is the closest to Taiwan. The database cannot be moved later without copying the data | [0002](adr/0002-firestore-with-whole-documents.md), [0003](adr/0003-one-free-tier-machine.md) |
| Does a server stop change any period? | No | Q28 dropped the new period after a stop. The student asks the teacher | [0033](adr/0033-no-new-period-after-a-server-stop.md) |
| Web address | `seat.` for the website and `api-seat.` for the server, both on your own Cloudflare domain | Set up **before the school trial after step 3**, because Google sign-in needs a proper `https` address. Steps 1 and 2 do not need it | [0004](adr/0004-cloudflare-tunnel.md), [0025](adr/0025-website-and-api-apart.md) |
| Where does the server run? | One dedicated machine in the free tier | A Compute Engine `e2-micro` instead of Cloud Run. Cloud Run's free tier covers only the time spent answering requests, and keeping one instance always on there costs about $10 a month | [0003](adr/0003-one-free-tier-machine.md) |
| May names and numbers be stored in the USA and pass through Cloudflare? | Yes | Settles C12. I understand this as the school having agreed | [0003](adr/0003-one-free-tier-machine.md), [0004](adr/0004-cloudflare-tunnel.md) |
| Teacher sessions | Signed tokens (JWT) | No session collection. The allowed list is still checked on every request | [0005](adr/0005-google-email-and-jwt.md) |
| Times | UNIX timestamps | Whole seconds in UTC, in the database and between server and pages | [0008](adr/0008-unix-timestamps.md) |
| Codes, links and chart names | The [`shortuuid`](https://github.com/lithammer/shortuuid) package | Codes are full 22-character ones, so nobody can guess them. See [Codes and links](#codes-and-links) | [0007](adr/0007-long-student-codes.md) |
| Google account ID | Not stored | The email address in Google's token is compared with the allowed list | [0005](adr/0005-google-email-and-jwt.md) |

**Still needed from you:** the domain name itself, and whether school-managed Google accounts may sign in (C14). Both before the trial.

## How it works

```
                              ┌─ seat.      ─> Cloudflare: the built React website
Teacher, admin and   ─ https ─┤
student browsers              └─ api-seat.  ─> Cloudflare ─ tunnel ─> Go server ─> Firestore
                                                       (one e2-micro machine, both in Oregon)
```

| Part | Choice | Why | Record |
|---|---|---|---|
| Server | Go 1.27, in `server/`. Addresses are handled by Gin, and the code is [divided into layers](server-packages.md) | One small program that starts quickly. Five packages are needed: Gin, two from Google for Firestore and sign-in checks, `golang-jwt` and `shortuuid` | [0001](adr/0001-go-server-and-react-website.md), [0020](adr/0020-gin-and-layered-packages.md) |
| Website | React 19 with TypeScript, built with Vite, in `src/` | The class list, seating, wording and PDF code (`core.ts`, `i18n.ts`, `sheet.ts`) stays. Only the screen code in `app.ts` is rewritten | [0001](adr/0001-go-server-and-react-website.md) |
| Where the website is | Cloudflare serves the built files | Free, close to the visitor, and the server knows nothing about pages | [0025](adr/0025-website-and-api-apart.md) |
| Machine | Compute Engine `e2-micro` with Debian. The server restarts by itself after a crash or reboot | Always on and in the free tier. It holds no data, so a broken machine can be replaced without losing charts | [0003](adr/0003-one-free-tier-machine.md) |
| Way in | Cloudflare Tunnel, free on every Cloudflare plan | The machine calls out to Cloudflare, so it has no open web port to attack. Cloudflare provides `https`. It can see the traffic it passes on | [0004](adr/0004-cloudflare-tunnel.md) |
| Database | Firestore, Standard edition, Native mode | Several changes can be saved as one all-or-nothing step, which confirming a seat needs. Google runs it, and it is separate from the machine | [0002](adr/0002-firestore-with-whole-documents.md) |
| Google sign-in | Google's own button. The Go server checks the signed token, then compares its email address with the allowed list | Needs only a public client ID | [0005](adr/0005-google-email-and-jwt.md) |
| Staying signed in | A JWT in an `HttpOnly` cookie for 12 hours, signed by our server with `golang-jwt` | Nothing to store. See [Signing in](#signing-in) | [0005](adr/0005-google-email-and-jwt.md) |
| News from the server | Pages ask. Students: every 5 seconds during a period and just before it, otherwise every 60. Teacher: every 5 seconds while turns run, otherwise every 30 | Simple, and it recovers by itself after a lost connection | [0006](adr/0006-turns-worked-out-from-the-clock.md) |

**Each rule lives in one place.** The website does class lists, seating and the PDF. The server alone decides turns, times, codes and locks at the start of turns. When the teacher sets times, the page asks the server for the periods instead of working them out itself.

I checked the riskiest fit: a small Go program with these packages built, and saved and changed a chart in one transaction on a local Firestore.

### Turns need no timer

Why: decision record [0006](adr/0006-turns-worked-out-from-the-clock.md).

The server stores the queue. Whenever anyone asks, it works out from the clock what has happened since. A turn therefore moves on even if every page is closed, and a restarted server carries on where it was.

`queue` holds the waiting students and their start times. `tail` is when the last planned period ends.

| Event | What happens |
|---|---|
| Start | One period per student, back to back from the opening time. `tail` is the end of the last one |
| Period ends with no seat chosen | The student leaves the front. After the first miss they are added at `tail`, and `tail` moves one period later. After the second they are out (R5, R12) |
| Seat confirmed | The student leaves the queue. Nobody else's time changes (R2) |
| Teacher cancels a pick at time *t* | The real student gets *t* to *t* + limit. An interrupted student restarts after that with a full period. Everyone later, and `tail`, move back by the same amount (R43) |
| Server was stopped | Nothing changes. Only the clock counts, so a period that passed meanwhile was missed (R66) |
| Queue is empty, or closing time comes | The turns end (R12, R35) |

"Enough time" (R34, R36) means `tail` plus one period for each waiting student who has not missed one yet. At the start that is two periods per student.

I tried these rules in a throwaway script against timing examples from the spec and 100,000 random rounds. No periods overlapped, and every waiting student always had exactly one. An earlier version, which kept used periods in the list, did overlap after a cancelled pick. That is why `queue` holds only waiting students.

### Confirming a seat

One transaction reads the round and the chart, settles the clock, checks everything, and saves both. It checks that the code is valid, that it is this student's period, and that the seat exists and is empty.

- The time that counts is when the server begins to work on the request, by its own clock. Waiting for the database does not move it. The student's device never sends a time, so changing its clock gains nothing (R68).
- If the student already has a seat, the answer is that seat, whatever was sent. Confirming twice is therefore harmless (R46).
- The request holds only a code and a seat. The student comes from the code, so it cannot name anyone else (R23).

### Signing in

Why: decision record [0005](adr/0005-google-email-and-jwt.md).

1. Google's button gives the sign-in page a token signed by Google, and the page sends it to the server once. The server checks its signature, that it was made for this site, and that the email address is verified.
2. The server looks up that email address in `teachers`. If it is missing or removed, sign-in is refused.
3. The server makes its own JWT with the email address, issue time and expiry, and puts it in a cookie that page code cannot read. The browser sends that cookie only to the server.
4. Every later request checks the JWT, then reads the teacher's document.

Step 4 is why no session collection is needed. A JWT alone would keep a removed teacher signed in for up to 12 hours, but R52 wants them out at once. A JWT issued before the teacher's `createdAt` is refused too, so removing and adding someone again does not bring an old sign-in back.

Two effects of having no session collection:
- Signing out deletes the cookie on that computer. A copy of the cookie stolen earlier would work until its 12 hours are over, unless the admin removes the teacher.
- The signing key is a secret. It is made on the machine and never goes into Git. Replacing it signs everyone out.

**Without the Google account ID**, an email address is the account. If the school gives a former teacher's address to someone new, that person sees the former teacher's charts. The admin should therefore remove teachers who leave, and not allow the address again for someone else, because the charts stay. Google also notes that it cannot vouch for the current owner of an address that is neither Gmail nor Google Workspace, so use one of those two for teachers.

### Codes and links

Why: decision record [0007](adr/0007-long-student-codes.md).

All three come from the `shortuuid` package:

| | Made from | Example |
|---|---|---|
| Student code | `shortuuid.New()` as it is, 22 characters | `D4vUSNSzE7f7bez238PSbs` |
| Chart name | The same | `K2JTw8eNF2LeQwqpPG5nto` |
| Class link | Our own alphabet, last 12 characters, small letters only | `/c/q7bc26kwc7rd` |

**Codes cannot be guessed.** Each holds 122 random bits. Trying codes is hopeless even without the 30-second wait after five wrong ones, which stays as a second barrier (R41).

**Entering a long code.** 22 characters in mixed case are slow to type, so the page and slips help (R63, R64):
- Each student has a link of their own, which enters the code by itself ([0041](adr/0041-own-link-enters-the-code.md)). The QR code on their slip holds the same link. The code sits after a `#` in that address. Browsers do not send that part to the server, so it does not end up in logs, and the page removes it from the address bar at once.
- The teacher can copy a student's own link, or only the code, and the student can paste the code.
- Codes are printed without spaces, because students took those for part of the code. Spaces that slip in while typing are ignored. `shortuuid` never uses 0, O, 1, I or l, but capital and small letters do matter.

The class link stays short because students at a computer may have to type it from a slip. It uses the last characters because the first ones of a `shortuuid` are not evenly random: in a test of a million, the first character used only 18 of 31 letters.

## How the data is stored

Why: decision record [0002](adr/0002-firestore-with-whole-documents.md).

### What NoSQL means here

Firestore does not have tables, rows and joins. It has:

- **Documents:** one record with named fields, much like a JSON file. A field can hold a list or a group of further fields.
- **Collections:** folders of documents. Every document has a unique name in its folder.
- **Links:** a document can store another one's name, such as a round storing its `chartId`. The database does not check these links. Our server does.

The main rule is different from SQL: **keep together what is used together.** A teacher always opens and saves a whole chart, so its students and seats are inside the chart document.

| In a SQL database | Here |
|---|---|
| `charts`, `students`, `seats` and `locks` tables, joined to show one chart | One `charts` document. Opening a chart is one read |
| `rounds`, `round_students` and `queue` tables | One `rounds` document |
| Saving changes many rows | Saving replaces one document, so two versions can never be half mixed |
| Finding a student across all classes is easy | It is not possible with one query. The spec never needs it |

### How it is organized

```
Firestore
├── teachers/                            the allowed list
│   └── lin@school.example
├── charts/                              one document per class
│   ├── K2JTw8eNF2LeQwqpPG5nto           owner: lin@school.example
│   └── nR6wJ3kXy9QaVt5GhU2eLm           owner: lin@school.example
└── rounds/                              one document per class link
    └── k7m2q9x4w8np                     chartId: K2JTw8eNF2LeQwqpPG5nto
```

A teacher's chart list is the question "every document in `charts` whose `owner` is me". A student opening `/c/k7m2q9x4w8np` goes straight to that document in `rounds`.

### A real example

A tiny room of 3 columns × 2 rows, on 11 January 2027 at 10:05. Lin's five students are s1 to s5. Student s5 was seated beforehand. Lin chose s2 and then s4, with 10 minutes each from 10:00. Student s2 has already picked a seat.

`charts/K2JTw8eNF2LeQwqpPG5nto`

```json
{
  "owner": "lin@school.example",
  "title": "三年甲班",
  "cols": 3, "rows": 2, "frontAtTop": false,
  "students": [
    { "id": "s1", "no": "A1015", "name": "王小明" },
    { "id": "s2", "no": "A1016", "name": "陳怡君" },
    { "id": "s3", "no": "A1017", "name": "林志豪" },
    { "id": "s4", "no": "A1018", "name": "黃淑芬" },
    { "id": "s5", "no": "A1019", "name": "張家豪" }
  ],
  "seats": ["s5", null, null,
            null, "s2", null],
  "locked": ["s5", "s2"],
  "allLocked": false,
  "revision": 8,
  "roundId": "k7m2q9x4w8np",
  "deletedAt": null
}
```

`seats` is one list, row by row from the front. The fifth place is row 2, column 2, so that is where s2 sits.

`rounds/k7m2q9x4w8np`

```json
{
  "chartId": "K2JTw8eNF2LeQwqpPG5nto",
  "owner": "lin@school.example",
  "status": "running", "endReason": null,
  "openAt": 1799632800, "closeAt": 1799636400, "limitSeconds": 600,
  "students": [
    { "studentId": "s2", "no": "A1016", "code": "8rTqY5vKd2ZmNc7WxPb4Hs", "misses": 0,
      "pick": { "row": 2, "col": 2, "at": 1799632920 } },
    { "studentId": "s4", "no": "A1018", "code": "D4vUSNSzE7f7bez238PSbs", "misses": 0, "pick": null }
  ],
  "queue": [{ "studentId": "s4", "startAt": 1799633400 }],
  "tail": 1799634000
}
```

Times are UNIX timestamps: seconds since 1 January 1970, UTC. In Taiwan time, 1799632800 is 10:00, when the turns open, 1799633400 is 10:10 and 1799636400 is 11:00. Whole seconds are exact enough, because every period starts and ends on one. Pages turn them into local time. The Google Cloud console will show only the number.

### What changes when a student picks a seat

At 10:12, s4 confirms row 1, column 3. The server reads both documents, checks the code, the time and the seat, and then changes both **in one transaction**. Either everything below is saved or nothing is.

| Document | Field | Before | After |
|---|---|---|---|
| chart | `seats` | `[s5, –, –, –, s2, –]` | `[s5, –, s4, –, s2, –]` |
| chart | `locked` | `[s5, s2]` | `[s5, s2, s4]` |
| chart | `revision` | 8 | 9, so a page still showing 8 cannot save over it |
| round | s4's `pick` | empty | row 1, column 3, 10:12 |
| round | `queue` | `[s4]` | `[]` |
| round | `status` | `running` | `ended`, because nobody is left to choose |

If s4 had missed the period instead, only the round would change: `misses` becomes 1, `queue` gets s4 again at 10:20, and `tail` becomes 10:30.

### Which document each action uses

| Action | Reads | Writes |
|---|---|---|
| Open or refresh a chart | teacher, chart, and the round while turns run | – |
| Save | teacher, chart | chart |
| Start turns | teacher, chart | chart, new round |
| Student waiting for their period | round | – |
| Student during their period | round, chart (only "taken" or "empty" is sent on) | – |
| Confirm a seat, or cancel a pick | round, chart (cancelling: teacher too) | round, chart |

A chart with 40 students takes about 3 KB, so the free 1 GB holds far more charts than a school needs. With the largest class of 500 it takes about 24 KB, far below Firestore's limit of 1 MB per document. You can look at the documents in the Google Cloud console, and so can anyone you give access to the project (C9).

## Database schema

The exact fields. Firestore does not enforce them, so the models in `server/repo/` define them and the server checks every write. `?` marks a field that may be empty. A *time* is a UNIX timestamp, stored as a whole number of seconds.

```
teachers ──< charts ──< rounds          one teacher has many charts;
                                        one chart has many rounds, one running at most
```

**`teachers/{email}`** — the document name is the email address in lower case.

| Field | Type | Meaning |
|---|---|---|
| `createdAt` | time | Set again when a removed teacher is added back. Older sign-ins stop working |
| `removedAt` | time? | Set when the admin removes the teacher |

**`charts/{id}`** — the document name is a `shortuuid`.

| Field | Type | Meaning |
|---|---|---|
| `owner` | text | → `teachers` |
| `title` | text, up to 80 | Class name |
| `cols`, `rows` | number, 1–12 | |
| `frontAtTop` | yes/no | |
| `students` | list of `{id, no, name}`, up to 500 | `id` is unique in the chart. `no` may repeat (C5) |
| `seats` | list of student `id` or empty, length `cols × rows` | Row by row from the front, as in `core.ts` today |
| `locked` | list of student `id` | Locked by the teacher, arranged before turns, or chosen by the student. Each one must have a seat |
| `allLocked` | yes/no | "Lock all seats" |
| `revision` | number | Goes up by 1 on every change. A change by the teacher must name the current one (R26) |
| `roundId` | text? | → `rounds`, the latest round |
| `deletedAt` | time? | When the teacher deleted it. It can be restored at any time (R50) |

When a chart was last changed is no field: Firestore keeps this time for every document by itself (ADR 0039).

**`rounds/{link}`** — one round of student turns. The document name is the 12-character random part of the class link.

| Field | Type | Meaning |
|---|---|---|
| `chartId`, `owner` | text | → `charts`, → `teachers` |
| `status` | `running` or `ended` | |
| `endReason` | text? | `finished`, `closed`, `teacher`, `locked` or `teacher_removed` |
| `openAt`, `closeAt` | time | |
| `limitSeconds` | number, 60–604800 | 1 minute to 7 days |
| `students` | list, in the chosen order, of `{studentId, no, code, misses, pick?}` | `no` is copied from the chart to show the student their own number. `pick` is `{row, col, at}`. No names here |
| `queue` | list of `{studentId, startAt}` | Waiting students only, earliest first |
| `tail` | time | End of the last planned period |

Wrong codes in a row are counted in the server's memory, not the database. A restart forgets them, which does no harm.

**What the schema cannot enforce, so the server does**
- A student sits in one seat at most, and every `id` in `seats` and `locked` is in `students`.
- One running round per chart. Starting a round reads and changes the chart in the same transaction, so two starts at once cannot both succeed.
- Codes are different within a round.

**Indexes:** Firestore's automatic one-field indexes cover every query, so none have to be made by hand. Indexing is switched off for `students`, `seats`, `locked` and `queue`, which are never searched.

**Choices behind it**
- **Locks** belong to students, not seats, so a locked student who is moved after a warning stays locked in the new seat. Taking them off their seat removes the lock. Unlocking everything clears only `allLocked` (R55).
- **Codes** are stored readable, because the teacher may need to print slips again from another computer (R39, R45). Only the server can read them.
- **Deleting** only sets `deletedAt` or `removedAt`. Nothing is erased, so an old class link says "closed" for good; see [0030](adr/0030-deleting-only-marks-a-record.md).

## Pages

Only files, at `https://seat.…`. The page asks the server for everything else.

| Address | Page |
|---|---|
| `/` | The teacher's charts, or one of them: `/#{id}` |
| `/admin` | The allowed list |
| `/sign-in` | Sign-in. The other teacher pages go here if nobody is signed in |
| `/c/{link}` | Student page |

## Server addresses

All at `https://api-seat.…`. Only the website above may use them from a browser.

| Who | Address | Does |
|---|---|---|
| Anyone | `GET /auth/config`, `POST /auth/google`, `POST /auth/sign-out` | What Google's button needs, signing in and out |
| Anyone | `GET /healthz` | Which version is running |
| Tests on this computer | `POST /dev/sign-in` · `POST /dev/clock` | Exist only in a program built with `-tags dev`, and only with the local test database |
| Teacher | `GET /me` | Who is signed in |
| Teacher | `GET, POST /charts` · `GET, PUT, DELETE /charts/{id}` · `POST …/restore` | List, create, open, save, delete, restore |
| Teacher | `POST /charts/{id}/lock` · `…/unlock` | Save and lock or unlock all seats |
| Teacher | `POST /charts/{id}/turns/check` | Every student's period and whatever is missing, without starting (R30) |
| Teacher | `POST /charts/{id}/turns` · `…/turns/cancel` · `…/turns/closing` · `…/turns/end` | Save and start, cancel a pick, set a later closing time, end. |
| Admin | `GET, POST, DELETE /teachers` | The allowed list only |
| Student | `POST /c/{link}/status` · `…/confirm` | Own period and seats, choose |

- Student addresses ignore teacher sessions, and teacher addresses ignore codes (R27).
- Teacher addresses check on every request that the JWT is valid, the email address is still allowed, and the chart is theirs. Someone else's chart answers "not found".
- Every change to an open chart names the `revision` the page shows. If the chart has moved on, the server answers 409 with the newest chart and changes nothing. The page says so, and asks the teacher to load the newest one (R26, [0036](adr/0036-one-revision-for-every-change.md)).
- Student answers never contain a name. The only student number in them is the student's own. Seats are sent only during the student's period, as "taken" or "empty" (R13, C6).
- All times in requests and answers are UNIX timestamps in seconds.

## Monthly cost

In US dollars, before tax, from Google's price pages on 2026-12-24. The amount of use is my assumption, so replace it if yours is different.

| | Small | Normal school | Very busy |
|---|---|---|---|
| Teachers | 5 | 20 | 60 |
| Rounds of student turns a month | 2 | 20 | 120 |
| Students choosing per round, 10 minutes each | 10 | 10 | 20 |
| Rounds on the busiest day | 1 | 4 | 20 |
| Database reads on the busiest day (50,000 free) | 10,000 | 37,000 | 370,000 |
| Machine: `e2-micro` and 30 GB disk | $0 | $0 | $0 |
| **Internet address (IPv4)** | **$3.65** | **$3.65** | **$3.65** |
| Firestore | $0 | $0 | up to $1.15 |
| Internet traffic | $0 | $0 | $0 |
| Cloudflare: the tunnel, and serving the website | $0 | $0 | $0 |
| **Total a month** | **about $3.65** | **about $3.65** | **about $5** |

The yearly fee for your domain is not included, because you already have it.

**The free tier does not cover the internet address.** Google gives the machine free for the whole month, but its address for only one hour, and then charges $0.005 an hour. Two ways to avoid that:

| | Cost for a normal school | Downside |
|---|---|---|
| **This plan:** `e2-micro` with a normal address | about $3.65 | – |
| `e2-micro` with only a newer IPv6 address | possibly $0, not yet checked | More setup, and anything that does not support IPv6 fails. Worth trying in the school trial, because it changes no code |
| Cloud Run, as in the previous version of this plan | about $0.25 | Not a dedicated machine. The first visit after a quiet time can be slow |

**Conditions for the free machine**
- One `e2-micro` per billing account. If you already run one on that account, this one is charged.
- A US region, and a *standard* disk of up to 30 GB. Other disk types are not included.
- Traffic uses Google's Standard network tier, where the first 200 GB a month are free.

**How sure this is:** I could not read the Oregon price for database reads, so the very busy column uses double the price Google shows first. It does not affect the other two.

**If strangers flood the site:** the machine's price does not grow. Cloudflare stands in front, and the server limits lookups of unknown links to 20 a second and refuses false sign-ins without asking the database, so even a flood lasting a whole month would add about $15–30 of database reads. The site could be slow meanwhile. A budget alert at $10 emails you early, but does not stop the spending.

## Steps

One pull request each, in this order. Every step passes lint, type check and all tests, and adds its wording in Traditional Chinese first, then English.

### 1. Move today's page to React

Nothing changes for teachers, except that this is where the folder version ends (C7), because React pages built this way do not open by double-click. Build a last copy first if you still want to hand one out.

- `src/app.ts` becomes React components in `src/teacher/`: room, class list, toolbar, class list window. `core.ts`, `i18n.ts`, `sheet.ts` and `style.css` stay.
- Vite replaces `build.ts` and builds to `dist/`. The Excel reader becomes a part that loads only when needed, as now.
- Charts still save in the browser until step 3.

**Done when** the existing browser tests pass with their checks unchanged: import, drag, swap, undo, keyboard, PDF, print, both languages, phone size and accessibility. Only the two tests about the folder itself are replaced.

### 2. Go server, sign-in and database

- `server/`: `main.go` and the packages `handler`, `usecase`, `repo`, `service` and `domain`; see [the guide](server-packages.md). Deleting only marks a record as deleted.
- Sign-in checks the token, that the email address is verified, and the allowed list. The admin comes from the `ADMIN_EMAIL` setting and cannot be removed.
- Only the website, named in `WEB_ORIGIN`, may read answers and make changes from a browser. The server has no pages.
- For development and tests, a program built with `-tags dev` allows sign-in without Google if `DEV_SIGN_IN=1`. It refuses to start like that unless it uses the local test database. The program on the real site is built without the tag and does not contain that sign-in; see [0029](adr/0029-test-sign-in-in-a-build-of-its-own.md).
- Go tests run against a local Firestore, which needs Java 25 (already on this computer). Tests set the clock by hand, so none of them wait. GitHub's checks gain Go, golangci-lint and Java. The Go on this computer is 1.22 and fetches 1.27 by itself.

**Done when** tests show that someone not on the list, a removed teacher and another teacher are each refused by every teacher address; an old copy cannot overwrite a newer one; a deleted chart, and a removed teacher with their charts, can be brought back; and a JWT that is expired, changed, or older than `createdAt` is refused.

### 3. Accounts, saving and locks on the website

- New screens: sign-in, my charts with new, open, delete and restore (R19), where deleted charts are in a section that starts closed (R50, [0046](adr/0046-deleted-charts-in-a-closed-section.md)), and the admin's allowed list (R51).
- Teacher pages go to `/sign-in` if nobody is signed in. Every page gets a strict content security policy, and only the sign-in page may contact Google. `npm run dev` runs the website and the server next to each other.
- Load from and save to the server. Add a save button, an "unsaved changes" note and a warning before closing (R25, R31).
- Refresh by itself when a newer copy exists and nothing is unsaved. Otherwise say so and offer the newest chart (R33).
- If the sign-in runs out while there are unsaved changes, keep the page as it is and offer sign-in in a new tab, so saving can be tried again.
- **Changing the class list** (R56 to R59): besides importing a list, the teacher can
  - add one student by number and name. A repeated number gives a warning but is allowed; the same number and name together is refused
  - delete one student, or several at once
  - clear the whole list, after a question that says how many students and seats are affected

  Deleted students leave their seats, and a locked one brings the usual warning (R9). Undo brings them back, and nothing changes in the account until the teacher clicks "save". The list cannot be changed while turns run or while all seats are locked (R42, R54).
- `src/core.ts`: "seat by number", "shuffle" and "clear seats" leave locked students where they are (R8). A new `lockedMoved(before, after)` lists locked students a change would move or unseat, so one check covers moving by hand, a smaller room and a new class list (R9). It compares row and column, because seat positions in the list change with the room's width even when nobody moves.
- Lock and unlock one selected student, without a question, because undo takes it back (R69, [0042](adr/0042-teacher-locks-one-student.md)).
- Ask before a student is moved onto a taken seat, in the same question as the one about locked seats (R70, [0045](adr/0045-taken-seat-asks-first.md)).
- Lock and unlock all seats, with a warning before unlocking. While locked, every tool that could move someone is off, including undo and the class list (R54).

**Done when** one test signs in on two "computers", saves on one, and sees the other refresh, or be refused if it has unsaved changes. Another adds, deletes, undoes and clears students, including one in a locked seat.

**Then try it at the school:** put this version on GCP with the first half of step 7, your domain and a sample class. Check that the school's network reaches it and that a school-managed Google account can sign in (C13, C14). If either fails, it is better to know before building the student part.

### 4. Turns on the server

- `server/domain/turns/` (new): the rules from "Turns need no timer", with no clock or database access. Its tests hold every timing example in the spec, plus the random-round check.
- `server/usecase/round.go` and `student_turn.go` (new): check, start, status, confirm, cancel, closing time and end, each as one transaction.
- Starting saves the chart, creates the round and locks everyone who is seated (R10, R32). It is refused if all seats are locked, there are too few empty seats, time is too short, the opening time has passed, or a selected student still has a seat.
- While turns run, saving and deleting that chart are refused. Locking all seats ends the turns (R42), and so does removing the teacher (R52).
- After five wrong codes in a row, that browser waits 30 seconds. Browsers are told apart by a random cookie, never by network address, because a whole school often shares one (R41). Failed lookups of links are limited to 20 a second. Links already seen working are not affected.
- After a round ends, students with a seat can still see it until the closing time (R40).

**Done when** tests cover each decisive edge example that involves the server, plus: a student code refused by every teacher address, two confirmations at the same moment, a confirmation while the teacher cancels, a cancelled code used again, a request that adds its own time, and a stop of several minutes that changes no period.

### 5. Teacher's side of turns

`src/teacher/turns/` (new), on the seating chart screen (R16):

- **Choose:** click students in the list or on the chart. Numbers show the order, and buttons move a student up, down or out. Ask before taking someone off a seat (R29, R37).
- **Set times:** opening, closing and a limit from 1 minute to 7 days. Every student's period is shown with its date before starting, so one at midnight is easy to see (R30).
- **Running:** who is choosing, who has chosen, missed or is waiting; cancel a pick, end early, set a later closing time. A notice appears when time is too short (R36).
- **Slips:** one printed slip per student with name, number, class link, code, period and a personal QR code (R64). Two buttons per student copy their own link and only the code (R39).
- When turns start, and again when they end, undo history is cleared (R55). PDF, print and language stay available while turns run.

**Done when** a browser test chooses students, sees their periods, starts, prints slips, cancels a pick and gets a new code, then ends the turns, and "shuffle" leaves the chosen seats alone.

### 6. Student page

For phones, tablets and computers.

- `src/student/` (new): its own small page, built separately, with no teacher code in it.
- Screens: enter code · not your turn yet, with the period · choose a seat, then confirm, with the time left · your seat · you missed it, with the second period · no more chances · code no longer works · choosing is closed · no connection.
- After the code is accepted, the page shows the student's own number and never a name (R60). A student without a number sees none.
- Seats are drawn the same way round as on the teacher's chart, with the same column and row numbers. They fit a phone screen, use the space on a large one, and work by touch, mouse and keyboard.
- The code box accepts pasting and ignores spaces. A student's own link, copied or scanned, enters the code without it (R63, R64).
- **Shared computers** (R65): the code is kept only while the page is open, never saved in the browser. A "use another code" button clears the screen for the next student. Reloading asks for the code again. A teacher signed in on the same computer makes no difference to this page (R27).
- The class link is short enough to type from a slip, for students at a computer.
- The time left and the opening of the seats follow the time the server sends, not the device's clock. A page changed to show the seats early still cannot choose, because the server refuses it (R68).
- Tests run at phone, tablet and computer size, in Chromium and in WebKit, the engine iPhone browsers use, with the accessibility check.

**Done when** one test with a teacher, a phone and a computer goes from start to PDF, including a missed period, a lost connection while confirming, and a page left open past closing. Another sets the device's clock forward and back, and the student still cannot choose outside their period. A third checks that no student answer contains a name or anyone else's number.

### 7. Google Cloud and launch

- `deploy/setup.sh`, which you run once. With Terraform ([0016](adr/0016-google-cloud-in-terraform.md)) it creates the database, the `e2-micro` machine with a standard disk and Standard network tier, and a service account that may only use the database. No web port is open, and maintenance goes through Google's sign-in.
- The Go server and Cloudflare's `cloudflared` run as system services. Security updates install by themselves and restart the machine at 04:00 Taiwan time when needed.
- `npm run deploy` builds on this computer, copies the new server over, restarts it and checks that it answers. If it does not, the previous version comes back. Otherwise the website goes to Cloudflare ([0026](adr/0026-website-on-cloudflare.md)). The last three versions are kept. An update stops the server for a few seconds.
- `docs/infra-setup-guide.md`: the parts done by hand, which are billing, the Google sign-in client, the admin email address, the budget alert, how to go back a version, and how to switch the site off.
- Terraform also makes the Cloudflare tunnel and points the server's address at it ([0018](adr/0018-cloudflare-in-terraform.md)). The guide says which Cloudflare features must be off. The tunnel's token and the JWT signing key are the only secrets. Both stay on the machine and never go into Git.
- `README.md`: rewritten for the hosted site, Go and React.

**Before the first real class list**
1. The domain and tunnel work, and Google sign-in accepts the address.
2. The site works on the school's network, on a school computer, and on an iPhone and an Android phone using mobile data (C13).
3. A school-managed Google account can sign in, if teachers will use one (C14).
4. A full rehearsal with a sample class and at least three students, one of them on a computer: one student misses their period, one pick is cancelled, and the machine is stopped for five minutes, after which every period is as planned.
5. Someone not on the allowed list has tried to sign in and was refused.
6. Google's billing page after the rehearsal agrees with the estimate above.

**If something goes wrong after launch:** one command goes back to the previous version, and saved charts stay. If the machine itself breaks, `setup.sh` makes a new one. While a class is choosing, the teacher can end the turns and seat the rest by hand.

## Where each requirement is built

| Step | Requirements |
|---|---|
| 1 React | None new. Everything teachers can do today keeps working |
| 2 Server and database | R17, R20, R26, R28, R49, R50 (deletion), R52 (sign-out, charts), R53, R67 |
| 3 Accounts, saving, locks | R8, R9, R18, R19, R25, R31, R32 (locks), R33, R50, R51, R54, R56 to R59, R67 (unsaved changes), R69, R70 |
| 4 Turns on the server | R1 to R7, R10 to R13, R21, R23, R24, R27, R32 (turns), R34, R35, R38, R40 to R48, R52 (turns), R62, R66, R68 |
| 5 Teacher's side of turns | R14 to R16, R22 (slips), R29, R30, R36, R37, R39, R55, R64 (slips) |
| 6 Student page | R3, R13, R22 (period), R24, R35, R40, R46 as the student sees them, R60, R61, R63 to R65, R68 |

## Good to know

- **The last pick:** when the last waiting student confirms, the turns end by themselves (R12). If that pick, or any other, turns out to be someone else's, the teacher then moves the student by hand (Q3).
- **Moved periods:** after a cancelled pick, printed slips show old times. The student page shows the new ones.
- **Interrupted student:** a cancelled pick shows on their screen within about 5 seconds. The server refuses their choice at once.
- **One machine:** when it is down, the whole site is down. Periods go on by the clock meanwhile (R66), so the teacher may have to help a student who lost their time.
- **Cloudflare or internet trouble:** if students cannot reach a server that is still working, it cannot tell, and periods keep running. The teacher can end the turns and start a new round.
- **Distance:** each request travels to Oregon and back, so expect a short delay of a fraction of a second. The trial will show how it feels.
- **Commits:** the checks before each commit will also start the Go server and the local database, so they need Go and Java and take a little longer.
- **The seating chart spec** still says charts stay in the browser and are saved automatically. Spec v14 replaces those points. I suggest a new version of it after launch.

Sources: [Google sign-in and email addresses](https://developers.google.com/identity/gsi/web/guides/verify-google-id-token) · [shortuuid](https://github.com/lithammer/shortuuid) · [Google free tier](https://docs.cloud.google.com/free/docs/free-cloud-features) · [internet addresses and traffic](https://cloud.google.com/vpc/network-pricing) · [Firestore prices](https://cloud.google.com/firestore/pricing) · [Cloud Run prices](https://cloud.google.com/run/pricing) · [Firestore data model](https://firebase.google.com/docs/firestore/data-model) · [Firestore document size](https://docs.cloud.google.com/firestore/native/docs/storage-size) · [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/)
