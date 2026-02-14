// Example test file to demonstrate Bun's built-in test runner
import { test, expect, describe } from "bun:test";

describe("Bun Test Runner", () => {
  test("basic arithmetic", () => {
    expect(2 + 2).toBe(4);
    expect(10 - 5).toBe(5);
    expect(3 * 4).toBe(12);
  });

  test("string operations", () => {
    expect("hello".toUpperCase()).toBe("HELLO");
    expect("world".length).toBe(5);
    expect("test".includes("es")).toBe(true);
  });

  test("async operations", async () => {
    const promise = new Promise(resolve => setTimeout(() => resolve("done"), 10));
    const result = await promise;
    expect(result).toBe("done");
  });
});

// Example utility function for testing
export function calculateRiskLevel(factors: { sensitivity: string; type: string; criticality: string }) {
  const { sensitivity, type, criticality } = factors;

  // Simplified risk calculation
  if (type === "External" && sensitivity === "PII" && criticality === "Mission Critical") {
    return "Critical";
  }
  if (type === "Internal" && sensitivity === "Public" && criticality === "Nice to Have") {
    return "Standard";
  }
  return "Sensitive";
}

describe("Risk Level Calculator", () => {
  test("calculates critical risk correctly", () => {
    const factors = {
      sensitivity: "PII",
      type: "External",
      criticality: "Mission Critical"
    };
    expect(calculateRiskLevel(factors)).toBe("Critical");
  });

  test("calculates standard risk correctly", () => {
    const factors = {
      sensitivity: "Public",
      type: "Internal",
      criticality: "Nice to Have"
    };
    expect(calculateRiskLevel(factors)).toBe("Standard");
  });

  test("defaults to sensitive for unknown combinations", () => {
    const factors = {
      sensitivity: "Source Code",
      type: "External",
      criticality: "Important"
    };
    expect(calculateRiskLevel(factors)).toBe("Sensitive");
  });
});