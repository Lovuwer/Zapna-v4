"use client";

import React, { useId, useRef, type ReactNode } from "react";
import { Select } from "@base-ui/react/select";

// Production subset of the approved V5-003 primitive vocabulary. No prototype
// scenarios or seeded business state cross this interface.
export function Brand() {
  return <div className="catalog-brand"><svg viewBox="0 0 26 30" width="25" height="29" aria-hidden="true"><path fill="currentColor" d="M3 3h21L12 14h11L4 28l6-12H1L13 7H3Z" /></svg><span>zapna</span></div>;
}

export function SetupProgressRail({ current, labels }: { current: number; labels: readonly string[] }) {
  return <ol className="setup-progress-rail" aria-label="Catalog setup progress" tabIndex={0}>
    {labels.map((label, index) => <li key={label} data-state={index < current ? "complete" : index === current ? "current" : "upcoming"} aria-current={index === current ? "step" : undefined}>
      <span className="setup-progress-symbol" aria-hidden="true">{index < current ? "✓" : index + 1}</span><span>{label}</span>
    </li>)}
  </ol>;
}

export function FileUpload({ disabled, fileName, onFile }: { disabled: boolean; fileName?: string; onFile(file: File): void }) {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  return <div className="catalog-file-upload" data-disabled={disabled} onDragOver={(event) => event.preventDefault()} onDrop={(event) => {
    event.preventDefault();
    const file = event.dataTransfer.files[0];
    if (!disabled && file) onFile(file);
  }}>
    <span className="catalog-upload-symbol" aria-hidden="true">↑</span>
    <button type="button" className="catalog-file-trigger" disabled={disabled} onClick={() => input.current?.click()}>{fileName ?? "Choose a file or drop it here"}</button>
    <span id={`${id}-hint`}>CSV or Excel (.xlsx) · Your complete inventory export</span>
    <input ref={input} className="sr-only" tabIndex={-1} id={id} type="file" aria-label="Inventory file" aria-describedby={`${id}-hint`} disabled={disabled} accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" onChange={(event) => {
      const file = event.target.files?.[0];
      if (file && !disabled) onFile(file);
      event.target.value = "";
    }} />
  </div>;
}

export function PreviewFrame({ device, children }: { device: "desktop" | "mobile"; children: ReactNode }) {
  return <div className="customer-preview-frame" data-viewport={device}>
    <div className="customer-preview-browser-bar" aria-hidden="true"><span /><span /><span /><b>Customer store preview</b></div>
    <div className="customer-preview-screen" role="region" aria-label={`${device === "desktop" ? "Desktop" : "Mobile"} customer catalog preview`} tabIndex={0}>{children}</div>
  </div>;
}

// Same accessible Select seam used by the prototype, without importing its
// demo-only state or the rest of its future-workspace controls.
export function AnimatedSelect({ value, onValueChange, options, ariaLabel, disabled = false }: {
  value: string;
  onValueChange(value: string): void;
  options: readonly { value: string; label: string }[];
  ariaLabel: string;
  disabled?: boolean;
}) {
  return <Select.Root items={options} value={value} disabled={disabled} onValueChange={(next) => { if (typeof next === "string") onValueChange(next); }}>
    <Select.Trigger className="catalog-select-trigger" aria-label={ariaLabel}><Select.Value /><Select.Icon aria-hidden="true">⌄</Select.Icon></Select.Trigger>
    <Select.Portal><Select.Positioner className="catalog-select-positioner" sideOffset={6} alignItemWithTrigger={false}>
      <Select.Popup className="catalog-select-popup"><Select.List>
        {options.map((option) => <Select.Item key={option.value} value={option.value} className="catalog-select-option"><Select.ItemText>{option.label}</Select.ItemText><Select.ItemIndicator aria-hidden="true">✓</Select.ItemIndicator></Select.Item>)}
      </Select.List></Select.Popup>
    </Select.Positioner></Select.Portal>
  </Select.Root>;
}
