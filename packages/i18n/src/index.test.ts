import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { DEFAULT_LOCALE, hasTranslation, resolveLocale, t } from "./index.ts";

describe("i18n", () => {
  it("uses English as the default locale", () => {
    assert.equal(DEFAULT_LOCALE, "en");
    assert.equal(t("en", "common.ok"), "OK");
  });

  it("falls back to English for missing Vietnamese keys", () => {
    assert.equal(hasTranslation("vi", "room.empty"), false);
    assert.equal(t("vi", "room.empty"), "No messages yet");
  });

  it("keeps translated Vietnamese skeleton keys", () => {
    assert.equal(t("vi", "common.cancel"), "Hủy");
  });

  it("interpolates parameters", () => {
    assert.equal(t("en", "room.greeting", { name: "Anh" }), "Hello, Anh");
  });

  it("resolves unknown locales to the default", () => {
    assert.equal(resolveLocale("fr"), "en");
    assert.equal(resolveLocale(undefined), "en");
  });
});
