/* Student codes: 22 letters and digits, where capital and small letters differ. */

/** What a student typed or pasted, without spaces. A whole personal link works too. */
export const readCode = (text: string) => text.slice(text.lastIndexOf('#') + 1).replace(/[\s\u200B-\u200D\u2060\uFEFF]+/g, '');
