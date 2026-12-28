# 0005: Google email address and JWT for teachers

- **Status:** Accepted, 2026-12-24. The 30 days in the consequences are superseded by [0030](0030-deleting-only-marks-a-record.md)
- **Decided by:** the user, in chat (Spec v8, Q24 and Q26)

## Context

Only teachers on a list kept by the admin may use the site. A teacher who is removed must be signed out at once (R52).

## Decision

- Check Google's signed token, then compare its verified email address with the allowed list. The Google account ID is not stored.
- Keep the teacher signed in with our own JWT, in a cookie that page code cannot read, for 12 hours. There is no session store.
- Read the teacher's entry in the allowed list on every request. Refuse a JWT issued before that entry was added.

## Other options

- **A session store.** Signing out would end a session everywhere, but it means one more collection and one more read per request.
- **A JWT without checking the list.** A removed teacher could keep working for up to 12 hours.
- **Storing the Google account ID.** Google recommends it, because an email address can change or be given to someone else. The user chose the simpler check.

## Consequences

- Removing a teacher works at once, without a session store.
- Signing out only deletes the cookie on that computer. A stolen copy works until its 12 hours end or the teacher is removed.
- If a former teacher's address is given to someone else while it is still allowed, that person sees the old charts. The admin should remove teachers who leave and wait 30 days before allowing the address again.
- Teachers should use Gmail or Google Workspace addresses. Google does not vouch for the current owner of any other address.
- The signing key is a secret that stays on the machine. Replacing it signs everyone out.
