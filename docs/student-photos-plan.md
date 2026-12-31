# Plan: student photos in the class list

How to build [Spec v4 · c752566d](student-photos-spec.md).

**Status:** approved by the user together with Spec v3, in chat on 2026-12-31. Spec v4 only corrects the name of the hosting guide. Nothing is built yet. Merging and deploying need approvals of their own.

## Context

Teachers want to put faces to names. Each student in the class list gets a camera icon that takes their photo, an image icon that shows it, and a default picture if there is none. All twelve questions of Spec v1 are answered, Q2 to Q12 as recommended. For Q1 you said that the school already agreed, so permission no longer holds up the merge.

Two of your answers change earlier decisions: photos are **really erased** (until now nothing is), and they are saved **at once**, outside "save", undo and the check for old copies.

## Order

- Start from `main` after the TypeScript guide pull request, because both change `src/teacher/`. Pull request #13, the hosting setup, is already merged.
- No new cloud resource, no Terraform change, no new cost expected. The site is already online, so the feature reaches teachers with an ordinary `npm run deploy`. In `deploy/`, only the removal script changes (pull request 1, step 7).
- Two pull requests, one on top of the other: **1. server**, **2. page**. Together they would be too much to review at once. The first changes nothing that a teacher sees.

## How it works

- **A photo is a database record of its own,** `photos/{photoId}`, with `chartId`, `studentId` and the JPEG. Every photo gets a new random ID, so a retaken photo is never confused with the old one.
- **The chart record lists its photos** in a new field `photos` (`studentId`, `photoId`). So the page knows who has a photo without extra database reads.
- **Every change to photos is one transaction** that reads the chart, changes the list, and adds or erases the photo records. Two computers, or a save at the same moment, cannot leave a photo that belongs to nobody.
- **Taking a photo does not raise the chart's `revision`,** so it never makes unsaved changes on another computer invalid.
- **The page gets a photo as JSON** through the API, like everything else, and keeps it only in memory. The page's security rules stay as they are.

| Address (signed-in teacher, own chart, not deleted) | Does |
|---|---|
| `POST /charts/{id}/photos` with `studentId`, `name`, `jpeg` | Keeps a photo and erases the student's earlier one. Refused if the saved list has no such student with this name |
| `GET /charts/{id}/photos/{photo}` | The photo |
| `DELETE /charts/{id}/photos/{photo}` | Erases it. Doing it twice is no error |

## Pull request 1: server and decisions

1. **Decisions:** three ADRs with the next free numbers: photos as records of their own; photos are really erased (supersedes part of 0030); photos outside the revision (an exception to 0036). `docs/student-seat-choice-spec.md` becomes v15, where C6, C12, R25, R26 and R50 point to these exceptions.
2. **`server/domain/photo.go`:** `Photo`, `PhotoUsecase`, and the check that it is a JPEG of 480 × 480 dots and at most 200 KB. `domain/chart.go`: `Chart.Photos`, outside `Content`, so a page can never send the list itself.
3. **`server/usecase/photo.go`:** save, open and erase, using `ownChart` in `usecase/chart.go`. In the same file, `adopt` also erases the photos of students who left or whose name changed. "Save", "lock", "unlock" and "start turns" all go through it. `Charts.Delete` erases all photos of the chart.
4. **`server/repo/`:** `photo_model.go`, a reader for one photo, and `SavePhoto` and `ErasePhoto` on `Tx`. `ErasePhoto` is the server's only way to erase anything. `ChartsOf` also reads the list of photos.
5. **`server/handler/photo.go`** and `routes.go`. The answer for a chart gets `photos`, and the list of charts the number of photos in each.
6. **Guides:** `AGENTS.md`, `docs/server-packages.md` and `docs/infra-setup-guide.md` say today that nothing is ever erased. The last one also gets how long a copy of an erased photo can survive at Google. The schema and the addresses in `docs/student-seat-choice-plan.md` are updated too.
7. **`deploy/remove.sh`:** it deletes the database only if that holds nothing but `charts`, `rounds` and `teachers`, so the first saved photo would make it refuse. `photos` joins that list, and the sentence that says what will be deleted names the photos. `tests/unit/remove.test.ts` shows that a database with photos is accepted and one with an unknown collection is still refused. ADR 0050 names only the three, so the ADR about photos as records adds the fourth.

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
| Fast Node tests (`tests/unit`) | 10% | `losingPhotos`: left, renamed, new number, undo. The removal script accepts photos and still refuses an unknown collection |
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
