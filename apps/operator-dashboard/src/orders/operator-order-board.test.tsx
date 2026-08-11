import React from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { OperatorOrderBoardView, type OperatorOrderBoardState } from "./operator-order-board-route";

describe("operator order board", () => {
  it("renders the real server projection without operator fulfillment controls", () => {
    render(<OperatorOrderBoardView state={state({
      kind: "ready",
      orders: [{
        order_id: "55555555-5555-4555-8555-555555555555",
        order_number: "ZPN-1001",
        payment_method: "cod",
        status: "packed",
        lines: [{
          listing_id: "66666666-6666-4666-8666-666666666666",
          product_id: "77777777-7777-4777-8777-777777777777",
          order_line_id: "88888888-8888-4888-8888-888888888888",
          approved_name: "Toor dal",
          quantity: 2,
          state: "picked",
          unit_price_paise: 15900,
          line_total_paise: 31800,
          pack_snapshot: {}
        }],
        subtotal_paise: 31800,
        delivery_fee_paise: 2500,
        total_paise: 34300,
        cod_due_paise: 34300,
        cod_collected_paise: 0,
        picker_task_state: "packed",
        delivery_task_state: "available",
        window_snapshot: {},
        updated_at: "2026-08-12T00:00:00Z",
        version: 7
      }]
    })} onRetry={() => {}} />);

    expect(screen.getByRole("heading", { name: "Orders" })).toBeTruthy();
    expect(screen.getByText("ZPN-1001")).toBeTruthy();
    expect(screen.getByText("55555555-5555-4555-8555-555555555555")).toBeTruthy();
    expect(screen.getByText("Toor dal")).toBeTruthy();
    expect(screen.getByText("Packed")).toBeTruthy();
    expect(screen.getByText("Awaiting rider claim")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /claim|pick|pack|deliver|assign/i })).toBeNull();
  });

  it("distinguishes an authoritative empty board from a dependency failure", () => {
    const { rerender } = render(<OperatorOrderBoardView state={state({ kind: "empty" })} onRetry={() => {}} />);
    expect(screen.getByRole("heading", { name: "No orders yet" })).toBeTruthy();

    const retry = vi.fn();
    rerender(<OperatorOrderBoardView state={state({ kind: "error", message: "The order service is unavailable." })} onRetry={retry} />);
    expect(screen.getByRole("alert")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry orders" }));
    expect(retry).toHaveBeenCalledOnce();
  });

  it("does not infer progress while the protected request is loading", () => {
    render(<OperatorOrderBoardView state={state({ kind: "loading" })} onRetry={() => {}} />);
    expect(screen.getByRole("heading", { name: "Loading persisted orders" })).toBeTruthy();
    expect(screen.queryByText(/No orders yet/)).toBeNull();
  });
});

function state(input: OperatorOrderBoardState): OperatorOrderBoardState {
  return input;
}
