import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const [pdfPath, pdfjsPath, outPath, columnPages] = process.argv.slice(2);
const columnRange = columnPages ? columnPages.split("-").map(Number) : null;
if (!pdfPath || !pdfjsPath || !outPath) {
  console.error("usage: node extract-text.mjs <SRD_CC_v5.2.1.pdf> <pdfjs-dist/legacy/build/pdf.mjs> <out.txt> [first-last pages to read column by column]");
  process.exit(2);
}

const bytes = readFileSync(pdfPath);
const { getDocument } = await import(pathToFileURL(pdfjsPath).href);
const doc = await getDocument({ data: new Uint8Array(bytes), disableFontFace: true, useSystemFonts: false }).promise;

const sha = createHash("sha256").update(bytes).digest("hex");
let out = `=====SOURCE sha256 ${sha} pages ${doc.numPages}=====\n`;
for (let i = 1; i <= doc.numPages; i++) {
  const page = await doc.getPage(i);
  const content = await page.getTextContent();
  let line = null;
  let text = "";
  let items = content.items;
  let right = null;
  const byColumn = columnRange !== null && i >= columnRange[0] && i <= columnRange[1];
  if (byColumn) {
    const gutter = page.view[2] / 2;
    const column = (item) => (item.transform[4] < gutter ? 0 : 1);
    items = items
      .filter((item) => item.str)
      .sort((a, b) => {
        if (column(a) !== column(b)) return column(a) - column(b);
        if (Math.abs(a.transform[5] - b.transform[5]) > 2) return b.transform[5] - a.transform[5];
        return a.transform[4] - b.transform[4];
      });
  }
  for (const item of items) {
    const y = Math.round(item.transform[5]);
    if (line === null || Math.abs(y - line) > 2) {
      if (text) out += text + "\n";
      text = "";
      line = y;
    } else if (byColumn && item.transform[4] - right > 1 && !/\s$/.test(text) && !/^\s/.test(item.str)) {
      text += " ";
    }
    if (byColumn) right = item.transform[4] + item.width;
    text += item.str || "";
  }
  if (text) out += text + "\n";
  out += `=====PAGE ${i}=====\n`;
}
writeFileSync(outPath, out, "utf8");
console.log(`pages ${doc.numPages} sha256 ${sha}`);
