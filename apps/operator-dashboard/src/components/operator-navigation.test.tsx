import React from "react";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { OperatorNavigation } from "./operator-navigation";

describe("operator navigation", () => {
  it("links only to the bounded import-control-room route", () => {
    render(<OperatorNavigation />);
    expect(screen.getAllByRole("link")).toHaveLength(1);
    expect(screen.getByRole("link", { name: /Imports/ }).getAttribute("href")).toBe("/operator/imports");
  });
});
