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
| Do not do nothing with a caught error without saying why; pass on a cause that is an `Error` | `noEmptyBlockStatements`, `useErrorCause` |
| Prefer `for…of` | `noForEach`, `useForOf`, `useGuardForIn` |
| Named functions are declarations; arrow functions are allowed | `useConsistentFunctionStyle` |
| No `namespace`, `require` or `var`; one variable per declaration | `noNamespace`, `noCommonJs`, `noVar`, `useSingleVarDeclarator` |
| No `Array` or `Object` constructor; `new` for errors and not for `String`, `Number`, `Boolean` | `useArrayLiterals`, `noNewArray`, `noObjectConstructor`, `useConsistentBuiltinInstantiation`, `useThrowNewError` |
| Only throw errors | `useThrowOnlyError` |
| No `public`; `readonly` for what never changes | `useConsistentMemberAccessibility`, `useReadonlyClassProperties` |
| Interfaces for object types; leave out types that are plain from the value | `useConsistentTypeDefinitions`, `noInferrableTypes` |
| Explicit conversion to numbers and strings; `!!` is allowed | `noImplicitCoercions` |

Three config files must have a default export, because Vite and Playwright read it: `vite.config.ts`, `playwright.config.ts` and `tests/setup.ts`. `noDefaultExport` is off for these only.

Some rules are stricter than the guide, and are kept for one simple rule over a judgement each time:

- The guide prefers `for…of` but also allows `forEach`. `noForEach` refuses it, except where the callback uses the index.
- The guide asks for template literals over *complex* concatenation. `useTemplate` refuses any concatenation of a text with a value.
- The guide's rule about empty blocks is for `catch`. `noEmptyBlockStatements` refuses any empty block without a comment.
- The guide does not require a cause. `useErrorCause` does, for an error thrown in a `catch`. It reads the second argument of the constructor, so `Refused` takes its cause and the server's answer there.

## Left out

- **Braces around every block** (`useBlockStatements`). The guide lets an `if` on one line have none, and Biome cannot make that exception.
- **Names** (`useNamingConvention`). Its rules are not the guide's, and whether a name is clear stays with the reviewer.
- **Formatting.** Biome's formatter stays off; it would change nearly every file, for no mistake found.
- **`T[]` or `Array<T>`** (`useConsistentArrayType`). The guide asks for `Array<T>` when `T` is more than a plain name, and Biome would refuse `Array<Map<string, number>>`.
- **No `export let`** (`noMutableExports`). The browser tests give each worker the address of its server this way (`tests/site.ts`). Changing that is a rewrite of the tests.
- What Biome has no rule for, such as most of the guide's rules about comments and classes. The reviewer keeps these.

## Other options

- **Airbnb's guide.** Well known, but written for JavaScript, so it says nothing about types. The user chose Google's.
- **ESLint with Google's own settings (`gts`).** Closer to the guide, but a second linter beside Biome, with its own settings and dependencies.

## Consequences

- `npm run lint` refuses these mistakes, in the editor too.
- `useConsistentFunctionStyle`, `noNewArray` and `noObjectConstructor` are in Biome's `nursery` group: a new version may change or move them. The lock file holds the version.
- Passing lint does not mean the code follows the whole guide.
