/* Draws the plan as an A4 landscape page and wraps it in a PDF.
 * The page is drawn on a canvas so names in any script print with the
 * computer's own fonts, with nothing to embed or upload. */
import { byNumber, displayOrder, unseated, type Plan } from './core.ts';
import type { Words } from './i18n.ts';

// A4 landscape at 300 dpi
const W = 3508;
const H = 2480;
const MARGIN = 150;
const FONT = '"Avenir Next", "Segoe UI", "PingFang TC", "Microsoft JhengHei", "Noto Sans CJK TC", "Noto Sans TC", "PingFang SC", "Microsoft YaHei", system-ui, sans-serif';
const INK = '#17211d';
const MUTED = '#55625c';
const BOARD = '#234b3e';

const font = (size: number, weight = 400) => `${weight} ${size}px ${FONT}`;

function ellipsize(ctx: CanvasRenderingContext2D, text: string, width: number) {
  if (ctx.measureText(text).width <= width) return text;
  const chars = Array.from(text);
  while (chars.length && ctx.measureText(chars.join('') + '…').width > width) chars.pop();
  return chars.join('').trimEnd() + '…';
}

/** Largest size at which the name fits on one line, or two if it has spaces. */
function fitName(ctx: CanvasRenderingContext2D, name: string, width: number, height: number, max: number) {
  const words = name.split(' ');
  for (let size = max; size >= 26; size -= 2) {
    ctx.font = font(size, 600);
    const fits = (t: string) => ctx.measureText(t).width <= width;
    if (size <= height && fits(name)) return { size, lines: [name] };
    if (size * 2.3 > height) continue;
    for (let i = words.length - 1; i > 0; i--) {
      const lines = [words.slice(0, i).join(' '), words.slice(i).join(' ')];
      if (lines.every(fits)) return { size, lines };
    }
  }
  ctx.font = font(26, 600);
  return { size: 26, lines: [ellipsize(ctx, name, width)] };
}

function wrap(ctx: CanvasRenderingContext2D, items: string[], comma: string, width: number) {
  const lines: string[] = [];
  let line = '';
  for (const item of items) {
    const next = line ? line + comma + item : item;
    if (line && ctx.measureText(next).width > width) { lines.push(line + comma.trimEnd()); line = item; } else line = next;
  }
  if (line) lines.push(line);
  return lines;
}

function draw(plan: Plan, T: Words, date = new Date()) {
  const canvas = document.createElement('canvas');
  canvas.width = W;
  canvas.height = H;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('This browser cannot draw the page');
  ctx.fillStyle = '#fff';
  ctx.fillRect(0, 0, W, H);
  ctx.textBaseline = 'alphabetic';

  // Heading
  const dateText = T.date(date);
  ctx.fillStyle = MUTED;
  ctx.font = font(46);
  ctx.textAlign = 'right';
  ctx.fillText(dateText, W - MARGIN, 215);
  const dateWidth = ctx.measureText(dateText).width;
  ctx.textAlign = 'left';
  ctx.fillStyle = INK;
  ctx.font = font(92, 700);
  ctx.fillText(ellipsize(ctx, plan.title.trim() || T.seatingChart, W - MARGIN * 2 - dateWidth - 80), MARGIN, 220);
  ctx.fillStyle = MUTED;
  ctx.font = font(46);
  const waiting = unseated(plan).sort(byNumber);
  ctx.fillText(T.sheetSummary(plan.students.length, plan.cols, plan.rows), MARGIN, 292);

  let top = 350;
  let bottom = H - 130;

  // Anyone without a seat is named at the foot of the page, so the reviewer sees the gap.
  if (waiting.length) {
    ctx.font = font(40, 700);
    const label = T.sheetWaiting(waiting.length);
    const indent = ctx.measureText(label).width + 30;
    const width = W - MARGIN * 2 - indent;
    ctx.font = font(40);
    const all = wrap(ctx, waiting.map((s) => `${s.no} ${s.name}`.trim()), T.comma, width);
    const lines = all.slice(0, 5);
    if (all.length > lines.length) lines[4] = ellipsize(ctx, lines[4] + ' …', width);
    const start = bottom - (lines.length - 1) * 56;
    ctx.fillStyle = INK;
    lines.forEach((l, i) => { ctx.fillText(l, MARGIN + indent, start + i * 56); });
    ctx.font = font(40, 700);
    ctx.fillText(label, MARGIN, start);
    bottom = start - 90;
  }

  // Front of the room
  const barHeight = 78;
  const labelW = 90;
  const gridX = MARGIN + labelW;
  const gridW = W - MARGIN * 2 - labelW;
  const barY = plan.frontAtTop ? top : bottom - barHeight;
  ctx.fillStyle = BOARD;
  ctx.fillRect(gridX + gridW * 0.2, barY, gridW * 0.6, barHeight);
  ctx.fillStyle = '#fff';
  ctx.font = font(42, 600);
  ctx.textAlign = 'center';
  ctx.fillText(T.front, gridX + gridW / 2, barY + 54);
  if (plan.frontAtTop) top += barHeight + 30; else bottom -= barHeight + 30;

  // Column numbers sit on the board side of the seats
  const headH = 60;
  const gridY = plan.frontAtTop ? top + headH : top;
  const gridH = bottom - top - headH;
  const cellW = gridW / plan.cols;
  const cellH = gridH / plan.rows;
  const gap = Math.min(26, cellW * 0.08, cellH * 0.12);
  ctx.fillStyle = MUTED;
  ctx.font = font(38, 600);
  for (let c = 0; c < plan.cols; c++) {
    const n = plan.frontAtTop ? plan.cols - c : c + 1;
    ctx.fillText(String(n), gridX + (c + 0.5) * cellW, plan.frontAtTop ? gridY - 16 : gridY + gridH + 44);
  }
  for (let r = 0; r < plan.rows; r++) {
    const n = plan.frontAtTop ? r + 1 : plan.rows - r;
    ctx.fillText(String(n), MARGIN + labelW / 2 - 10, gridY + (r + 0.5) * cellH + 14);
  }

  // Seats
  const people = new Map(plan.students.map((s) => [s.id, s]));
  displayOrder(plan).forEach((seat, k) => {
    const x = gridX + (k % plan.cols) * cellW + gap / 2;
    const y = gridY + Math.floor(k / plan.cols) * cellH + gap / 2;
    const w = cellW - gap;
    const h = cellH - gap;
    const id = plan.seats[seat];
    const student = id ? people.get(id) : undefined;
    ctx.beginPath();
    ctx.roundRect(x, y, w, h, 14);
    ctx.lineWidth = student ? 4 : 3;
    ctx.strokeStyle = student ? INK : '#aab4af';
    ctx.setLineDash(student ? [] : [14, 12]);
    ctx.stroke();
    ctx.setLineDash([]);
    if (!student) return;

    const noSize = Math.min(48, h * 0.24, w * 0.2);
    const noBand = student.no ? noSize * 1.5 : 0;
    ctx.fillStyle = MUTED;
    if (student.no) {
      ctx.font = font(noSize, 500);
      ctx.fillText(ellipsize(ctx, student.no, w - 24), x + w / 2, y + noSize * 1.25);
    }
    ctx.fillStyle = INK;
    const boxH = h - noBand - 24;
    const { size, lines } = fitName(ctx, student.name, w - 32, boxH, Math.min(84, boxH * 0.8));
    ctx.font = font(size, 600);
    const lineH = size * 1.15;
    const mid = y + noBand + (h - noBand) / 2;
    lines.forEach((l, i) => {
      ctx.fillText(l, x + w / 2, mid + (i - (lines.length - 1) / 2) * lineH + size * 0.34);
    });
  });
  return canvas;
}

