# 0038: Tests read the printed QR codes back

- **Status:** Accepted, 2026-12-29
- **Decided by:** Claude, after a remark in the review of pull request #11

## Context

The page draws the QR codes on the slips itself (ADR 0013). The test compared only the text the drawing was made from. It still passed when the drawing was empty.

## Decision

The browser test takes a picture of each QR code as it is printed, and reads it with the npm package `jsqr`. It has to give the student's own link.

## Other options

- **`BarcodeDetector`, built into browsers.** Needs no package, but Chromium does not have it on Linux, where the checks on GitHub run.
- **Comparing the squares with the ones `qrcode-generator` gives.** It would not notice a missing white edge, a wrong colour or a code that is too small.

## Consequences

- One more package for development: Apache 2.0 licensed, with no packages of its own. It is never part of the website.
- It has had no new version since 2021. If it stops working, only this test is affected.
- A test cannot tell whether a real printer and phone manage. Print one page and scan it before the first real use.
