# 0044: A pull request that changes what people do shows it in short videos

- **Status:** Accepted, 2026-12-30. Adds to [0043](0043-evidence-driven-verification.md). Saying "N/A" for changes of only wording, color or spacing is superseded by [0049](0049-screenshots-of-changed-looks.md)
- **Decided by:** The user, in chat: what the videos are for, when they are needed, one command that replays a browser test, keeping them only in the pull request, making them again after every push, and saying what each one shows. How the command works, by Claude

## Context

Tests show that a changed journey works, but not what it is like for a teacher or a student. Until now the reviewer had to start the site and go through the steps to see it.

## Decision

- **When:** a teacher or student does something different, or gets a different result, such as a new button, dialog, message or order of steps. Not for changes of only wording, color or spacing. The pull request then says "N/A" and why.
- **How:** `npm run record -- "name of a browser test"` replays that test, films everyone in it, each in the size of their screen, and marks where they click. If no browser test goes through the changed steps, the same pull request adds one.
- **What they show** is written above each video, as a short list of what that person does, in the order it happens. The test says it itself, with `shows(page, '…')` before each part, so it is still right when the videos are made again. The command refuses a video without one.
- **Where:** in the description of the pull request, uploaded with the GitHub CLI. Git holds no videos.
- **After every push,** whoever pushed runs the command again. It replaces the earlier videos in the description, and names the commit. It refuses to run if something is not pushed yet.
- For a corrected mistake, only the corrected steps are shown. The test that failed before proves the mistake.
- If the videos cannot be made, the pull request says why and stays a draft.
- They only ever show the made-up people of the tests, on the test database.
- Nothing checks yet that the videos are from the newest commit. If that is forgotten once, it becomes a check ([0035](0035-review-remarks-become-checks.md)).

## Other options

- **Recording the screen by hand.** It can show anything, but differs each time, and has to be done again after every push.
- **Scripts only for showing a journey,** with pauses and captions. Nicer to watch, but one more thing to keep working next to the tests.
- **Writing what a video shows in the pull request, or after the command.** It could speak of this change only, but would have to be written again, or checked, after every push.
- **GitHub makes the videos.** Nobody could forget them. But the job that may write to pull requests runs no code from them ([0010](0010-coverage-of-all-tests.md)), and it would have to be told which test to film.
- **Videos in Git, or in a release.** Each set is larger than the whole repository, or is kept in a place of its own that needs tidying up.
- **Before and after.** The test stops halfway in the old code, so the first video would too.

## Consequences

- The reviewer sees the change in under a minute, without starting anything.
- Videos show only what a test does. What no test does cannot be seen.
- The time limits of tests are longer while filming, because each click is shown for half a second. A test that needs more time than others says `test.slow()`, not a number of seconds, or filming could exceed it.
- Recording needs version 2.99 or newer of the GitHub CLI, and the right to push. GitHub takes videos of up to 10 MB.
- The repository is public, and so are the videos. Once a video is replaced, the public can no longer open it, but GitHub still keeps it for the owner of the repository.
