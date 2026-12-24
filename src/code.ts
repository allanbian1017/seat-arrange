/* Student codes: 22 letters and digits, where capital and small letters differ. */

/** In groups, because that is easier to copy by eye: D4vUS NSzE7 f7bez 238PSbs. */
export const grouped = (code: string) => [code.slice(0, 5), code.slice(5, 10), code.slice(10, 15), code.slice(15)].filter(Boolean).join(' ');

/** What a student typed or pasted, without spaces. A whole personal link works too. */
export const readCode = (text: string) => text.slice(text.lastIndexOf('#') + 1).replace(/[\s\u200B-\u200D\u2060\uFEFF]+/g, '');
