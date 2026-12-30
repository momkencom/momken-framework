import test from "node:test";
import assert from "node:assert/strict";
import { validateModelDefinition } from "../dist/index.js";

test("accepts a valid model definition", () => {
  const errors = validateModelDefinition({
    name: "contacts.contact",
    fields: [{ name: "name", type: "string", required: true }],
  });
  assert.deepEqual(errors, []);
});

test("rejects invalid namespace and empty fields", () => {
  const errors = validateModelDefinition({ name: "contact", fields: [] });
  assert.ok(errors.some((error) => error.includes("module.model")));
  assert.ok(errors.some((error) => error.includes("at least one field")));
});

test("rejects duplicate and unsupported fields", () => {
  const errors = validateModelDefinition({
    name: "contacts.contact",
    fields: [
      { name: "name", type: "string" },
      { name: "name", type: "unknown" },
    ],
  });
  assert.ok(errors.some((error) => error.includes("Duplicate field")));
  assert.ok(errors.some((error) => error.includes("unsupported type")));
});
