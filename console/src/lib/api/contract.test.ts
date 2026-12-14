// @vitest-environment node
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import ts from "typescript";
import { expect, it } from "vitest";

const yaml = createRequire(import.meta.url)("js-yaml") as {
  load(source: string): { paths: Record<string, Record<string, unknown>> };
};
const { paths } = yaml.load(readFileSync("../openapi/openapi.yaml", "utf8"));

function parse(file: string) {
  return ts.createSourceFile(file, readFileSync(file, "utf8"), ts.ScriptTarget.Latest);
}

it("declares every API client method and path in OpenAPI", () => {
  const calls: string[] = [];
  for (const file of ts.sys.readDirectory("src/lib/api", [".ts", ".tsx"], ["**/*.gen.ts", "**/*.test.*"])) {
    const source = parse(file);
    function visit(node: ts.Node) {
      if (ts.isCallExpression(node) && ts.isPropertyAccessExpression(node.expression)
        && node.expression.expression.getText(source) === "api") {
        const method = node.expression.name.text;
        if (method !== "use") {
          const path = node.arguments[0];
          if (!path || !ts.isStringLiteralLike(path)) throw new Error(`Unresolved API call in ${file}: ${node.getText(source)}`);
          const call = `${method} ${path.text}`;
          calls.push(call);
          expect(paths[path.text], call).toHaveProperty(method.toLowerCase());
        }
      }
      ts.forEachChild(node, visit);
    }
    visit(source);
  }
  expect(calls.length).toBeGreaterThan(0);
});

it("includes every OpenAPI path in the generated paths interface", () => {
  const schema = parse("src/lib/api/schema.gen.ts");
  const generated = new Set<string>();
  for (const statement of schema.statements) {
    if (!ts.isInterfaceDeclaration(statement) || statement.name.text !== "paths") continue;
    for (const member of statement.members) {
      if (member.name && ts.isStringLiteral(member.name)) generated.add(member.name.text);
    }
  }
  expect(Object.keys(paths).length).toBeGreaterThan(0);
  expect(Object.keys(paths).filter((path) => !generated.has(path))).toEqual([]);
});
