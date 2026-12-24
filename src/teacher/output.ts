/* The PDF download, and showing the same page to the printer. */
import type { Plan } from '../core.ts';
import type { Words } from '../i18n.ts';
import * as Sheet from '../sheet.ts';

export function downloadPdf(plan: Plan, T: Words) {
  const url = URL.createObjectURL(Sheet.pdfBlob(plan, T));
  const d = new Date();
  const day = [d.getFullYear(), d.getMonth() + 1, d.getDate()].map((n) => String(n).padStart(2, '0')).join('-');
  const name = plan.title.trim().replace(/[\\/:*?"<>|]+/g, '-');
  const link = Object.assign(document.createElement('a'), { href: url, download: T.fileName(name, day) });
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60000);
}

/** Prints only what is put on the page, which style.css shows on paper and hides on screen. */
export async function printPage(fill: (page: HTMLElement) => void | Promise<void>) {
  document.getElementById('print-page')?.remove();
  const page = Object.assign(document.createElement('div'), { id: 'print-page', ariaHidden: 'true' });
  document.body.append(page);
  await fill(page);
  window.addEventListener('afterprint', () => page.remove(), { once: true });
  window.print();
}

export const printChart = (plan: Plan, T: Words) => printPage(async (page) => {
  const img = Object.assign(new Image(), { src: Sheet.imageUrl(plan, T), alt: '' });
  page.append(img);
  await img.decode();
});
