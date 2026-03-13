import { describe, expect, test } from "bun:test";
import { statusBadgeClass, statusLabel, formatTime } from "./page";

describe("statusBadgeClass", () => {
  test("returns green for completed actions", () => {
    const cls = statusBadgeClass("revocation.completed");
    expect(cls).toContain("bg-green-100");
    expect(cls).toContain("text-green-800");
  });

  test("returns red for failed actions", () => {
    const cls = statusBadgeClass("revocation.failed");
    expect(cls).toContain("bg-red-100");
    expect(cls).toContain("text-red-800");
  });

  test("returns blue for queued actions", () => {
    const cls = statusBadgeClass("revocation.queued");
    expect(cls).toContain("bg-blue-100");
    expect(cls).toContain("text-blue-800");
  });

  test("returns slate for skipped actions", () => {
    const cls = statusBadgeClass("revocation.skipped");
    expect(cls).toContain("bg-slate-100");
    expect(cls).toContain("text-slate-800");
  });

  test("returns purple for resolved actions", () => {
    const cls = statusBadgeClass("revocation.resolved");
    expect(cls).toContain("bg-purple-100");
    expect(cls).toContain("text-purple-800");
  });

  test("returns empty string for unknown actions", () => {
    expect(statusBadgeClass("something.else")).toBe("");
  });
});

describe("statusLabel", () => {
  test("returns Completed for completed actions", () => {
    expect(statusLabel("revocation.completed")).toBe("Completed");
  });

  test("returns Failed for failed actions", () => {
    expect(statusLabel("revocation.failed")).toBe("Failed");
  });

  test("returns Queued for queued actions", () => {
    expect(statusLabel("revocation.queued")).toBe("Queued");
  });

  test("returns Skipped for skipped actions", () => {
    expect(statusLabel("revocation.skipped")).toBe("Skipped");
  });

  test("returns Resolved for resolved actions", () => {
    expect(statusLabel("revocation.resolved")).toBe("Resolved");
  });

  test("passes through unknown action strings as-is", () => {
    expect(statusLabel("something.unknown")).toBe("something.unknown");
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

  test("returns Unknown for invalid date", () => {
    expect(formatTime("not-a-date")).toBe("Unknown");
  });
});

describe("statusBadgeClass — extended", () => {
  test("completed class includes border-transparent and hover variant", () => {
    const cls = statusBadgeClass("revocation.completed");
    expect(cls).toContain("border-transparent");
    expect(cls).toContain("hover:bg-green-100");
  });

  test("failed class includes border-transparent and hover variant", () => {
    const cls = statusBadgeClass("revocation.failed");
    expect(cls).toContain("border-transparent");
    expect(cls).toContain("hover:bg-red-100");
  });

  test("queued class includes border-transparent and hover variant", () => {
    const cls = statusBadgeClass("revocation.queued");
    expect(cls).toContain("border-transparent");
    expect(cls).toContain("hover:bg-blue-100");
  });

  test("skipped class includes border-transparent and hover variant", () => {
    const cls = statusBadgeClass("revocation.skipped");
    expect(cls).toContain("border-transparent");
    expect(cls).toContain("hover:bg-slate-100");
  });

  test("resolved class includes border-transparent and hover variant", () => {
    const cls = statusBadgeClass("revocation.resolved");
    expect(cls).toContain("border-transparent");
    expect(cls).toContain("hover:bg-purple-100");
  });

  test("returns empty string for empty string input", () => {
    expect(statusBadgeClass("")).toBe("");
  });

  test("returns empty string for partial match like 'complete' without trailing d", () => {
    expect(statusBadgeClass("complete")).toBe("");
  });
});

describe("statusLabel — extended", () => {
  test("returns empty string as-is for empty string input", () => {
    expect(statusLabel("")).toBe("");
  });

  test("returns 'null' string as-is for 'null' input", () => {
    expect(statusLabel("null")).toBe("null");
  });
});

describe("formatTime — extended", () => {
  test("returns em dash for empty string input", () => {
    expect(formatTime("")).toBe("—");
  });

  test("does not crash for a date far in the future", () => {
    const future = new Date("2099-12-31T23:59:59Z").toISOString();
    const result = formatTime(future);
    expect(typeof result).toBe("string");
    expect(result.length).toBeGreaterThan(0);
    expect(result).not.toBe("Unknown");
    expect(result).not.toBe("—");
  });

  test("returns relative time containing 'ago' for a valid ISO date string in the past", () => {
    const past = new Date(Date.now() - 3600_000).toISOString();
    const result = formatTime(past);
    expect(result).toContain("ago");
  });
});
