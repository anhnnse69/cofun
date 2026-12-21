const SNOWFLAKE_PATTERN = /^[1-9]\d{0,18}$/;

export function isSnowflakeString(value: unknown): value is string {
  return typeof value === "string" && SNOWFLAKE_PATTERN.test(value);
}

export function toSnowflakeString(value: bigint | string): string {
  const normalized = typeof value === "bigint" ? value.toString() : value.trim();
  if (!isSnowflakeString(normalized) || (typeof value === "bigint" && value <= 0n)) {
    throw new TypeError("Snowflake must be a positive decimal string or bigint");
  }
  return normalized;
}

export function assertNever(value: never): never {
  throw new Error(`Unexpected value: ${String(value)}`);
}
