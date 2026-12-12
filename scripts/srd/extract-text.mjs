import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const [pdfPath, pdfjsPath, outPath] = process.argv.slice(2);
if (!pdfPath || !pdfjsPath || !outPath) {
  console.error("usage: node extract-text.mjs <SRD_CC_v5.2.1.pdf> <pdfjs-dist/legacy/build/pdf.mjs> <out.txt>");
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
  for (const item of content.items) {
    const y = Math.round(item.transform[5]);
    if (line === null || Math.abs(y - line) > 2) {
      if (text) out += text + "\n";
      text = "";
      line = y;
    }
    text += item.str || "";
  }
  if (text) out += text + "\n";
  out += `=====PAGE ${i}=====\n`;
}
writeFileSync(outPath, out, "utf8");
console.log(`pages ${doc.numPages} sha256 ${sha}`);
