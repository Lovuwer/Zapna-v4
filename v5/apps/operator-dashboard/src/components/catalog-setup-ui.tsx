"use client";

import React, { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Select } from "@base-ui/react/select";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import { Check, ChevronDown, Upload } from "lucide-react";

// Production subset of the approved V5-003 primitive vocabulary. No prototype
// scenarios or seeded business state cross this interface.
export function Brand() {
  return <div className="brand catalog-brand"><svg viewBox="0 0 26 30" width="25" height="29" aria-hidden="true"><path fill="currentColor" d="M3 3h21L12 14h11L4 28l6-12H1L13 7H3Z" /></svg><span>zapna</span></div>;
}

export function SetupProgressRail({ current, labels }: { current: number; labels: readonly string[] }) {
  const reduceMotion = useReducedMotion();
  return <ol className="setup-progress-rail" aria-label="Catalog setup progress" tabIndex={0}>
    {labels.map((label, index) => {
      const state = index < current ? "complete" : index === current ? "current" : "upcoming";
      return <li key={label} data-state={state} aria-current={state === "current" ? "step" : undefined}>
        <span className="setup-progress-marker" aria-hidden="true">
          {state === "current" ? <motion.span className="setup-progress-active" initial={reduceMotion ? false : { opacity: 0, scale: 0.9 }} animate={{ opacity: 1, scale: 1 }} transition={reduceMotion ? { duration: 0 } : { type: "spring", stiffness: 520, damping: 42, mass: 0.72 }} /> : null}
          <AnimatePresence initial={false} mode="wait">
            <motion.span key={state === "complete" ? "check" : "number"} className="setup-progress-symbol" initial={reduceMotion ? false : { opacity: 0, scale: 0.82 }} animate={{ opacity: 1, scale: 1 }} exit={reduceMotion ? { opacity: 0 } : { opacity: 0, scale: 0.82 }} transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}>
              {state === "complete" ? <Check size={14} strokeWidth={1.8} /> : index + 1}
            </motion.span>
          </AnimatePresence>
        </span>
        <motion.span className="setup-progress-label" animate={{ opacity: state === "upcoming" ? 0.72 : 1 }} transition={{ duration: reduceMotion ? 0 : 0.16 }}>{label}</motion.span>
        {index < labels.length - 1 ? <span className="setup-progress-connector" data-complete={index < current || undefined} aria-hidden="true" /> : null}
      </li>;
    })}
  </ol>;
}

export function SetupStepTransition({ stepKey, children }: { stepKey: string; children: ReactNode }) {
  const reduceMotion = useReducedMotion();
  // A replaced catalog step can contain trusted source evidence (for example,
  // the detected table for a file the operator has just replaced). Never keep
  // that outgoing DOM mounted for an exit animation. The new step may animate
  // in, but stale evidence is removed synchronously with the state change.
  return <motion.div key={stepKey} data-step-key={stepKey} className="onboarding-step" initial={reduceMotion ? false : { opacity: 0, y: 5 }} animate={{ opacity: 1, y: 0 }} transition={reduceMotion ? { duration: 0 } : { duration: 0.17, ease: [0.22, 1, 0.36, 1] }}>
    {children}
  </motion.div>;
}

export function Disclosure({
  title,
  children,
  defaultOpen = false,
}: {
  title: string;
  children: ReactNode;
  defaultOpen?: boolean;
}) {
  const [open, setOpen] = useState(defaultOpen);
  const panelId = useId();
  const reduceMotion = useReducedMotion();
  return <div className="disclosure">
    <button
      type="button"
      className="disclosure-trigger"
      aria-expanded={open}
      aria-controls={panelId}
      onClick={() => setOpen((value) => !value)}
    >
      <span>{title}</span>
      <motion.span
        className="disclosure-chevron"
        aria-hidden="true"
        animate={{ rotate: open ? 180 : 0 }}
        transition={{ duration: reduceMotion ? 0 : 0.18, ease: [0.22, 1, 0.36, 1] }}
      >
        <ChevronDown size={16} strokeWidth={1.8} />
      </motion.span>
    </button>
    <AnimatePresence initial={false} mode="popLayout">
      {open ? <motion.div
        id={panelId}
        className="disclosure-panel"
        layout="position"
        initial={reduceMotion ? false : { opacity: 0, y: -4 }}
        animate={{ opacity: 1, y: 0 }}
        exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -3 }}
        transition={{ duration: reduceMotion ? 0 : 0.2, ease: [0.22, 1, 0.36, 1] }}
      ><div className="disclosure-content">{children}</div></motion.div> : null}
    </AnimatePresence>
  </div>;
}

