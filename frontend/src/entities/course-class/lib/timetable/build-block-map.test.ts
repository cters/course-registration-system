import { describe, expect, it } from "vitest";
import { buildBlockMap, getMaxCol } from "./build-block-map";
import type { Block } from "../../model/timetable";

const makeBlock = ({
  key,
  ...overrides
}: Partial<Block> & Pick<Block, "key">): Block => ({
  dayIndex: 1,
  startPeriod: 1,
  span: 1,
  key,
  content: () => null,
  ...overrides,
});

describe("buildBlockMap", () => {
  it("returns an empty map when blocks is empty", () => {
    const result = buildBlockMap([]);

    expect(result).toBeInstanceOf(Map);
    expect(result.size).toBe(0);
  });

  it("creates separate day buckets", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 1, span: 2 });
    const b2 = makeBlock({ key: "b", dayIndex: 2, startPeriod: 1, span: 2 });

    const result = buildBlockMap([b1, b2]);

    expect(result.size).toBe(2);
    expect(result.get("1")).toEqual([
      {
        block: [b1],
        start: 1,
        span: 2,
        numCols: 1,
      },
    ]);
    expect(result.get("2")).toEqual([
      {
        block: [b2],
        start: 1,
        span: 2,
        numCols: 1,
      },
    ]);
  });

  it("merges blocks with the same start and span into one cluster", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 2, span: 2 });
    const b2 = makeBlock({ key: "b", dayIndex: 1, startPeriod: 2, span: 2 });

    const result = buildBlockMap([b1, b2]);
    const dayBlocks = result.get("1");

    expect(dayBlocks).toHaveLength(1);
    expect(dayBlocks?.[0]).toEqual({
      block: [b1, b2],
      start: 2,
      span: 2,
      numCols: 1,
    });
  });

  it("merges an overlapping block into the same cluster when it is fully inside", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 2, span: 4 }); // [2,6)
    const b2 = makeBlock({ key: "b", dayIndex: 1, startPeriod: 3, span: 2 }); // [3,5)

    const result = buildBlockMap([b1, b2]);
    const dayBlocks = result.get("1");

    expect(dayBlocks).toHaveLength(1);
    expect(dayBlocks?.[0]).toEqual({
      block: [b1, b2],
      start: 2,
      span: 4,
      numCols: 1,
    });
  });

  it("extends cluster span when an overlapping block goes beyond current span", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 2, span: 2 }); // [2,4)
    const b2 = makeBlock({ key: "b", dayIndex: 1, startPeriod: 3, span: 3 }); // [3,6)

    const result = buildBlockMap([b1, b2]);
    const dayBlocks = result.get("1");

    expect(dayBlocks).toHaveLength(1);
    expect(dayBlocks?.[0]).toEqual({
      block: [b1, b2],
      start: 2,
      span: 4, // extended to cover [2,6)
      numCols: 1,
    });
  });

  it("creates a new cluster when blocks do not overlap", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 1, span: 2 }); // [1,3)
    const b2 = makeBlock({ key: "b", dayIndex: 1, startPeriod: 4, span: 2 }); // [4,6)

    const result = buildBlockMap([b1, b2]);
    const dayBlocks = result.get("1");

    expect(dayBlocks).toHaveLength(2);
    expect(dayBlocks).toEqual([
      {
        block: [b1],
        start: 1,
        span: 2,
        numCols: 1,
      },
      {
        block: [b2],
        start: 4,
        span: 2,
        numCols: 1,
      },
    ]);
  });

  it("keeps different days independent even if time overlaps", () => {
    const b1 = makeBlock({ key: "a", dayIndex: 1, startPeriod: 2, span: 3 });
    const b2 = makeBlock({ key: "b", dayIndex: 2, startPeriod: 2, span: 3 });

    const result = buildBlockMap([b1, b2]);

    expect(result.get("1")).toHaveLength(1);
    expect(result.get("2")).toHaveLength(1);
    expect(result.get("1")?.[0].block).toEqual([b1]);
    expect(result.get("2")?.[0].block).toEqual([b2]);
  });
});

describe("getMaxCol", () => {
  it("returns 0 for empty blocks", () => {
    expect(getMaxCol([], 1, 4)).toBe(0);
  });

  it("returns 1 when blocks do not overlap", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 1 }), // [1,2)
      makeBlock({ key: "b", startPeriod: 2, span: 1 }), // [2,3)
      makeBlock({ key: "c", startPeriod: 3, span: 1 }), // [3,4)
    ];

    expect(getMaxCol(blocks, 1, 4)).toBe(1);
  });

  it("returns 2 when two blocks overlap", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 3 }), // [1,4)
      makeBlock({ key: "b", startPeriod: 2, span: 2 }), // [2,4)
    ];

    expect(getMaxCol(blocks, 1, 4)).toBe(2);
  });

  it("returns 3 when three blocks overlap at the same time", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 4 }), // [1,5)
      makeBlock({ key: "b", startPeriod: 2, span: 2 }), // [2,4)
      makeBlock({ key: "c", startPeriod: 3, span: 2 }), // [3,5)
    ];

    expect(getMaxCol(blocks, 1, 5)).toBe(3);
  });

  it("does not count touching edges as overlap", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 1 }), // [1,2)
      makeBlock({ key: "b", startPeriod: 2, span: 1 }), // [2,3)
    ];

    expect(getMaxCol(blocks, 1, 3)).toBe(1);
  });

  it("ignores parts outside the cluster range", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 10 }), // [1,11)
      makeBlock({ key: "b", startPeriod: 20, span: 2 }), // [20,22), outside
      makeBlock({ key: "c", startPeriod: 3, span: 2 }), // [3,5)
    ];

    expect(getMaxCol(blocks, 2, 4)).toBe(2); // cluster [2,6)
  });

  it("returns 0 when no block intersects the cluster", () => {
    const blocks = [
      makeBlock({ key: "a", startPeriod: 1, span: 1 }), // [1,2)
      makeBlock({ key: "b", startPeriod: 10, span: 2 }), // [10,12)
    ];

    expect(getMaxCol(blocks, 4, 3)).toBe(0); // cluster [4,7)
  });
});
