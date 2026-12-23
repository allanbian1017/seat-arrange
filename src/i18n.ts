/* Every word the teacher sees. Traditional Chinese is the default.
 * Columns and rows are 直排 and 橫排 because 行 and 列 swap meaning between regions. */

const zh = {
  otherLanguage: 'English',
  seatingChart: '座位表',
  pageTitle: (name: string) => (name ? `${name} 座位表` : '座位表'),
  fileName: (name: string, day: string) => `${name ? name + ' ' : ''}座位表 ${day}.pdf`,

  className: '班級名稱',
  undo: '復原',
  redo: '重做',
  print: '列印',
  downloadPdf: '下載 PDF',

  classList: '學生名單',
  editList: '匯入或編輯',
  emptyList: '尚未有學生。請匯入 Excel 或 CSV 檔案，或直接貼上名單。',
  importList: '匯入學生名單',
  trySample: '試用範例班級',
  notSeated: (n: number) => `未入座（${n}）`,
  seated: (n: number) => `已入座（${n}）`,

  classroom: '教室',
  layout: '教室座位配置',
  columns: '直排',
  rows: '橫排',
  removeColumn: '減少一直排',
  addColumn: '增加一直排',
  removeRow: '減少一橫排',
  addRow: '增加一橫排',
  byNumber: '依學號排座',
  shuffle: '隨機排座',
  clearSeats: '清空座位',
  seats: '座位',
  front: '講台',
  frontView: '講台顯示位置',
  frontBottom: '講台在下',
  frontTop: '講台在上',

  seatName: (r: number, c: number) => `第 ${r} 橫排第 ${c} 直排`,
  seatShort: (r: number, c: number) => `橫${r} 直${c}`,
  seatLabel: (seat: string, who?: string) => `${seat}：${who || '空位'}`,

  studentPicked: (who: string) => `已選取 ${who}，請選擇座位。`,
  seatPicked: (seat: string) => `已選取${seat}的空位，請選擇學生。`,
  takeOff: '移出座位',
  cancel: '取消',
  filled: (n: number, total: number) => `共 ${total} 個座位，已入座 ${n} 人。拖曳學生即可移動或對調座位。`,
  seatCount: (n: number) => `共 ${n} 個座位`,
  lostSeats: (n: number) => `${n} 位學生的座位已移除，並移回「未入座」名單。`,
  noRoom: (n: number) => `還有 ${n} 位學生沒有座位，請增加直排或橫排。`,
  tooMany: (n: number, seats: number) => `共有 ${n} 位學生，但只有 ${seats} 個座位，請增加直排或橫排。`,
  saveFailed: '瀏覽器無法儲存資料，關閉網頁前請先下載 PDF。',
  outputFailed: '無法產生座位表，請再試一次或改用其他瀏覽器。',

  listHelp: '選擇 Excel 或 CSV 檔案，或從試算表複製後貼上。每行一位學生，先學號後姓名。',
  chooseFile: '選擇檔案',
  dropHere: '或將檔案拖曳到這裡',
  listBox: '學生名單，每行一位',
  listExample: 'A1015  王小明\nA1016  陳怡君\nA1017  Alice Wong',
  saveList: '儲存名單',
  removeAll: '移除所有學生',
  found: (n: number) => `找到 ${n} 位學生`,
  unreadable: '無法讀取這個檔案，請使用 Excel（.xlsx、.xls）或 CSV 檔案。',
  noNames: '這個檔案中找不到學生姓名。',
  issues: {
    nameless: (n: number) => `已略過 ${n} 行：有學號但沒有姓名。`,
    repeated: (n: number) => `已略過 ${n} 行：重複的學生。`,
    shared: (nos: string[], more: boolean) => `有多位學生使用相同學號：${nos.join('、')}${more ? '…' : ''}`,
    unnumbered: (n: number) => `${n} 位學生沒有學號。`,
  },

  date: (d: Date) => d.toLocaleDateString('zh-Hant-TW', { year: 'numeric', month: 'long', day: 'numeric' }),
  sheetSummary: (n: number, cols: number, rows: number) => `${n} 位學生，${cols} 直排 × ${rows} 橫排`,
  sheetWaiting: (n: number) => `未入座（${n}）：`,
  comma: '、',

  sample: ('王小明,陳怡君,林志豪,黃淑芬,張家豪,李佳穎,吳承恩,劉雅婷,蔡宗翰,楊欣怡,許哲瑋,鄭宇庭,謝佩珊,郭俊傑,洪詩涵,' +
    '曾冠廷,邱子晴,廖偉倫,賴思妤,徐浩然,周美玲,葉柏翰,蘇郁婷,莊家瑋,呂安琪,江俊宏,何詠欣,蕭子軒,羅婉如,高志明,' +
    '潘心怡,簡廷宇,朱曉彤,鍾文傑,彭雅雯,游凱翔,詹惠雯,歐陽思遠').split(','),
};

/** Both languages must have the same wording, with the same values to fill in. */
export type Words = typeof zh;
/** Wording that is fixed text, with nothing to fill in. */
export type Label = { [K in keyof Words]: Words[K] extends string ? K : never }[keyof Words];

