import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { isSnowflakeString, toSnowflakeString } from "./index.ts";

describe("snowflake helpers", () => {
  it("accepts positive bigint and decimal string", () => {
    assert.equal(toSnowflakeString(1900000000000000000n), "1900000000000000000");
    assert.equal(toSnowflakeString("1900000000000000000"), "1900000000000000000");
    assert.equal(isSnowflakeString("1"), true);
  });

  it("trims string input", () => {
    assert.equal(toSnowflakeString("  42  "), "42");
  });

  it("rejects zero, leading zero, negative and non-numeric values", () => {
    for (const value of ["0", "01", "-1", "12a", ""]) {
      assert.equal(isSnowflakeString(value), false);
      assert.throws(() => toSnowflakeString(value), TypeError);
    }
    assert.throws(() => toSnowflakeString(0n), TypeError);
  });
});
