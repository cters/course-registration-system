import { describe, expect, it, vi } from "vitest";
import { parseWeeks } from "./parse-weeks";

describe("parseWeeks", () => {
  describe("empty-ish input", () => {
    it("returns [] for undefined", () => {
      expect(parseWeeks(undefined)).toEqual([]);
    });

    it("returns [] for null", () => {
      expect(parseWeeks(null)).toEqual([]);
    });

    it("returns [] for empty string", () => {
      expect(parseWeeks("")).toEqual([]);
    });

    it("returns [] for whitespace-only string", () => {
      expect(parseWeeks("   \n\t  ")).toEqual([]);
    });
  });

  describe("single numbers and simple lists", () => {
    it("parses a single number", () => {
      expect(parseWeeks("3")).toEqual([3]);
    });

    it("parses comma-separated list", () => {
      expect(parseWeeks("1,2,3")).toEqual([1, 2, 3]);
    });

    it("parses semicolon-separated list", () => {
      expect(parseWeeks("1;2;3")).toEqual([1, 2, 3]);
    });

    it("parses whitespace-separated list", () => {
      expect(parseWeeks("1 2 3")).toEqual([1, 2, 3]);
    });

    it("parses mixed separators", () => {
      expect(parseWeeks("1, 2;3   4")).toEqual([1, 2, 3, 4]);
    });

    it("deduplicates and sorts ascending", () => {
      expect(parseWeeks("3,1,2,3,2,1")).toEqual([1, 2, 3]);
    });
  });

  describe("range syntax", () => {
    it('parses pipe range like "1|5"', () => {
      expect(parseWeeks("1|5")).toEqual([1, 2, 3, 4, 5]);
    });

    it('parses hyphen range like "2-4"', () => {
      expect(parseWeeks("2-4")).toEqual([2, 3, 4]);
    });

    it("parses reversed pipe range via mocked inclusive range", () => {
      expect(parseWeeks("5|2")).toEqual([2, 3, 4, 5]);
    });

    it("parses reversed hyphen range via mocked inclusive range", () => {
      expect(parseWeeks("4-2")).toEqual([2, 3, 4]);
    });
  });

  describe("pipe as list separator", () => {
    it('treats "35|36|37|40" as a list, not a range', () => {
      expect(parseWeeks("35|36|37|40")).toEqual([35, 36, 37, 40]);
    });

    it('treats "1|2|3" as a list, not a range', () => {
      expect(parseWeeks("1|2|3")).toEqual([1, 2, 3]);
    });
  });

  describe("mixed expressions", () => {
    it('parses mixed input like "1|5,7,9-12"', () => {
      expect(parseWeeks("1|5,7,9-12")).toEqual([
        1, 2, 3, 4, 5, 7, 9, 10, 11, 12,
      ]);
    });

    it("parses mixed list/range with deduplication", () => {
      expect(parseWeeks("1,2,2|4,3-5")).toEqual([1, 2, 3, 4, 5]);
    });

    it("parses mixed separators with surrounding spaces", () => {
      expect(parseWeeks(" 1|3 ; 5  7-8, 10 ")).toEqual([1, 2, 3, 5, 7, 8, 10]);
    });
  });

  describe("invalid / partially invalid tokens", () => {
    it("ignores completely invalid tokens", () => {
      expect(parseWeeks("abc,def")).toEqual([]);
    });

    it("ignores invalid tokens but keeps valid ones", () => {
      expect(parseWeeks("1,abc,3")).toEqual([1, 3]);
    });

    it('treats "1|x" as pipe-list token and keeps only valid numeric part', () => {
      expect(parseWeeks("1|x")).toEqual([1]);
    });

    it('treats "x|3" as pipe-list token and keeps only valid numeric part', () => {
      expect(parseWeeks("x|3")).toEqual([3]);
    });

    it('ignores malformed hyphen token like "1-2-3"', () => {
      expect(parseWeeks("1-2-3")).toEqual([]);
    });

    it('ignores standalone pipe token "|"', () => {
      expect(parseWeeks("|")).toEqual([]);
    });

    it('ignores standalone hyphen token "-"', () => {
      expect(parseWeeks("-")).toEqual([]);
    });
  });

  describe("current behavior with spaces around range delimiters", () => {
    it('does NOT treat "1 | 5" as a range; current behavior becomes [1, 5]', () => {
      expect(parseWeeks("1 | 5")).toEqual([1, 5]);
    });

    it('does NOT treat "1 - 5" as a range; current behavior becomes [1, 5]', () => {
      expect(parseWeeks("1 - 5")).toEqual([1, 5]);
    });
  });

  describe("number coercion quirks in current implementation", () => {
    it("accepts leading-zero numbers", () => {
      expect(parseWeeks("01,002")).toEqual([1, 2]);
    });

    it("accepts decimal tokens as finite numbers in current behavior", () => {
      expect(parseWeeks("1.5,2")).toEqual([1.5, 2]);
    });
  });
});
