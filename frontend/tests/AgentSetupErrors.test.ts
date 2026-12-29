import { afterEach, describe, expect, it } from "vitest";
import { describeError } from "../src/lib/i18n/errors";
import { setLocale } from "../src/lib/i18n";

afterEach(() => setLocale("en"));

describe("agent setup error localization", () => {
  it("explains existing rule conflicts before another installation is attempted", () => {
    setLocale("es");
    const message = describeError('[agent_setup_failed] {"reason":"rule_conflict"}');
    expect(message).toContain("regla existente");
    expect(message).toContain("Reglas");
    expect(message).not.toContain("rule_conflict");
  });

  it("explains a missing CLI in Spanish without showing machine-only reason codes", () => {
    setLocale("es");
    const message = describeError(
      '[agent_setup_failed] {"reason":"cli_missing","executable":"agentsync-cli"}'
    );
    expect(message).toContain("No se encontró");
    expect(message).toContain("agentsync-cli");
    expect(message).not.toContain("cli_missing");
  });

  it("interpolates the unsupported client and uses a safe fallback for unknown reasons", () => {
    setLocale("en");
    expect(
      describeError('[agent_setup_failed] {"reason":"mcp_unsupported","agent":"Hermes"}')
    ).toContain("Hermes");
    expect(describeError('[agent_setup_failed] {"reason":"future_reason"}')).toContain(
      "agent setup"
    );
  });
});
