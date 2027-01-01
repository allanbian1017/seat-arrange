# Plan: student photos in the class list

How to build [Spec v4 · c752566d](student-photos-spec.md).

**Status:** approved by the user together with Spec v3, in chat on 2026-12-31. Spec v4 only corrects the name of the hosting guide. [Cost](#cost) and the change to `deploy/remove.sh` were added afterwards, for the user's review of pull request #26. Nothing is built yet. Merging and deploying need approvals of their own.

## Context

Teachers want to put faces to names. Each student in the class list gets a camera icon that takes their photo, an image icon that shows it, and a default picture if there is none. All twelve questions of Spec v1 are answered, Q2 to Q12 as recommended. For Q1 you said that the school already agreed, so permission no longer holds up the merge.

Two of your answers change earlier decisions: photos are **really erased** (until now nothing is), and they are saved **at once**, outside "save", undo and the check for old copies.

## Order

- Start from `main` after the TypeScript guide pull request, because both change `src/teacher/`. Pull request #13, the hosting setup, is already merged.
- No new cloud resource and no Terraform change. Normal use adds no cost, and heavy use about US$0.60 a month ([Cost](#cost)). The site is already online, so the feature reaches teachers with an ordinary `npm run deploy`. In `deploy/`, only the removal script changes: it deletes the whole database, whatever is in it (pull request 1, step 7).
- Two pull requests, one on top of the other: **1. server**, **2. page**. Together they would be too much to review at once. The first changes nothing that a teacher sees.

## How it works

- **A photo is a database record of its own,** `photos/{photoId}`, with `chartId`, `studentId` and the JPEG. Every photo gets a new random ID, so a retaken photo is never confused with the old one.
- **The chart record lists its photos** in a new field `photos` (`studentId`, `photoId`). So the page knows who has a photo without extra database reads.
- **Every change to photos is one transaction** that reads the chart, changes the list, and adds or erases the photo records. Two computers, or a save at the same moment, cannot leave a photo that belongs to nobody.
- **Taking a photo does not raise the chart's `revision`,** so it never makes unsaved changes on another computer invalid.
- **The page gets a photo as JSON** through the API, like everything else. It fetches one at the first hover, tap or Enter, and keeps it only in memory, until the page is closed or reloaded or the photo is erased. So looking at it again fetches nothing. The page's security rules stay as they are.

| Address (signed-in teacher, own chart, not deleted) | Does |
|---|---|
| `POST /charts/{id}/photos` with `studentId`, `name`, `jpeg` | Keeps a photo and erases the student's earlier one. Refused if the saved list has no such student with this name |
| `GET /charts/{id}/photos/{photo}` | The photo |
| `DELETE /charts/{id}/photos/{photo}` | Erases it. Doing it twice is no error |

## Cost

**Traffic for photos costs nothing in normal or heavy use. Heavy use adds about US$0.60 a month for the database.** Prices are in US dollars, before tax, from Google's pages on 2027-01-01. The amount of use is my assumption, so replace it if yours is different.

| A month with 22 school days | Normal | Heavy | Free | Beyond that |
|---|---|---|---|---|
| Teachers | 20 | 60 | | |
| Photos fetched, per teacher and day | 100 | 300 | | |
| Photos stored | 2,400 (3 classes of 40 each) | 12,000 (5 classes of 40 each) | | |
| **Traffic from the server to the pages** | 11 GiB | 101 GiB | 200 GiB a month | $0.085 per GiB |
| Traffic to the server: taking photos | $0 | $0 | all of it | – |
| Database reads a day, 3 for each photo | 6,000 | 54,000 | 50,000 a day, for the whole site | $0.03 per 100,000 |
| Storage | 0.5 GiB | 2.3 GiB | 1 GiB, for the whole site | $0.15 per GiB a month |
| **Added cost a month** | **$0** | **about $0.60:** reads $0.36, storage $0.20, writes under $0.01 | | |

- **Size:** every photo is counted at the limit of 200 KB, which is 267 KB as text in JSON. Real ones are usually smaller.
- **Photos fetched, not looked at:** opening all 40 photos of a class counts as 40, once for each visit to the page.
- **The 200 GiB** belong to the network tier that `deploy/terraform/main.tf` sets, "Standard". It is priced by where the machine is, not by where the data goes, so sending everything to Cloudflare changes nothing. The 1 GB of the free machine does not matter here: Google says that its "Always Free" limits do not apply to this tier. The 200 GiB are for the whole billing account, so other projects on it use them too.
- **Everything else the site sends** counts as well. The longer list of photos in each chart adds about 4 GiB in heavy use, if 60 pages are open eight hours a day.
- **Reads:** the teacher, the chart and the photo. The heavy column counts all of them as paid, because the [estimate for a very busy site](student-seat-choice-plan.md#monthly-cost) already uses up the free ones on its busiest day. In normal use it has 37,000 a day, so photos bring that to 43,000, still free.
- **Taking a photo:** two reads and two writes, and one deletion if it replaces another. Of these, 20,000 writes and 20,000 deletions a day are free. Beyond that, 100,000 cost $0.09 and $0.01.
- **Between the database and the machine** traffic is free, because both are in Oregon.
- **If there is more:** the free traffic lasts for about 780,000 fetched photos a month, twice the heavy column. After that, each further 1,000 cost about 2 cents. Storage grows until charts are deleted: each further 5,000 photos cost about $0.15 a month.

**Not confirmed:** Cloudflare's page says that the tunnel is available on all plans. I found no price or limit for its traffic there. What the site uses today is also an estimate; I did not look at Google's bill.

Sources: [network tiers](https://cloud.google.com/network-tiers/pricing) · [traffic](https://cloud.google.com/vpc/network-pricing) · [Firestore](https://cloud.google.com/firestore/pricing), prices for Oregon · [free tier](https://docs.cloud.google.com/free/docs/free-cloud-features) · [how Firestore counts storage](https://docs.cloud.google.com/firestore/native/docs/storage-size) · [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/)

## Pull request 1: server and decisions

1. **Decisions:** three ADRs, 0052 to 0054: photos as records of their own; photos are really erased (supersedes part of 0030); photos outside the revision (an exception to 0036). A fourth, 0059, belongs to step 7. `docs/student-seat-choice-spec.md` becomes v15, where C6, C12, R25, R26 and R50 point to these exceptions.
2. **`server/domain/photo.go`:** `Photo`, `PhotoUsecase`, and the check that it is a JPEG of 480 × 480 dots and at most 200 KB. `domain/chart.go`: `Chart.Photos`, outside `Content`, so a page can never send the list itself.
3. **`server/usecase/photo.go`:** save, open and erase, using `ownChart` in `usecase/chart.go`. In the same file, `adopt` also erases the photos of students who left or whose name changed. "Save", "lock", "unlock" and "start turns" all go through it. `Charts.Delete` erases all photos of the chart.
4. **`server/repo/`:** `photo_model.go`, a reader for one photo, and `SavePhoto` and `ErasePhoto` on `Tx`. `ErasePhoto` is the server's only way to erase anything. `ChartsOf` also reads the list of photos.
5. **`server/handler/photo.go`** and `routes.go`. The answer for a chart gets `photos`, and the list of charts the number of photos in each.
6. **Guides:** `AGENTS.md`, `docs/server-packages.md` and `docs/infra-setup-guide.md` say today that nothing is ever erased. The last one also gets how long a copy of an erased photo can survive at Google. The schema, the addresses and the monthly cost in `docs/student-seat-choice-plan.md` are updated too.
7. **`deploy/remove.sh`** deletes the whole database with everything in it. Today it refuses if there is anything besides `charts`, `rounds` and `teachers`, so the first saved photo would stop it.
   - That check goes, and the script keeps no list of names. So neither photos nor anything added later needs a change here.
   - The question before the project ID is typed says that everything in the database is deleted, and names the collections that are there. The names come from the call the script already makes. If there are more than one answer holds, it says so and goes on. If the call fails, the script still stops before it deletes anything.
   - Everything else stays: the typed project ID, and the checks that the project, the database, the tunnel and the Worker are this site's.
   - `tests/unit/remove.test.ts` shows that a database with photos and an unknown collection is accepted and both names are shown, that a longer list is no reason to refuse, and that a failing call still stops the script.
   - ADR 0059, decided by the user in the review of pull request #26, supersedes only the part of 0050 about the three collections. 0050 gets a note in its status, and `docs/infra-setup-guide.md` says that everything in the database goes.

## Pull request 2: page

1. **`src/teacher/Roster.tsx`:** each line keeps its button as it is, with two icon buttons **beside** it. `data-student` stays on the first one, so dragging (`useDrag.ts`), selecting, keyboard focus and `title` do not change.
2. **`src/teacher/Photo.tsx`** (new): the image icon with its pop-up picture, by mouse, tap or Enter, and the drawn default picture.
3. **`src/teacher/CameraDialog.tsx`** and **`camera.ts`** (new): the window, starting and stopping the camera, cutting the picture to a square JPEG, and telling apart why a camera does not work. It asks for the back camera and never for sound. "Delete photo" is in this window.
4. **`src/core.ts`:** `losingPhotos`, the students whose photo the next save would erase. `useSaving.ts` asks the question with `useAsk` before "save", "lock all seats" and "start turns". `Charts.tsx` says it in the question before deleting a chart.
5. **`src/teacher/useChart.ts`, `useSaving.ts`:** the list of photos is updated by each answer, also if the revision is the same. A check that was already on its way cannot bring back an older list.
6. **`src/i18n.ts`** in Chinese and English, `src/style.css`, `src/api.ts`, `README.md`.

## Checks

Run for each pull request: `npm run lint`, `npm run check`, `npm run build`, `make -C server lint`, `npm test`, and `npm run test:coverage` for changed code. All tests run offline, with drawn pictures.

| Kind | About | Proves |
|---|---|---|
| Fast server tests with mocks | 60% | Who may save, see and erase; refused for another teacher, a deleted chart, a student not in the list or with another name; allowed during turns and when locked; which photos a save, a lock, starting turns and deleting a chart erase; that a refused or outdated save erases nothing; picture too large or no JPEG; student answers hold no photo |
| On the local Firestore | 15% | Photo and list change together; a photo leaves the revision alone; taking a photo while another save deletes that student leaves nothing behind; erasing 500 at once |
| Fast Node tests (`tests/unit`) | 10% | `losingPhotos`: left, renamed, new number, undo. The removal script accepts and names every collection, and stops if it cannot read them |
| Browser | 15% | The journey: take, look, reload, retake, delete. A replaced list asks and then erases. Camera refused, missing or in use. A failed upload keeps the photo. Touch and keyboard. Dragging from a line still works. Accessibility, and three screen sizes |

- The browser tests replace the camera with a drawn, moving face, so they do not depend on a real one.
- **Videos** (ADR 0044) for pull request 2: the whole journey, and the replaced list.
- **One check by hand, before real use:** a real camera on an iPad and on a school computer. No automatic test can show how these ask for permission. You can do it on the real site once this is deployed there, with a drawing in front of the camera. An iPad cannot test it on a local copy, because the camera needs https.
- Then a fresh, read-only review of the exact commit against Spec v4. I fix what blocks, and have the new commit reviewed again. I stop at your review.

## Risks

- **Going back to an older version of the site after photos exist.** The older server does not know the list of photos. If a teacher then saves a chart, its photos are no longer shown, but stay in the database until someone erases them by hand. The pull request and `docs/infra-setup-guide.md` will say so.
- **A photo taken on another computer in the last 30 seconds** may be erased without the question, if this page deletes that student and saves before it hears of the photo.
- **Erasing up to 500 photos in one step.** Google's current pages name no limit for this, but older ones said 500 records. If Google refuses, nothing is saved or erased, and the teacher can delete students in smaller groups.
- **Narrow class list.** Two more icons leave less room for names, which are cut off earlier. The full name still shows on hover, and the column can become a little wider.
