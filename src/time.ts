/* The server counts time in whole seconds since 1970 (UTC), and JavaScript in milliseconds. */
export const toDate = (seconds: number) => new Date(seconds * 1000);
