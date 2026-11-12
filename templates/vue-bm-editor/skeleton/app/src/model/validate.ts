import type { BootstrapMetamodel } from "../types/editor";
import type { Docs } from "./types";
import { validateBir } from "./validate-bir";
import { validatePs } from "./validate-ps";
import {
  metamodelFieldTypes,
  metamodelPatterns,
  regexOf,
  type ClientIssue,
  type IssueInput,
  type ValidationContext,
} from "./validation-shared";

/**
 * Validate the working copy before it is written. The compiler remains the
 * authority: these checks mirror the rules whose shape the editor can decide
 * (required values, identifier spelling, references, cross-document
 * consistency) so a normal edit never reaches the server as a guaranteed
 * rejection. Semantic checks that need the compiler (CEL, pattern expansion,
 * target lowering) are deliberately left to the backend.
 */
export function validateModel(docs: Docs, metamodel: BootstrapMetamodel | null): ClientIssue[] {
  const issues: ClientIssue[] = [];
  let nextId = 0;
  const push = (issue: IssueInput): void => {
    issues.push({ ...issue, id: `issue-${nextId++}` });
  };
  const identifiers = metamodel?.identifiers;
  const ctx: ValidationContext = {
    docs,
    metamodel,
    version: typeof docs.bir.version === "string" ? docs.bir.version : "",
    issues,
    push,
    fieldTypes: metamodelFieldTypes(metamodel),
    patternEntries: metamodelPatterns(metamodel),
    identifier: (kind) => regexOf(identifiers?.[kind]),
  };
  validateBir(ctx);
  validatePs(ctx);
  return issues;
}

export function errorsOf(issues: ClientIssue[]): ClientIssue[] {
  return issues.filter((issue) => issue.severity === "error");
}

export function issuesFor(issues: ClientIssue[], filter: Partial<Pick<ClientIssue, "scope" | "entityName" | "viewId" | "tab">>): ClientIssue[] {
  return issues.filter((issue) =>
    Object.entries(filter).every(([key, value]) => value === undefined || issue[key as keyof ClientIssue] === value),
  );
}

export type { ClientIssue };
