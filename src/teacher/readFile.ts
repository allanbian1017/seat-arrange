/* Turns a file the teacher chose into a class list. */
import * as Core from '../core.ts';
import type { ClassList } from '../core.ts';

interface ExcelCell { v?: unknown; w?: string } // the stored value, and the text Excel shows
type ExcelSheet = Record<string, ExcelCell> | undefined; // undefined: SheetJS could not read it

/** SheetJS, downloaded only when an Excel file is opened. Older .xls files need its code pages. */
async function loadExcelReader() {
  const [excel, codePages] = await Promise.all([import('xlsx'), import('xlsx/dist/cpexcel.full.mjs')]);
  excel.set_cptable(codePages);
  return excel;
}

/** Excel shows a number of 12 or more digits as 1.12024E+11. Put its digits back. */
function showAllDigits(sheet: ExcelSheet) {
  for (const cell of Object.values(sheet ?? {})) {
    if (Number.isSafeInteger(cell.v) && /E\+\d+$/i.test(cell.w ?? '')) cell.w = String(cell.v);
  }
}

/** Throws if the file is not a spreadsheet or text. */
export async function readFile(file: File): Promise<ClassList> {
  const bytes = new Uint8Array(await file.arrayBuffer());
  const isZip = bytes[0] === 0x50 && bytes[1] === 0x4b;
  const isOldExcel = bytes[0] === 0xd0 && bytes[1] === 0xcf;
  if (isZip || isOldExcel) {
    const excel = await loadExcelReader();
    const book = excel.read(bytes, { type: 'array' });
    let result: ClassList = { students: [], issues: [] };
    for (const name of book.SheetNames) { // the first sheet that has students
      const sheet = book.Sheets[name];
      showAllDigits(sheet);
      result = Core.rowsToStudents(sheet ? excel.utils.sheet_to_json<unknown[]>(sheet, { header: 1, raw: false, defval: '' }) : []);
      if (result.students.length) break;
    }
    return result;
  }
  if (/\.(xlsx?|csv|tsv|txt)$/i.test(file.name) && !bytes.subarray(0, 1000).some((b) => b === 0 && bytes[0] !== 0xff)) {
    return Core.parseText(Core.decodeText(bytes));
  }
  throw new Error('Not a spreadsheet or text file');
}
