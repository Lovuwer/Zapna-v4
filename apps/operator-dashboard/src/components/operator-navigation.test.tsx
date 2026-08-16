import React from "react";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { OperatorNavigation } from "./operator-navigation";

const { usePathname } = vi.hoisted(() => ({
  usePathname: vi.fn(() => "/operator/imports")
}));
vi.mock("next/navigation", () => ({ usePathname }));

describe("operator navigation", () => {
  afterEach(cleanup);

  beforeEach(() => {
    usePathname.mockReturnValue("/operator/imports");
  });

  it("links to imports, catalogue images, persisted orders, and pilot settings", () => {
    render(<OperatorNavigation />);
    expect(screen.getAllByRole("link")).toHaveLength(4);
    expect(screen.getByRole("link", { name: /Imports/ }).getAttribute("href")).toBe("/operator/imports");
    expect(screen.getByRole("link", { name: /Catalogue/ }).getAttribute("href")).toBe("/operator/catalog");
    expect(screen.getByRole("link", { name: /Orders/ }).getAttribute("href")).toBe("/operator/orders");
    expect(screen.getByRole("link", { name: /Settings/ }).getAttribute("href")).toBe("/operator/settings");
    expect(screen.getByRole("link", { name: /Imports/ }).getAttribute("aria-current")).toBe("page");
  });

  it("marks the current order route instead of hard-coding imports", () => {
    usePathname.mockReturnValue("/operator/orders");
    render(<OperatorNavigation />);
    expect(screen.getByRole("link", { name: /Orders/ }).getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("link", { name: /Imports/ }).getAttribute("aria-current")).toBeNull();
  });
});
