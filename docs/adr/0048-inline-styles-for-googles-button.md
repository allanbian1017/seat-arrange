# 0048: The sign-in page allows inline styles, for Google's button

- **Status:** Accepted, 2026-12-31
- **Decided by:** The user reported the button. The rule, by Claude

## Context

On the real site Google's logo was several hundred pixels wide, and the button's text stood under it without any style. The sign-in page's security policy named the addresses in [Google's guide](https://developers.google.com/identity/gsi/web/guides/get-google-api-clientid#content_security_policy), but the guide leaves out that Google's script also writes styles into the page itself. With the real script, on 2026-12-31:

| Style | Without it |
|---|---|
| A `<style>` element with all the looks of the button | The logo is as wide as the page allows, and the text has no style |
| A `style` attribute in the logo, which cuts the "G" out of a colored square | The logo is a colored square |
| The stylesheet `https://accounts.google.com/gsi/style` | Nothing to see before signing in, but the script asks for it, and Google's guide names it |

The tests use a made-up Google script that had no styles, so they could not notice.

## Decision

- On `/sign-in`, and on no other page, `style-src` is `'self' 'unsafe-inline' https://accounts.google.com/gsi/style`.
- `script-src` stays as it is there: our own files and Google's one script. All other pages keep `style-src 'self'`.
- The made-up script in the browser tests styles its button in the same three ways. The test fails if one of them has no effect or the browser reports an error. A unit test holds the policy of every page word for word.

**What this allows that was blocked before:** if someone found a way to put their own HTML into the sign-in page, they could now also style it, for example to cover the page with something false. That is acceptable here:

- Our page shows only fixed texts of our own. Nothing in it comes from an address, a teacher or a student, so there is no known way in. Google can show a teacher's name on its button, but in a frame of its own, which our page's styles cannot reach.
- Scripts written into the page are still blocked. So are stylesheets, pictures and fonts from other addresses, which styles could use to send out what they find in a page.
- Google's script, which we trust to run there, could already change how anything on the page looks.

## Other options

- **Only `<style>` elements (`style-src-elem`), with `style` attributes still blocked.** Narrower, and tried: the button gets its size, but the logo is a colored square. Safari before 26.2 also [ignores this directive](https://github.com/mdn/browser-compat-data/blob/main/http/headers/Content-Security-Policy.json). Naming `style-src-elem` and `style-src-attr` and allowing both would be the same as the rule chosen.
- **Hashes of Google's styles.** The narrowest, but Google changes its script without notice, and the button would break again. The styles already differ between Firefox and the other browsers. The attribute also needs `'unsafe-hashes'`.
- **A nonce.** It has to be [new for each answer](https://www.w3.org/TR/CSP3/#security-nonces), and this page is a file that Cloudflare hands out, so a program of ours would have to run for each visit. Google's script does pass a nonce on to its `<style>` element, but a nonce [never covers attributes](https://www.w3.org/TR/CSP3/#match-element-to-source-list), so the logo would still be wrong. A fixed nonce in a public file protects nothing.
- **Without Google's stylesheet,** as the button looks the same before signing in. The browser would report a blocked file at each visit, against Google's guide.
- **No button from Google.** Google gives a page this token only through its button, or through [One Tap](https://developers.google.com/identity/gsi/web/guides/features), a window that opens by itself. That is another way to sign in, and Google does not show it to everyone. A button of our own would need a sign-in that changes the server too.

## Consequences

- The button looks right in Chromium, WebKit and Firefox with Google's real script. If Google changes these styles, the page still allows them.
- If the sign-in page ever shows text from outside, such as a message from its address, this decision has to be looked at again.
- The tests know only the ways of styling that Google uses today. They do not notice if Google needs a new address.
- [0025](0025-website-and-api-apart.md) stays as it is: the website is still only files.
