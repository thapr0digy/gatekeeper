import { describe, expect, test } from "bun:test";
import { statusBadgeClass, driftTypeLabel, formatTime } from "./page";

describe("statusBadgeClass", () => {
  test("returns orange for pending status", () => {
    const cls = statusBadgeClass("pending");
    expect(cls).toContain("bg-orange-100");
    expect(cls).toContain("text-orange-800");
  });

  test("returns green for removed status", () => {
    const cls = statusBadgeClass("removed");
    expect(cls).toContain("bg-green-100");
    expect(cls).toContain("text-green-800");
  });

  test("returns blue for approved status", () => {
    const cls = statusBadgeClass("approved");
    expect(cls).toContain("bg-blue-100");
    expect(cls).toContain("text-blue-800");
  });

  test("returns slate for ignored status", () => {
    const cls = statusBadgeClass("ignored");
    expect(cls).toContain("bg-slate-100");
    expect(cls).toContain("text-slate-800");
  });

  test("returns empty string for unknown status", () => {
    expect(statusBadgeClass("something.else")).toBe("");
  });
});

describe("driftTypeLabel", () => {
  test("returns Unauthorized Access for unauthorized_access", () => {
    expect(driftTypeLabel("unauthorized_access")).toBe("Unauthorized Access");
  });

  test("returns Missing Access for missing_access", () => {
    expect(driftTypeLabel("missing_access")).toBe("Missing Access");
  });

  test("passes through unknown drift type strings as-is", () => {
    expect(driftTypeLabel("some_other_type")).toBe("some_other_type");
  });
});

describe("formatTime", () => {
  test("returns relative time for valid date", () => {
    const recent = new Date(Date.now() - 60_000).toISOString();
    const result = formatTime(recent);
    expect(result).toContain("ago");
  });

  test("returns dash for undefined", () => {
    expect(formatTime(undefined)).toBe("—");
  });

  test("returns dash for empty string", () => {
    expect(formatTime("")).toBe("—");
  });

  test("returns Unknown for invalid date", () => {
    expect(formatTime("not-a-date")).toBe("Unknown");
  });
});
