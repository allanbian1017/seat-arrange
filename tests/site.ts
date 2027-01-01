/* Shared by the browser tests: the page under test, and short names for what teachers do on it. */
import { type ChildProcess, spawn } from 'node:child_process';
import { writeFileSync } from 'node:fs';
import type { Server } from 'node:http';
import { basename, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { test as base, type BrowserContext, type BrowserContextOptions, expect, type Page, type TestInfo } from '@playwright/test';
import { type ChartAnswer, contentOf } from '../src/api.ts';
import { newPlan, type Plan } from '../src/core.ts';
import { answers, freePort } from '../scripts/firestore.ts';
import { serveWebsite } from '../scripts/hosting.ts';
import { type Filmed, filming } from '../scripts/record.ts';

export { expect };

export const ADMIN = 'admin@school.example';
/** The address of the server in the built pages. Each worker puts its own there; see scripts/hosting.ts. */
export const BUILT_WITH = 'https://api-seat.example';
const built = fileURLToPath(new URL('../.test-site/', import.meta.url));

/** The address of this worker's server. Each worker has only one. */
export let api = '';

/** For holding something back in a test: `passed` waits until `open` is called. */
export function gate() {
  let open = () => { /* replaced at once: a promise runs its function before it returns */ };
  const passed = new Promise<void>((done) => { open = done; });
  return { passed, open };
}

/** A website, and a server with an empty database. Each worker has its own, so tests never see each other's clock. */
export class Site {
  /** The address of the website */
  url = '';
  private website: Server | undefined;
  private program: ChildProcess | undefined;
  private readonly project: string;
  private port = 0;
  private ahead = 0;
  constructor(project: string) { this.project = project; }

  async start() {
    this.port ||= await freePort();
    api = `http://127.0.0.1:${this.port}`;
    if (!this.website) {
      const port = await freePort();
      this.website = await serveWebsite(`${built}web`, port, BUILT_WITH, api);
      this.url = `http://127.0.0.1:${port}`;
    }
    this.program = spawn(`${built}server`, {
      stdio: ['ignore', 'ignore', 'inherit'],
      env: {
        ...process.env, DEV_SIGN_IN: '1', ADMIN_EMAIL: ADMIN, GOOGLE_CLOUD_PROJECT: this.project,
        WEB_ORIGIN: this.url, ADDRESS: `127.0.0.1:${this.port}`,
      },
    });
    await answers(`${api}/healthz`, this.program, 'The server');
    if (this.ahead) await this.post('/dev/clock', { seconds: this.ahead }); // time does not go back after a restart
  }
  /** Stops only the server, as when the machine is down. */
  async stop() {
    const program = this.program;
    if (!program || program.exitCode !== null) return;
    const gone = new Promise((resolve) => { program.once('exit', resolve); });
    program.kill();
    await gone;
  }
  async end() {
    await this.stop();
    this.website?.close();
    this.website?.closeAllConnections();
  }
  async post(path: string, body: unknown, cookie = '') {
    const answer = await fetch(api + path, { method: 'POST', body: JSON.stringify(body), headers: { cookie } });
    if (!answer.ok) throw new Error(`${path}: ${answer.status} ${await answer.text()}`);
    return { cookie: answer.headers.getSetCookie()[0]?.split(';')[0] ?? '', body: await answer.json() as Record<string, unknown> };
  }
  /** Moves the server's clock forward, and tells what time it is then. */
  async later(seconds: number) {
    this.ahead += seconds;
    return Number((await this.post('/dev/clock', { seconds })).body.now);
  }
  async allow(email: string) {
    const { cookie } = await this.post('/dev/sign-in', { email: ADMIN });
    await this.post('/teachers', { email }, cookie);
  }
}

let teachers = 0;

const told = new WeakMap<Page, string[]>();
/** Says what happens next on this page, for whoever watches its video (npm run record). */
export const shows = (page: Page, what: string) => { told.set(page, [...told.get(page) ?? [], what]); };

/** Whose screen a video shows. */
function whose(page: Page) {
  const width = page.viewportSize()?.width ?? 0;
  const device = width < 600 ? 'phone' : width < 1100 ? 'tablet' : 'computer';
  return `${new URL(page.url()).pathname.startsWith('/c/') ? 'Student' : 'Teacher'}, ${device}`;
}

/** Records which of the website's code runs on a page, if COVERAGE says where to. Only Chromium can.
 * If RECORD is set, it lists the videos of the test instead. */
class Recorder {
  private readonly pages: Page[] = [];
  private readonly outputDir: string | undefined;
  private readonly test: TestInfo;
  constructor(browserName: string, info: TestInfo) {
    this.outputDir = browserName === 'chromium' ? process.env.COVERAGE : undefined;
    this.test = info;
  }

  async add(page: Page) {
    if (this.outputDir) await page.coverage.startJSCoverage({ resetOnNavigation: false });
    this.pages.push(page);
  }
  /** Pages must still be open. */
  async save() {
    const pages = this.pages.splice(0);
    if (process.env.RECORD) await this.list(pages.filter((page) => page.url() !== 'about:blank'), process.env.RECORD);
    if (!this.outputDir) return;
    const recorded = (await Promise.all(pages.map((page) => page.coverage.stopJSCoverage()))).flat()
      .filter(({ url }) => /\/assets\/(?!xlsx|cpexcel)/.test(url)) // the Excel reader is not ours
      .map((script) => ({ ...script, url: `http://site${new URL(script.url).pathname}` })); // the port differs per worker
    if (!recorded.length) return;
    const { MCR } = await import('monocart-coverage-reports');
    await MCR({ outputDir: this.outputDir, logging: 'error' }).add(recorded);
  }
  private async list(pages: Page[], folder: string) {
    if (!pages.length) return;
    const videos = await Promise.all(pages.map(async (page) => ({ who: whose(page), file: basename(await page.video()!.path()), shows: told.get(page) ?? [] })));
    writeFileSync(join(folder, `${this.test.testId}.json`), JSON.stringify({ test: this.test.title, videos } satisfies Filmed));
  }
}

/** Every test fails if the page throws, or contacts anything but the website and the server. */
export const test = base.extend<{
  recorder: Recorder;
  watched: undefined;
  teacher: string;
  someoneElse: (device?: BrowserContextOptions) => Promise<Page>;
}, { site: Site }>({
  site: [async ({ browserName: _ }, use, worker) => {
    const site = new Site(`browser-${worker.workerIndex}-${process.pid}`);
    await site.start();
    await use(site);
    await site.end();
  }, { scope: 'worker' }],
  baseURL: async ({ site }, use) => use(site.url),
  recorder: [async ({ page, browserName }, use, info) => {
    const recorder = new Recorder(browserName, info);
    await recorder.add(page);
    await use(recorder);
    await recorder.save();
  }, { auto: true }],
  /** Opens a browser for another person, who shares nothing with `page`. */
  someoneElse: async ({ browser, baseURL, viewport, recorder }, use) => {
    const contexts: BrowserContext[] = [];
    await use(async (device = {}) => {
      const context = await browser.newContext({ ...device, ...filming(device.viewport ?? viewport), baseURL: baseURL! });
      contexts.push(context);
      const page = await context.newPage();
      await recorder.add(page);
      return page;
    });
    await recorder.save();
    for (const context of contexts) await context.close();
  },
  /** The email address of a teacher nobody else in the tests uses. */
  teacher: async ({ site }, use) => {
    const email = `teacher${++teachers}@school.example`;
    await site.allow(email);
    await use(email);
  },
  watched: [async ({ page, baseURL }, use) => {
    const problems: string[] = [];
    page.on('pageerror', (error) => problems.push(`Page error: ${error.message}`));
    page.on('request', (request) => {
      if (/^https?:/.test(request.url()) && ![baseURL, api].some((ours) => request.url().startsWith(`${ours}/`))) {
        problems.push(`Request to another address: ${request.url()}`);
      }
    });
    await use(undefined);
    expect(problems).toEqual([]);
  }, { auto: true }],
});

/** "1<tab>S1", "2<tab>S2", … as pasted from a spreadsheet. */
export const listOf = (count: number) =>
  Array.from({ length: count }, (_, i) => `${i + 1}\tS${i + 1}`).join('\n');

export async function pasteList(page: Page, text: string) {
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill(text);
  await page.locator('#list-save').click();
  await expect(page.locator('#list-dialog')).toBeHidden();
}

export async function signIn(context: BrowserContext, email: string) {
  const answer = await context.request.post(`${api}/dev/sign-in`, { data: { email } });
  expect(answer.ok()).toBe(true);
}

/** Signs in and opens a new, empty chart. */
export async function openChart(page: Page, teacher: string) {
  await signIn(page.context(), teacher);
  const answer = await page.request.post(`${api}/charts`, { data: newPlan() });
  const { chart } = await answer.json() as { chart: { id: string } };
  await page.goto(`/#${chart.id}`);
  await expect(page.locator('#grid')).toBeVisible();
}

/** Clicks "save" and waits until the server has the chart. */
export async function save(page: Page) {
  await page.locator('#save').click();
  await expect(page.locator('#saving')).toHaveText('已儲存');
}

/** Opens a new chart with a class of this size, seated by number. */
export async function openSeated(page: Page, teacher: string, count: number) {
  await openChart(page, teacher);
  await pasteList(page, listOf(count));
  await page.locator('#by-number').click();
}

/** Student numbers as drawn, one list per row from the top of the screen. Empty seats are ''. */
export async function room(page: Page) {
  const cols = Number(await page.locator('#cols').inputValue());
  const numbers = await page.locator('#grid [data-seat]').evaluateAll((seats) =>
    seats.map((seat) => seat.querySelector('.no')?.textContent ?? ''));
  return Array.from({ length: numbers.length / cols }, (_, r) => numbers.slice(r * cols, (r + 1) * cols));
}

/** A seat by its place on screen, counted from the top left, starting at 0. */
export async function seatAt(page: Page, row: number, col: number) {
  const cols = Number(await page.locator('#cols').inputValue());
  return page.locator('#grid [data-seat]').nth(row * cols + col);
}

/** The chart and its round as the server has them now, codes included. */
export async function fromServer(page: Page): Promise<ChartAnswer> {
  const answer = await page.request.get(`${api}/charts/${page.url().split('#')[1]}`);
  expect(answer.ok()).toBe(true);
  return await answer.json() as ChartAnswer;
}

/** The page asks the server again when it comes back into view. */
export const comeBack = (page: Page) => page.evaluate(() => { window.dispatchEvent(new Event('focus')); });

/** Confirms a seat with a student's code, as the student page does. */
export async function confirmSeat(site: Site, { link }: { link: string }, code: string, row: number, col: number) {
  return (await site.post(`/c/${link}/confirm`, { code, row, col })).body;
}

export interface Turns extends ChartAnswer { cookie: string; path: string }

/** Starts turns without the teacher's page: a class of 6, where 5 and 6 are seated and the others choose in turn. */
export async function startTurns(site: Site, teacher: string, choosing = ['s1', 's2', 's3', 's4'], change: Partial<Plan> = {}): Promise<Turns> {
  const { cookie } = await site.post('/dev/sign-in', { email: teacher });
  const students = ['1', '2', '3', '4', '5', '6'].map((n) => ({ id: `s${n}`, no: `10${n}`, name: `王小${n}` }));
  const plan = { ...newPlan(), students, ...change };
  plan.seats = Array.from({ length: plan.cols * plan.rows }, (_, i) => (i === 0 ? 's5' : i === 1 ? 's6' : null));
  const { chart } = (await site.post('/charts', plan, cookie)).body as { chart: ChartAnswer['chart'] };
  const path = `/charts/${chart.id}`;
  const now = await site.later(0);
  const answer = await site.post(`${path}/turns`, {
    chart: { ...contentOf(chart), revision: chart.revision }, students: choosing, openAt: now + 60, closeAt: now + 60 + choosing.length * 2 * 600, limitSeconds: 600,
  }, cookie);
  await site.later(61);
  return { ...answer.body as unknown as ChartAnswer, cookie, path };
}

/** Opens the page behind a class link and enters a code. */
export async function enterCode(page: Page, link: string, code: string) {
  await page.goto(`/c/${link}`);
  await page.locator('#code').fill(code);
  await page.locator('#enter').click();
}
