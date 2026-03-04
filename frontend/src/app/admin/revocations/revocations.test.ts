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
