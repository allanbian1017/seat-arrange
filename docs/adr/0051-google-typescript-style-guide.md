# 0051: TypeScript follows Google's style guide, checked by Biome

- **Status:** Accepted, 2026-12-31
- **Decided by:** The user, in chat on 2026-12-29: Google's [TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html), not Airbnb's, checked through Biome. Which rules stand for it, and what is left out, by Claude (the coordinating agent named the first ones)

## Context

The server follows a written guide (Uber's, see `AGENTS.md`); the TypeScript followed none. [0035](0035-review-remarks-become-checks.md) asks for a program to find what it can.

## Decision

TypeScript follows Google's guide. `biome.json` turns on, as errors, the rules of Biome 2.6 that stand for one of its rules and were not already on through `recommended`:

| Guide | Rules |
|---|---|
| No default exports | `noDefaultExport` |
| Template literals over concatenation | `useTemplate` |
| Every `switch` has a `default` | `useDefaultSwitchClause` |
| Do nothing with a caught error only with a comment that says why | `noEmptyBlockStatements` |
| Prefer `for…of` | `noForEach`, `useForOf`, `useGuardForIn` |
| No function expression kept in a variable | `useConsistentFunctionStyle`, allowing arrow functions |
| No `this` where there is nothing for it to mean | `noInvalidThis` |
| Spread, not `.apply()`; no line continuations; no empty constructors | `useSpreadOverApply`, `noMultilineString`, `noUselessConstructor` |
| Imports before the code; no `/// <reference>` to other files | `useImportsFirst`, `noTripleSlashReference` |
| No leading zeros in numbers; no deprecated features | `noOctal`, `noSubstr` |
| No `const self = this`; no `!!` where a condition converts by itself | `noUselessThisAlias`, `noExtraBooleanCast` |
| Do not change built-in types; no code from strings | `noExtendNative`, `noImpliedEval` |
| No `namespace`, `require` or `var`; one variable per declaration | `noNamespace`, `noCommonJs`, `noVar`, `useSingleVarDeclarator` |
| No `Array` or `Object` constructor; `new` for errors and not for `String`, `Number`, `Boolean` | `useArrayLiterals`, `noNewArray`, `noObjectConstructor`, `useConsistentBuiltinInstantiation`, `useThrowNewError` |
| Only throw errors, and reject promises only with them | `useThrowOnlyError`, `usePromiseRejectErrors` |
| No `public`; `readonly` for what never changes | `useConsistentMemberAccessibility`, `useReadonlyClassProperties` |
| Interfaces for object types; leave out types that are plain from the value | `useConsistentTypeDefinitions`, `noInferrableTypes` |
| Explicit conversion to numbers and strings; `!!` is allowed | `noImplicitCoercions` |

`recommended`, which was on already, fails lint for other rules of the guide, such as `const` and `===`, the `default` case last, no fall-through, no `eval`, no `debugger`, no `any` or `{}`, no `@ts-ignore` and `import type`. Some of its rules only report "info", which does not fail lint; those the guide needs are set to "error" in the table.

Three config files must have a default export, because Vite and Playwright read it: `vite.config.ts`, `playwright.config.ts` and `tests/setup.ts`. `noDefaultExport` is off for these only.

Some rules are stricter than the guide, and are kept for one simple rule over a judgement each time:

- The guide prefers `for…of` but also allows `forEach`. `noForEach` refuses `forEach` with a function written there that takes one parameter. A named function passed to it, and a function with a second parameter, pass.
- The guide asks for template literals over *complex* concatenation. `useTemplate` refuses `+` between a text and a value, however short. It lets texts written out be joined.
- The guide's rule about empty blocks is for `catch`. `noEmptyBlockStatements` refuses any empty block without a comment.

`useConsistentFunctionStyle` checks less than its row in the guide: the guide prefers a declaration for a named function, but an arrow function kept in a variable passes, and so does any callback. That preference stays with the reviewer.

## Left out

- **A cause for an error thrown in a `catch`** (`useErrorCause`). The guide does not ask for one; it only says that a cause that is given is an `Error`. The rule would have changed what `Refused` in `src/api.ts` holds.
- **No `parseInt` or `parseFloat`** (with `noRestrictedGlobals`). The guide refuses them for reading numbers, except `parseInt` with another base than ten. Changing the one use would change what a typed text is read as.
- **Spreading a text** (`noMisusedSpread`). The guide warns about spreading objects of other kinds; this rule also refuses `[...text]`, which `src/sheet.ts` uses to go through characters.
- **Braces around every block** (`useBlockStatements`). The guide lets an `if` on one line have none, and Biome cannot make that exception.
- **Names** (`useNamingConvention`). Its rules are not the guide's, and whether a name is clear stays with the reviewer.
- **Formatting.** Biome's formatter stays off; it would change nearly every file, for no mistake found.
- **`T[]` or `Array<T>`** (`useConsistentArrayType`). The guide asks for `Array<T>` when `T` is more than a plain name, and Biome would refuse `Array<Map<string, number>>`.
- **Types written out for what a module exports** (`useExplicitType`). The guide asks for them; the rule finds hundreds of places.
- **Parameter properties**, which the guide prefers. `erasableSyntaxOnly` in `tsconfig.json` does not allow them.
- **No `export let`** (`noMutableExports`). The browser tests give each worker the address of its server this way (`tests/site.ts`). Changing that is a rewrite of the tests.
- What Biome has no rule for, such as `@ts-expect-error`, `#private` fields and most of the guide's rules about comments and classes. The reviewer keeps these.
- `noNonNullAssertion` stays off in `tests/`, as before this decision.

## Other options

- **Airbnb's guide.** Well known, but written for JavaScript, so it says nothing about types. The user chose Google's.
- **ESLint with Google's own settings (`gts`).** Closer to the guide, but a second linter beside Biome, with its own settings and dependencies.

## Consequences

- `npm run lint` refuses these mistakes, in the editor too.
- `useConsistentFunctionStyle`, `noExtendNative`, `noImpliedEval`, `noInvalidThis`, `noNewArray`, `noObjectConstructor`, `noOctal`, `noTripleSlashReference` and `usePromiseRejectErrors` are in Biome's `nursery` group: a new version may change or move them. The lock file holds the version.
- Passing lint does not mean the code follows the whole guide.
