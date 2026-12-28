# 0007: Full `shortuuid` student codes

- **Status:** Accepted, 2026-12-24. Erasing codes after the closing time is superseded by [0030](0030-deleting-only-marks-a-record.md)
- **Decided by:** the user, in chat (Spec v8, Q19). The plan chose readable storage and the short link

## Context

A private code is the only thing that shows whose turn it is. Students do not sign in, and some may try to guess a classmate's code.

## Decision

Each code is a full 22-character `shortuuid`. Chart names use the same. The class link uses 12 characters from the package with our own alphabet.

## Other options

- **8 characters from the same package.** Much quicker to type, and still hard to guess with a wait after wrong tries. The user preferred codes that nobody would even try to break.
- **Student numbers as codes.** Classmates may know them.

## Consequences

- Guessing is hopeless. The 30-second wait after five wrong codes stays as a second barrier (R41).
- Codes are slow to type, and capital letters matter. Slips carry a personal QR code that fills the code in, pasting works, and spaces are ignored (R63, R64).
- A long code does not help if it is lent or stolen. The teacher can cancel the pick and give a new code.
- Codes are stored readable, so the teacher can print slips again from another computer. Anyone with access to the project's data can read them until they are erased after the closing time.
- The link uses the *last* characters of a `shortuuid`. In a test of a million, the first ones were not evenly random.
