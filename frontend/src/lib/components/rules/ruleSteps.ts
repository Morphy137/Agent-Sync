import {
  TRANSFORM_NONE,
  TRANSFORM_FORCED_MODE,
  hasErrors,
  type DestinationDraft,
  type RuleFormErrors,
} from "./ruleUi";

/** The three screens of the rule editor, in order. */
export const STEPS = ["source", "destination", "options"] as const;
export type RuleStep = (typeof STEPS)[number];

export const FIRST_STEP: RuleStep = STEPS[0];
export const LAST_STEP: RuleStep = STEPS[STEPS.length - 1];

export function stepIndex(step: RuleStep): number {
  return STEPS.indexOf(step);
}

/** Only the errors whose field lives on the given step. */
export function stepErrors(errors: RuleFormErrors, step: RuleStep): RuleFormErrors {
  switch (step) {
    case "source":
      return { source: errors.source, byDestination: {} };
    case "destination":
      return { destinations: errors.destinations, byDestination: errors.byDestination };
    case "options":
      return { name: errors.name, scope: errors.scope, byDestination: {} };
  }
}

/** Errors of the listed steps only (used to show errors for steps the user already tried). */
export function errorsForSteps(errors: RuleFormErrors, steps: readonly RuleStep[]): RuleFormErrors {
  const merged: RuleFormErrors = { byDestination: {} };
  for (const step of steps) {
    const part = stepErrors(errors, step);
    if (part.name) merged.name = part.name;
    if (part.source) merged.source = part.source;
    if (part.scope) merged.scope = part.scope;
    if (part.destinations) merged.destinations = part.destinations;
    Object.assign(merged.byDestination, part.byDestination);
  }
  return merged;
}

/** Steps that contain at least one error, in step order. */
export function invalidSteps(errors: RuleFormErrors): RuleStep[] {
  return STEPS.filter((step) => hasErrors(stepErrors(errors, step)));
}

/** Uniform names of the places a rule talks about: Repository, This PC and Server. */
export type Place = "repo" | "local" | "server";

export function placeOfSource(origin: string | undefined): Place {
  if (origin === "subscription") return "server";
  return origin === "local" ? "local" : "repo";
}

/** Which plain-language explanation applies to a destination's direction. */
export type DirectionExplanation = "two_way" | "one_way" | "create_only" | "read_only";

export function directionExplanation(
  draft: Pick<DestinationDraft, "mode" | "transform">,
  sourceIsDir: boolean,
  sourceOrigin: string | undefined
): DirectionExplanation {
  const transformed = !sourceIsDir && draft.transform !== TRANSFORM_NONE;
  const mode = transformed ? TRANSFORM_FORCED_MODE : draft.mode;
  if (mode === "two_way" && sourceOrigin === "subscription") return "read_only";
  return mode;
}