/** A one-page A4 landscape PDF around a JPEG. */
export function pdfFromJpeg(jpeg: Uint8Array, width: number, height: number, title: string) {
  const encode = (s: string) => new TextEncoder().encode(s);
  const hex = [...'\uFEFF' + title].flatMap((ch) => ch.split(''))
    .map((u) => u.charCodeAt(0).toString(16).padStart(4, '0')).join('');
  const page = '841.89 595.28';
  const content = 'q 841.89 0 0 595.28 0 0 cm /Page Do Q';
  const objects: (string | Uint8Array)[][] = [
    ['<< /Type /Catalog /Pages 2 0 R /ViewerPreferences << /DisplayDocTitle true >> >>'],
    ['<< /Type /Pages /Kids [3 0 R] /Count 1 >>'],
    [`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${page}] /Resources << /XObject << /Page 4 0 R >> >> /Contents 5 0 R >>`],
    [`<< /Type /XObject /Subtype /Image /Width ${width} /Height ${height} /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${jpeg.length} >>\nstream\n`, jpeg, '\nendstream'],
    [`<< /Length ${content.length} >>\nstream\n${content}\nendstream`],
    [`<< /Title <${hex}> >>`],
  ];
  const parts: Uint8Array[] = [];
  let length = 0;
  const add = (chunk: string | Uint8Array) => {
    const bytes = typeof chunk === 'string' ? encode(chunk) : chunk;
    parts.push(bytes);
    length += bytes.length;
  };
  add('%PDF-1.4\n');
  add(new Uint8Array([0x25, 0xe2, 0xe3, 0xcf, 0xd3, 0x0a]));
  const offsets = objects.map((body, i) => {
    const at = length;
    add(`${i + 1} 0 obj\n`);
    body.forEach(add);
    add('\nendobj\n');
    return at;
  });
  const xref = length;
  add(`xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`);
  offsets.forEach((o) => { add(`${String(o).padStart(10, '0')} 00000 n \n`); });
  add(`trailer\n<< /Size ${objects.length + 1} /Root 1 0 R /Info 6 0 R >>\nstartxref\n${xref}\n%%EOF\n`);
  const out = new Uint8Array(length);
  let pos = 0;
  for (const p of parts) { out.set(p, pos); pos += p.length; }
  return out;
}

// toDataURL rather than toBlob: Chrome runs toBlob when idle, which can stall for seconds.
export function pdfBlob(plan: Plan, T: Words) {
  const jpeg = Uint8Array.from(atob(draw(plan, T).toDataURL('image/jpeg', 0.94).split(',')[1]), (c) => c.charCodeAt(0));
  const bytes = pdfFromJpeg(jpeg, W, H, T.pageTitle(plan.title.trim()));
  return new Blob([bytes], { type: 'application/pdf' });
}

export const imageUrl = (plan: Plan, T: Words) => draw(plan, T).toDataURL('image/png');
