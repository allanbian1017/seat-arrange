# 0049: A pull request that changes only a look shows it in screenshots

- **Status:** Accepted, 2026-12-31. Supersedes the part of [0044](0044-videos-of-changed-steps.md) that lets changes of only wording, color or spacing say "N/A"
- **Decided by:** The user, in chat: a pull request includes screenshots when no video is needed. That a video is enough where one is needed, suggested by Claude (the agents coordinating the work). How to make, upload and renew screenshots, and that printed pages count, by Claude

## Context

A pull request that corrected how a button looks followed every rule and showed nothing: 0044 asks for videos when people do something different, and accepted "N/A" for the rest. No document mentioned screenshots.

## Decision

A pull request that visibly changes a page, or what it prints, shows it in its description.

- **Which:** if a teacher or student does something different, or gets a different result, a video, as in 0044. A change of only look, such as wording, color, size or spacing, is shown in screenshots before and after, also when the same pull request has videos of something else. A new page or part has no "before". What a video already shows needs no screenshot.
- **"N/A"** and why, only when nothing visible changes, such as documents, scripts or the inside of the server.
- **How they are made:** from the made-up data of the tests, or from a local page. Before and after with the same browser and window size, showing the changed part.
- **What is written:** one line above each, saying what it shows and the commit it was made from.
- **Where:** in the description, above the recording lines, so `npm run record` does not replace them. Uploaded with the GitHub CLI 2.99 or newer. Git holds no pictures. Put them in `recordings/`, which Git ignores, after any `npm run record`, which empties that folder. Take the description just before uploading, since the upload replaces all of it. In it, name the pictures as `![what it shows](recordings/before.png)`, the same path as `--attach`, and run the commands from the top folder, since some versions of the CLI look for them from there. Without the right to push, drag the pictures into the description in the browser instead. With no "before", leave out `before.png` and its `--attach`:

  ```sh
  mkdir -p recordings
  ```

  Put the pictures in that folder, then get the description:

  ```sh
  gh pr view --json body -q .body > recordings/description.md
  ```

  Add the lines and pictures to `recordings/description.md`, then upload:

  ```sh
  gh pr edit --body-file recordings/description.md --attach recordings/before.png --attach recordings/after.png
  ```

- **What they may show:** the repository is public, so made-up people only, and no real domain, address, project or client ID.
- **After a push:** if the look changed since they were made, make them again. If not, add to their lines that it is the same at the new commit.
- If they cannot be made, the pull request says why and stays a draft.

## Other options

- **Screenshots only when someone asks.** Less work, but the reviewer cannot ask about a change they do not know how to see.
- **Videos for every visible change.** One way for all, but a video cannot compare before and after, and a test would have to go through every changed look.
- **`npm run record` takes screenshots too.** Nobody would have to take them by hand. But it needs new tooling, and the old code to take the "before" from.
- **Screenshots in addition to videos.** The same change shown twice.

## Consequences

- The reviewer sees every visible change without starting anything.
- Screenshots are made by hand, the "before" from the old code, and nothing checks that they are there or current. If that is forgotten once, it becomes a check ([0035](0035-review-remarks-become-checks.md)).
- Uploaded pictures are public, like the videos.