export function CatalogSetupShell({
  stageKey,
  currentStage,
  stages,
  title,
  storeLabel,
  outletLabel,
  children,
  technicalDetails,
}: {
  stageKey: string;
  currentStage: number;
  stages: readonly string[];
  title: string;
  storeLabel: string;
  outletLabel: string;
  children: ReactNode;
  technicalDetails?: ReactNode;
}) {
  const titleRef = useRef<HTMLHeadingElement>(null);
  const previousStage = useRef(stageKey);
  useEffect(() => {
    if (previousStage.current !== stageKey) titleRef.current?.focus({ preventScroll: true });
    previousStage.current = stageKey;
  }, [stageKey]);
  return <>
    <section className="catalog-setup onboarding-main viewport-fit-shell" data-stage={stageKey} data-step={stageKey} aria-label="Catalog setup journey">
      <div className="catalog-setup-context" aria-label="Current store">
        <span>{storeLabel}</span><span aria-hidden="true">·</span><span>{outletLabel}</span>
      </div>
      <div className="setup-layout">
        <div className="setup-chrome"><SetupProgressRail current={currentStage} labels={stages} /></div>
        <div className="setup-body">
          <section className="setup-task" aria-label="Current catalog setup task">
            <h1 ref={titleRef} tabIndex={-1} className="catalog-setup-title">{title}</h1>
            <SetupStepTransition stepKey={stageKey}>{children}</SetupStepTransition>
          </section>
        </div>
      </div>
    </section>
    {technicalDetails}
  </>;
}

export function FileUpload({ disabled, fileName, onFile }: { disabled: boolean; fileName?: string; onFile(file: File): void }) {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  return <div className="catalog-file-upload" data-disabled={disabled} onDragOver={(event) => event.preventDefault()} onDrop={(event) => {
    event.preventDefault();
    const file = event.dataTransfer.files[0];
    if (!disabled && file) onFile(file);
  }}>
    <span className="catalog-upload-symbol" aria-hidden="true"><Upload size={30} strokeWidth={1.8} /></span>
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
    {device === "desktop"
      ? <div className="customer-preview-browser-bar" aria-hidden="true"><span /><span /><span /><b>Customer store preview</b></div>
      : <div className="customer-preview-phone-bar" aria-hidden="true"><span /></div>}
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
  const [open, setOpen] = useState(false);
  const reduceMotion = useReducedMotion();
  return <Select.Root items={options} value={value} open={open} disabled={disabled} onOpenChange={setOpen} onValueChange={(next) => { if (typeof next === "string") onValueChange(next); }}>
    <Select.Trigger className="catalog-select-trigger" aria-label={ariaLabel}><Select.Value /><Select.Icon aria-hidden="true"><motion.span className="catalog-select-icon" animate={{ rotate: open ? 180 : 0 }} transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}><ChevronDown size={16} strokeWidth={1.8} /></motion.span></Select.Icon></Select.Trigger>
    <Select.Portal><Select.Positioner className="catalog-select-positioner" sideOffset={6} alignItemWithTrigger={false}>
      <Select.Popup className="catalog-select-popup"><Select.List>
        {options.map((option) => <Select.Item key={option.value} value={option.value} className="catalog-select-option"><Select.ItemText>{option.label}</Select.ItemText><Select.ItemIndicator aria-hidden="true">✓</Select.ItemIndicator></Select.Item>)}
      </Select.List></Select.Popup>
    </Select.Positioner></Select.Portal>
  </Select.Root>;
}
