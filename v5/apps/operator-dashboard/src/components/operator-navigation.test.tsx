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

  it("uses the focused catalog-setup shell on the first-import route", () => {
    render(<OperatorNavigation />);
    expect(screen.getByRole("banner")).toBeTruthy();
    expect(screen.getByText("Setup in progress")).toBeTruthy();
    expect(screen.queryAllByRole("link")).toHaveLength(0);
  });

  it("keeps the permanent workspace navigation on live operator routes", () => {
    usePathname.mockReturnValue("/operator/orders");
    render(<OperatorNavigation />);
    expect(screen.getAllByRole("link")).toHaveLength(4);
    expect(screen.getByRole("link", { name: /Catalogue/ }).getAttribute("href")).toBe("/operator/catalog");
    expect(screen.getByRole("link", { name: /Orders/ }).getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("link", { name: /Imports/ }).getAttribute("aria-current")).toBeNull();
  });
});
