const fs = require('node:fs');
const path = require('node:path');
const { createHash } = require('node:crypto');

const [mode, dir, ...rest] = process.argv.slice(2);
const MODIFIERS = ['each', 'for', 'skip', 'only', 'todo', 'fails', 'concurrent', 'sequential', 'runIf', 'skipIf', 'shuffle'];

function list(files) {
  const ts = require(require.resolve('typescript', { paths: [process.cwd()] }));
  const printer = ts.createPrinter({ removeComments: true });
  const result = {};
  for (const file of files) {
    const target = path.join(dir, file);
    if (!fs.existsSync(target)) continue;
    const source = ts.createSourceFile(target, fs.readFileSync(target, 'utf8'), ts.ScriptTarget.Latest, true);
    const print = (node) => printer.printNode(ts.EmitHint.Unspecified, node, source);
    const line = (position) => source.getLineAndCharacterOfPosition(position).line + 1;
    const callee = (node) => {
      if (ts.isIdentifier(node)) return node.text;
      if (ts.isCallExpression(node)) return callee(node.expression);
      if (ts.isTaggedTemplateExpression(node)) return callee(node.tag);
      if (ts.isPropertyAccessExpression(node) && MODIFIERS.includes(node.name.text)) return callee(node.expression);
      return '';
    };
    const tests = (result[file] = []);
    const visit = (node, suites) => {
      const parent = node.parent;
      const inner = parent && (ts.isCallExpression(parent) || ts.isPropertyAccessExpression(parent)) && parent.expression === node;
      const name = ts.isCallExpression(node) && !inner && node.arguments.length ? callee(node.expression) : '';
      if (name === 'it' || name === 'test' || name === 'describe') {
        const title = node.arguments[0];
        const suite = {
          name: ts.isStringLiteralLike(title) ? title.text : print(title),
          id: `${print(node.expression)} ${print(title)}`,
        };
        const chain = [...suites, suite];
        if (name !== 'describe') {
          const id = [...chain.map((part) => part.id), print(node)].join('\n');
          tests.push({
            name: chain.map((part) => part.name).join(' > '),
            id: createHash('sha256').update(id).digest('hex'),
            start: line(node.getStart(source)),
            end: line(node.end),
          });
          return;
        }
        ts.forEachChild(node, (child) => visit(child, chain));
        return;
      }
      ts.forEachChild(node, (child) => visit(child, suites));
    };
    visit(source, []);
  }
  return result;
}

function results(report) {
  const root = fs.realpathSync(dir);
  const result = {};
  for (const file of JSON.parse(fs.readFileSync(report, 'utf8')).testResults) {
    result[path.relative(root, file.name)] = {
      loaded: file.status !== 'failed' || file.assertionResults.length > 0,
      cases: file.assertionResults.map((test) => ({ line: test.location?.line ?? 0, status: test.status })),
    };
  }
  return result;
}

process.stdout.write(JSON.stringify(mode === 'list' ? list(rest) : results(rest[0])));
