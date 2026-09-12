import React from "react";
import { it, expect } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { AnimatedSelect, FileUpload } from "./catalog-setup-ui";

it("selects a product column through the accessible dropdown", () => {
  let value = "";
  render(<AnimatedSelect value="" ariaLabel="Column" options={[{ value: "", label: "Choose" }, { value: "code", label: "Item Code" }]} onValueChange={(next) => { value = next; }} />);
  fireEvent.click(screen.getByRole("combobox", { name: "Column" }));
  const option = screen.getByRole("option", { name: "Item Code" });
  fireEvent.pointerDown(option);
  fireEvent.click(option);
  expect(value).toBe("code");
  cleanup();
});

it("does not accept a dropped replacement while inventory upload is disabled", () => {
  const files: File[] = [];
  const { container } = render(<FileUpload disabled onFile={(file) => files.push(file)} />);
  const zone = container.querySelector(".catalog-file-upload")!;
  fireEvent.drop(zone, { dataTransfer: { files: [new File(["private inventory"], "inventory.csv")] } });
  expect(files).toEqual([]);
  cleanup();
});
