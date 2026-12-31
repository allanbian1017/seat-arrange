### Related Tickets

<!-- List a Jira ticket here when this PR implements its requirements or presents a plan to deliver them.
Use one bullet per ticket. Cite background tickets in "What was happening" when they help explain the change.
Omit this section if no tickets qualify.
- [PROJECT-123](https://allanbian.atlassian.net/browse/PROJECT-123)
- [PROJECT-456](https://allanbian.atlassian.net/browse/PROJECT-456)
-->

## TL;DR

<!-- 1–3 sentences summarizing the primary outcome and why it matters. -->

## What was happening

<!-- Brief context or problem statement before this change. Link any approved PRD/RFC/Plan/Issue. -->

## What this changes

<!-- Concise bullet list of key behavioral or structural changes (not a file-by-file changelog). -->
<!-- For assigned feature ACs, include concise before/after behavior here. -->

## Heads-up

<!-- Risk level (Low / Medium / High), breaking changes, migrations, rollout/rollback notes, or "Low risk. No breaking changes, migrations, or new dependencies." -->

## Tests

<!-- Exact automated commands run, pass/fail results, and tested head SHA. -->
<!-- For assigned feature ACs, map each ID to its proving check and observed status; list Deviations or None. -->

## User-flow recording

<!-- Needed when a page, or what it prints, visibly changes (ADR 0044, 0049).
Write "N/A" and why only when nothing visible changes, such as documents, scripts or the inside of the server.
If they cannot be made, say why and leave the pull request a draft.

A teacher or student does something different, or gets a different result: a video.
After each push, run: npm run record -- "name of the browser test that shows it"
It puts the newest videos between the two lines below. If no browser test shows the change, write one first.
What each video shows is listed above it, from the shows(page, '…') lines in the test.

A change of only look, such as wording, color, size or spacing: screenshots, before and after (a new page or part
has no "before"), same browser and window size, also when there are videos of something else.
What a video already shows needs none.
Above each, one line: what it shows and the commit it was made from. From the made-up data of the tests or a local page: made-up people only,
and no real domain, address, project or client ID. Put them here, above the two lines, not in Git. Put the pictures in recordings/, after any npm run record,
which empties it. Take the description just before uploading, as the upload replaces all of it. Run these from the top folder:
  mkdir -p recordings
Put the pictures in that folder, then get the description:
  gh pr view --json body -q .body > recordings/description.md
Add ![what it shows](recordings/before.png) and so on to that file. Then:
  gh pr edit --body-file recordings/description.md --attach recordings/before.png --attach recordings/after.png
With no "before", leave out before.png and its --attach.
Without the right to push, drag the pictures into the description in the browser.
After a push, make them again if the look changed; if not, add that it is the same at the new commit. -->

<!-- recording:start -->
<!-- recording:end -->
