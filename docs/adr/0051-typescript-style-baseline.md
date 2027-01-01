# 0051: A first TypeScript style baseline, inspired by Google's guide

- **Status:** Accepted, 2027-01-01
- **Decided by:** The user. In chat on 2026-12-29: take Google's [TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html), not Airbnb's, and check it through Biome. On 2027-01-01, [in the pull request](https://github.com/allanbian1017/seat-arrange/pull/31#issuecomment-8272661068): a bounded baseline that grows, with no claim to cover the guide. Which rules are in it, by Claude (the coordinating agent named the first ones)

## Context

The server follows a written guide (Uber's, see `AGENTS.md`); the TypeScript followed none. [0035](0035-review-remarks-become-checks.md) asks for a program to find what it can.

Google's guide and Biome do not meet one to one. Many rules match only part of a sentence of the guide, or refuse more than it does, so "every rule the guide could stand for" has no clear end. Three reviews each found further candidates.

## Decision

The rules in `biome.json` are the project's first TypeScript style baseline. Google's guide is where they come from, not a list of what is checked: code that passes lint may well go against the guide.

Beside what `recommended` already did, `biome.json` turns these on as errors:

- **Modules:** `noDefaultExport`, `noNamespace`, `noCommonJs`, `noTripleSlashReference`, `useImportsFirst`
- **Declarations and functions:** `noVar`, `useSingleVarDeclarator`, `useConsistentFunctionStyle` (arrow functions allowed), `noInvalidThis`, `noUselessThisAlias`, `useSpreadOverApply`
- **Classes and types:** `useConsistentMemberAccessibility`, `useReadonlyClassProperties`, `noUselessConstructor`, `useConsistentTypeDefinitions`, `noInferrableTypes`
- **Values:** `useTemplate`, `noMultilineString`, `noOctal`, `noImplicitCoercions` (`!!` allowed), `noExtraBooleanCast`, `useArrayLiterals`, `noNewArray`, `noObjectConstructor`, `useConsistentBuiltinInstantiation`
- **Control and errors:** `useDefaultSwitchClause`, `noForEach`, `useForOf`, `useGuardForIn`, `noEmptyBlockStatements`, `useThrowNewError`, `useThrowOnlyError`, `usePromiseRejectErrors`
- **What not to use:** `noExtendNative`, `noImpliedEval`, `noSubstr`

Deliberate exceptions:

- `vite.config.ts`, `playwright.config.ts` and `tests/setup.ts` must have a default export, because Vite and Playwright read it. `noDefaultExport` is off for these only.
- `noNonNullAssertion` stays off in `tests/`, as before this decision.

Stricter than Google's guide, and kept for one simple rule over a judgement each time:

- The guide allows `forEach`. `noForEach` refuses it with a function written there that takes fewer than two parameters. A named function passed to it, and a function with a second parameter, pass.
- The guide asks for template literals over *complex* concatenation. `useTemplate` refuses `+` between a text written out and a value, however short.
- The guide's rule about empty blocks is for `catch`. `noEmptyBlockStatements` refuses any empty block without a comment.

## Adding a rule

- A rule is added when a defect, a recurring review comment or an agreed convention justifies it. That the guide has a sentence for it is not enough, and a missing rule is no defect.
- A problem of correctness or security is acted on whatever the style covers.
- The rules in Biome's `nursery` group are looked at again when Biome is upgraded: a new version may change or move them. Here these are `useConsistentFunctionStyle`, `noExtendNative`, `noImpliedEval`, `noInvalidThis`, `noNewArray`, `noObjectConstructor`, `noOctal`, `noTripleSlashReference` and `usePromiseRejectErrors`. The lock file holds the version.

## Not in the baseline

- `useErrorCause`: the guide does not ask for a cause, and the rule would have changed what `Refused` in `src/api.ts` holds.
- Refusing `parseInt` and `parseFloat`: changing the one use would change what a typed text is read as.
- `noMisusedSpread`: also refuses `[...text]`, which `src/sheet.ts` uses to go through characters.
- `useBlockStatements`: the guide lets an `if` on one line have no braces, and Biome cannot make that exception.
- `useNamingConvention`: its rules are not the guide's.
- Biome's formatter: it would change nearly every file.
- `useConsistentArrayType`: it refuses `Array<Map<string, number>>`, which the guide asks for.
- `useExplicitType`: it finds hundreds of places.
- `noMutableExports`: `tests/site.ts` gives each browser test the address of its server through an `export let`.
- Parameter properties, which the guide prefers: `erasableSyntaxOnly` in `tsconfig.json` does not allow them.
- Named by the last review and left for when there is a reason: `noThisOutsideOfClass`, `noInvalidRemoveEventListener`, `noDeprecatedImports`, `noUnsafeTypeAssertion`, `noUselessTypeAssertion`, `useParseIntRadix`, `noUselessRename`, `useLiteralKeys`, `noForIn`, `noUnsafePlusOperands`, `noPromiseExecutorReturn`.

Two of these were looked at for what they would find today (Biome 2.6.12):

- **Deprecated imports:** four imports of React's `FormEvent`, which `@types/react` 19.3.4 marks deprecated because no such event exists. It is a type only, so nothing changes in the running program. If a later version of the types removes it, the type check fails at the upgrade, and the fix is to name another event type.
- **Type assertions** (`noUnsafeTypeAssertion`, 42 findings; 25 are in `scripts/` and `tests/`). Of the 17 in `src/`, 9 take the server's answer to be of the expected type, 1 is the stored language, checked before it is used, and 7 are about values the page made itself. Imported class lists pass through none. The answers come from our own server, which sends the fields that the page reads with each refusal, and which has to keep working with the website before it. A wrong shape would be a bug of the server and could break the page, but would not run anything or save anything unchecked. No defect found.

## Other options

- **Airbnb's guide.** Well known, but written for JavaScript, so it says nothing about types. The user chose Google's.
- **ESLint with Google's own settings (`gts`).** Closer to the guide, but a second linter beside Biome, with its own settings and dependencies.
- **Map every rule of the guide to Biome.** More complete, but large, still full of judgement calls, and never finished.

## Consequences

- `npm run lint` refuses the mistakes these rules find, in the editor too.
- Much of the guide rests on review, or on nothing.