const count = (n: number, one: string, many = one + 's') => `${n} ${n === 1 ? one : many}`;

const en: Words = {
  otherLanguage: '中文',
  seatingChart: 'Seating chart',
  pageTitle: (name: string) => (name ? `${name}, seating chart` : 'Seating chart'),
  fileName: (name: string, day: string) => `${name || 'Class'} seating chart ${day}.pdf`,

  className: 'Class name',
  undo: 'Undo',
  redo: 'Redo',
  print: 'Print',
  downloadPdf: 'Download PDF',

  classList: 'Class list',
  editList: 'Import or edit',
  emptyList: 'No students yet. Bring in an Excel or CSV file, or paste a list.',
  importList: 'Import class list',
  trySample: 'Try a sample class',
  notSeated: (n: number) => `Not seated (${n})`,
  seated: (n: number) => `Seated (${n})`,

  classroom: 'Classroom',
  layout: 'Classroom layout',
  columns: 'Columns',
  rows: 'Rows',
  removeColumn: 'Remove a column',
  addColumn: 'Add a column',
  removeRow: 'Remove a row',
  addRow: 'Add a row',
  byNumber: 'Seat by number',
  shuffle: 'Shuffle',
  clearSeats: 'Clear seats',
  seats: 'Seats',
  front: 'Front of room',
  frontView: 'Where the front of the room is shown',
  frontBottom: 'Front at bottom',
  frontTop: 'Front at top',

  seatName: (r: number, c: number) => `row ${r}, column ${c}`,
  seatShort: (r: number, c: number) => `R${r} C${c}`,
  seatLabel: (seat: string, who?: string) => `${seat[0].toUpperCase()}${seat.slice(1)}: ${who || 'empty'}`,

  studentPicked: (who: string) => `${who} selected. Choose a seat.`,
  seatPicked: (seat: string) => `Empty seat at ${seat} selected. Choose a student.`,
  takeOff: 'Take off seat',
  cancel: 'Cancel',
  filled: (n: number, total: number) => `${n} of ${count(total, 'seat')} filled. Drag a student to move or swap.`,
  seatCount: (n: number) => count(n, 'seat'),
  lostSeats: (n: number) => `${count(n, 'student')} lost a seat and went back to the class list.`,
  noRoom: (n: number) => `${count(n, 'student does', 'students do')} not fit. Add a row or column.`,
  tooMany: (n: number, seats: number) => `${count(n, 'student')}, ${count(seats, 'seat')}. Add a row or column to fit everyone.`,
  saveFailed: 'This browser is not letting the page save. Download the PDF before you close it.',
  outputFailed: 'The page could not be made. Try again, or use a different browser.',

  listHelp: 'Choose an Excel or CSV file, or paste from a spreadsheet. One student per line, number then name.',
  chooseFile: 'Choose file',
  dropHere: 'or drop it here',
  listBox: 'Students, one per line',
  listExample: 'A1015  Alice Wong\nA1016  Ben Li\nA1017  王小明',
  saveList: 'Save list',
  removeAll: 'Remove all students',
  found: (n: number) => `${count(n, 'student')} found`,
  unreadable: 'This file could not be read. Use an Excel (.xlsx, .xls) or CSV file.',
  noNames: 'No student names found in this file.',
  issues: {
    nameless: (n: number) => `Skipped ${count(n, 'line')} with a number but no name.`,
    repeated: (n: number) => `Skipped ${count(n, 'line')} listed twice.`,
    shared: (nos: string[], more: boolean) => `More than one student has number ${nos.join(', ')}${more ? '…' : '.'}`,
    unnumbered: (n: number) => `${count(n, 'student has', 'students have')} no number.`,
  },

  date: (d: Date) => d.toLocaleDateString('en', { year: 'numeric', month: 'long', day: 'numeric' }),
  sheetSummary: (n: number, cols: number, rows: number) => `${count(n, 'student')}, ${count(cols, 'column')} × ${count(rows, 'row')}`,
  sheetWaiting: (n: number) => `Not seated (${n}):`,
  comma: ',  ',

  sample: ('Alice Wong,Ben Li,Chloe Martin,Daniel Okafor,Emma Schmidt,Farah Aziz,George Tan,Hannah Lee,Isaac Cohen,' +
    'Jasmine Patel,Kevin Zhao,Lily Nguyen,Marcus Brown,Nina Rossi,Oscar Garcia,Priya Sharma,Quinn Murphy,Rosa Silva,' +
    'Samuel Adeyemi,Tina Chen,Umar Khan,Victoria Ivanova,William Clark,Xin Yi Lim,Yusuf Demir,Zoe Taylor,Adam Kowalski,' +
    'Bella Costa,Caleb Jones,Diana Park,Ethan Wright,Fiona Campbell,Gabriel Moreau,Holly Evans,Ivan Petrov,Julia Santos,' +
    'Kai Tanaka,Leila Haddad').split(','),
};

export const languages = { 'zh-Hant': zh, en };
export type Language = keyof typeof languages;
export const DEFAULT: Language = 'zh-Hant';
