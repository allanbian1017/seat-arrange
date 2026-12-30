/* Checks that the site on this computer works, from `docker compose up` or `npm run dev`. Run: node scripts/try-site.ts
 * It leaves a chart of its own in the test database. */
import { setTimeout as sleep } from 'node:timers/promises';
import { type ChartAnswer, contentOf } from '../src/api.ts';
import { newPlan } from '../src/core.ts';

const [web, api] = ['http://localhost:5173', 'http://localhost:8080'];
const cookies = new Map<string, string>();

async function ask(address: string, body?: unknown) {
  const answer = await fetch(address, {
    method: body ? 'POST' : 'GET',
    headers: { Origin: web, 'Content-Type': 'application/json', Cookie: [...cookies].map((c) => c.join('=')).join('; ') },
    ...(body ? { body: JSON.stringify(body) } : {}),
  });
  const text = await answer.text();
  if (!answer.ok) throw new Error(`${address.replace(/\/c\/.*/, '/c/…')} answered ${answer.status}`); // a class link stays out of logs
  for (const cookie of answer.headers.getSetCookie()) {
    const [name = '', value = ''] = (cookie.split(';')[0] as string).split('=');
    cookies.set(name, value);
  }
  return text;
}
const data = async <T>(path: string, body?: unknown) => JSON.parse(await ask(api + path, body)) as T;

/** Docker opens the ports before the programs behind them are ready. */
async function ready(address: string) {
  for (const end = Date.now() + 60_000; ; await sleep(500)) {
    try { return await ask(address); } catch (err) { if (Date.now() > end) throw err; }
  }
}
function expect(what: string, right: boolean) {
  if (!right) throw new Error(`Not as expected: ${what}`);
  console.log(`✓ ${what}`);
}

await Promise.all([ready(web), ready(`${api}/healthz`)]);
for (const [path, folder] of [['/', 'teacher'], ['/sign-in', 'signin'], ['/c/any', 'student']] as const) {
  const page = await ask(web + path);
  const program = new URL(/src="([^"]*main\.tsx)"/.exec(page)?.[1] ?? '', web + path); // where a browser looks for it
  const code = await ask(program.href);
  expect(`${path} opens the right page`, program.pathname === `/${folder}/main.tsx` && code.includes('import') && !code.includes('<html') && page.includes(`content="${api}"`));
}

await data('/dev/sign-in', { email: 'admin@school.example' });
expect('the admin can sign in', (await data<{ admin: boolean }>('/me')).admin);

const students = [{ id: 's1', no: '1', name: 'Student' }];
const { chart: { id } } = await data<ChartAnswer>('/charts', { ...newPlan(), title: 'Docker', students });
const { chart, now } = await data<ChartAnswer>(`/charts/${id}`);
expect('a chart is kept', chart.title === 'Docker' && chart.students.length === 1);

const { round } = await data<ChartAnswer>(`/charts/${id}/turns`, { chart: { ...contentOf(chart), revision: chart.revision }, students: ['s1'], openAt: now, closeAt: now + 3600, limitSeconds: 600 });
cookies.clear(); // now as the student, who is not signed in
const { state } = await data<{ state: string }>(`/c/${round?.link}/status`, { code: round?.students[0]?.code });
expect('a student can choose a seat', state === 'choosing');
