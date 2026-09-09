"use client";
import {
  forwardRef,
  useId,
  useState,
  type ReactNode,
} from "react";
import { Checkbox } from "@base-ui/react/checkbox";
import { Select } from "@base-ui/react/select";
import { Slider } from "@base-ui/react/slider";
import { Tabs } from "@base-ui/react/tabs";
import { Tooltip } from "@base-ui/react/tooltip";
import {
  AnimatePresence,
  motion,
  useReducedMotion,
  type HTMLMotionProps,
} from "motion/react";
import {
  ArrowLeft,
  ArrowRight,
  Bell,
  Check,
  ChevronDown,
  CircleHelp,
  Clock3,
  ExternalLink,
  House,
  MapPin,
  Menu,
  Package,
  Printer,
  Plus,
  ReceiptText,
  Search,
  SlidersHorizontal,
  Store,
  TriangleAlert,
  Truck,
  Usb,
  Upload,
  Volume2,
  Wifi,
  X,
} from "lucide-react";
export function Icon({ name, size = 20 }: { name: string; size?: number }) {
  const icons = {
    arrow: ArrowRight,
    back: ArrowLeft,
    check: Check,
    upload: Upload,
    store: Store,
    box: Package,
    orders: ReceiptText,
    home: House,
    truck: Truck,
    settings: SlidersHorizontal,
    menu: Menu,
    search: Search,
    pin: MapPin,
    clock: Clock3,
    close: X,
    down: ChevronDown,
    warning: TriangleAlert,
    plus: Plus,
    external: ExternalLink,
    help: CircleHelp,
    bell: Bell,
    printer: Printer,
    usb: Usb,
    wifi: Wifi,
    volume: Volume2,
  } as const;
  const LucideIcon = icons[name as keyof typeof icons] ?? Package;
  return <LucideIcon size={size} strokeWidth={1.8} aria-hidden="true" />;
}
export function Brand() {
  return (
    <div className="brand">
      <svg viewBox="0 0 26 30" width="25" height="29" aria-hidden="true">
        <path fill="currentColor" d="M3 3h21L12 14h11L4 28l6-12H1L13 7H3Z" />
      </svg>
      <span>zapna</span>
    </div>
  );
}
type ButtonProps = Omit<HTMLMotionProps<"button">, "children"> & {
  children: ReactNode;
  secondary?: boolean;
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  {
    children,
    secondary = false,
    disabled = false,
    type = "button",
    className = "",
    ...props
  },
  ref,
) {
  return (
    <motion.button
      ref={ref}
      type={type}
      className={`${secondary ? "button secondary" : "button primary"} ${className}`.trim()}
      disabled={disabled}
      whileHover={disabled ? undefined : { y: -1 }}
      whileTap={disabled ? undefined : { scale: 0.985 }}
      transition={{ duration: 0.14, ease: [0.22, 1, 0.36, 1] }}
      {...props}
    >
      {children}
    </motion.button>
  );
});

export function ChoiceCard({
  title,
  description,
  selected,
  onSelect,
  disabled = false,
}: {
  title: ReactNode;
  description: ReactNode;
  selected: boolean;
  onSelect: () => void;
  disabled?: boolean;
}) {
  return (
    <motion.button
      type="button"
      className="choice-card"
      aria-pressed={selected}
      disabled={disabled}
      onClick={onSelect}
      whileTap={disabled ? undefined : { scale: 0.992 }}
      transition={{ duration: 0.13, ease: [0.22, 1, 0.36, 1] }}
    >
      <span className="choice-card-mark" aria-hidden="true">
        {selected ? <Icon name="check" size={14} /> : null}
      </span>
      <span className="choice-card-copy">
        <strong>{title}</strong>
        <small>{description}</small>
      </span>
    </motion.button>
  );
}

export function CheckboxField({
  checked,
  onCheckedChange,
  label,
  description,
}: {
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  label: ReactNode;
  description?: ReactNode;
}) {
  const id = useId();
  return (
    <label className="checkbox-field" htmlFor={id}>
      <Checkbox.Root
        id={id}
        checked={checked}
        onCheckedChange={(next) => onCheckedChange(Boolean(next))}
        className="checkbox-control"
      >
        <Checkbox.Indicator className="checkbox-indicator">
          <Icon name="check" size={15} />
        </Checkbox.Indicator>
      </Checkbox.Root>
      <span className="checkbox-copy">
        <strong>{label}</strong>
        {description && <small>{description}</small>}
      </span>
    </label>
  );
}

export function HelpTooltip({ content }: { content: ReactNode }) {
  const triggerId = useId();
  const [handle] = useState(() => Tooltip.createHandle());
  return (
    <Tooltip.Root handle={handle}>
      <Tooltip.Trigger
        id={triggerId}
        handle={handle}
        className="help-tooltip-trigger"
        delay={180}
        closeDelay={80}
        closeOnClick={false}
        onPointerUp={(event) => {
          if (event.pointerType !== "touch") return;
          queueMicrotask(() => handle.open(triggerId));
        }}
      >
        <Icon name="help" size={15} />
        <span className="sr-only">More information</span>
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Positioner sideOffset={7} className="help-tooltip-positioner">
          <Tooltip.Popup className="help-tooltip-popup">{content}</Tooltip.Popup>
        </Tooltip.Positioner>
      </Tooltip.Portal>
    </Tooltip.Root>
  );
}

export function ToggleSwitch({
  checked,
  onCheckedChange,
  label,
  description,
  disabled = false,
}: {
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  label: ReactNode;
  description?: ReactNode;
  disabled?: boolean;
}) {
  const reduceMotion = useReducedMotion();
  const descriptionId = useId();
  return (
    <div className={`toggle-row ${disabled ? "disabled" : ""}`.trim()}>
      <span>
        <strong>{label}</strong>
        {description && <small id={descriptionId}>{description}</small>}
      </span>
      <button
        type="button"
        className="toggle-switch"
        role="switch"
        aria-checked={checked}
        aria-label={typeof label === "string" ? label : undefined}
        aria-describedby={description ? descriptionId : undefined}
        disabled={disabled}
        onClick={() => onCheckedChange(!checked)}
      >
        <motion.span
          aria-hidden="true"
          animate={{ x: checked ? 18 : 0 }}
          transition={
            reduceMotion
              ? { duration: 0 }
              : { type: "spring", stiffness: 560, damping: 38, mass: 0.65 }
          }
        />
      </button>
    </div>
  );
}

export function ConditionalReveal({
  show,
  children,
  className = "",
}: {
  show: boolean;
  children: ReactNode;
  className?: string;
}) {
  const reduceMotion = useReducedMotion();
  return (
    <AnimatePresence initial={false} mode="sync">
      {show && (
        <motion.div
          className={`conditional-reveal ${className}`.trim()}
          initial={reduceMotion ? false : { opacity: 0, y: -5 }}
          animate={{ opacity: 1, y: 0 }}
          exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -4 }}
          transition={
            reduceMotion
              ? { duration: 0 }
              : { duration: 0.19, ease: [0.22, 1, 0.36, 1] }
          }
        >
          {children}
        </motion.div>
      )}
    </AnimatePresence>
  );
}

export function SetupStepTransition({
  stepKey,
  children,
}: {
  stepKey: string;
  children: ReactNode;
}) {
  const reduceMotion = useReducedMotion();
  return (
    <AnimatePresence mode="popLayout" initial={false}>
      <motion.div
        key={stepKey}
        data-step-key={stepKey}
        className="onboarding-step"
        initial={reduceMotion ? false : { opacity: 0, y: 5 }}
        animate={{ opacity: 1, y: 0 }}
        exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -4 }}
        transition={
          reduceMotion
            ? { duration: 0 }
            : { duration: 0.17, ease: [0.22, 1, 0.36, 1] }
        }
      >
        {children}
      </motion.div>
    </AnimatePresence>
  );
}

export function FileUpload({
  label,
  hint,
  fileName,
  accept,
  onFile,
  variant = "inline",
}: {
  label?: string;
  hint: string;
  fileName?: string;
  accept: string;
  onFile: (file: File) => void;
  variant?: "inline" | "dropzone";
}) {
  const inputId = useId();
  const labelId = `${inputId}-label`;
  const hintId = `${inputId}-hint`;
  const handleFiles = (files: FileList | null) => {
    const next = files?.[0];
    if (next) onFile(next);
  };
  if (variant === "dropzone") {
    return (
      <label
        className="dropzone"
        htmlFor={inputId}
        onDragOver={(event) => event.preventDefault()}
        onDrop={(event) => {
          event.preventDefault();
          handleFiles(event.dataTransfer.files);
        }}
      >
        <Icon name="upload" size={30} />
        <strong>{fileName || "Choose a file or drop it here"}</strong>
        <span>{hint}</span>
        <input
          id={inputId}
          type="file"
          accept={accept}
          onChange={(event) => handleFiles(event.target.files)}
        />
      </label>
    );
  }
  return (
    <div className="file-upload-field">
      {label && <span id={labelId} className="file-upload-label">{label}</span>}
      <label className="file-upload-control" htmlFor={inputId}>
        <input
          id={inputId}
          type="file"
          accept={accept}
          aria-labelledby={label ? labelId : undefined}
          aria-describedby={hintId}
          onChange={(event) => handleFiles(event.target.files)}
        />
        <span className="file-upload-action">
          <Icon name="upload" size={16} />
          {fileName ? "Replace photo" : "Choose photo"}
        </span>
        <span className="file-upload-name">{fileName || "No photo selected"}</span>
      </label>
      <small id={hintId}>{hint}</small>
    </div>
  );
}

export function PreviewFrame({
  device,
  children,
  label,
}: {
  device: "desktop" | "mobile";
  children: ReactNode;
  label: string;
}) {
  return (
    <div className={`preview-frame ${device}`}>
      {device === "desktop" ? (
        <div className="preview-browser-chrome" aria-hidden="true">
          <span className="browser-dots"><i /><i /><i /></span>
          <span className="browser-address">customer.zapna.local/store</span>
        </div>
      ) : (
        <div className="preview-phone-chrome" aria-hidden="true">
          <span className="phone-speaker" />
        </div>
      )}
      <div className="preview-frame-screen" role="region" aria-label={label} tabIndex={0}>
        <div className="preview-frame-content">{children}</div>
      </div>
    </div>
  );
}

export type TabOption<T extends string> = {
  value: T;
  label: ReactNode;
};

export function tabTriggerId(panelId: string, value: string) {
  const slug = value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  return `${panelId}-${slug || "tab"}-trigger`;
}

export function AnimatedTabs<T extends string>({
  value,
  onValueChange,
  options,
  ariaLabel,
  className = "",
  semantic = "switcher",
  panelId,
}: {
  value: T;
  onValueChange: (value: T) => void;
  options: readonly TabOption<T>[];
  ariaLabel: string;
  className?: string;
  semantic?: "switcher" | "tabs";
  panelId?: string;
}) {
  const layoutId = useId();
  const reduceMotion = useReducedMotion();
  const indicator = (selected: boolean) =>
    selected ? (
      <motion.span
        className="tab-indicator"
        layoutId={layoutId}
        transition={
          reduceMotion
            ? { duration: 0 }
            : { type: "spring", stiffness: 520, damping: 42, mass: 0.7 }
        }
      />
    ) : null;
  if (semantic === "tabs") {
    return (
      <Tabs.Root
        value={value}
        onValueChange={(next) => onValueChange(next as T)}
        className="animated-tabs-root"
      >
        <Tabs.List
          className={`tabs animated-tabs ${className}`.trim()}
          aria-label={ariaLabel}
          activateOnFocus
        >
          {options.map((option) => (
            <Tabs.Tab
              value={option.value}
              aria-controls={panelId}
              id={panelId ? tabTriggerId(panelId, option.value) : undefined}
              key={option.value}
            >
              {option.label}
              {indicator(value === option.value)}
            </Tabs.Tab>
          ))}
        </Tabs.List>
      </Tabs.Root>
    );
  }
  return (
    <div className={`tabs animated-tabs ${className}`.trim()} role="group" aria-label={ariaLabel}>
      {options.map((option) => (
        <button
          type="button"
          aria-pressed={value === option.value}
          onClick={() => onValueChange(option.value)}
          key={option.value}
        >
          {option.label}
          {indicator(value === option.value)}
        </button>
      ))}
    </div>
  );
}

export function SetupProgressRail({
  current,
  labels,
}: {
  current: number;
  labels: readonly string[];
}) {
  const reduceMotion = useReducedMotion();
  return (
    <ol className="setup-progress-rail" aria-label="Setup progress">
      {labels.map((label, index) => {
        const state = index < current ? "complete" : index === current ? "current" : "upcoming";
        return (
          <li
            key={label}
            data-state={state}
            aria-current={state === "current" ? "step" : undefined}
          >
            <span className="setup-progress-marker" aria-hidden="true">
              {state === "current" && (
                <motion.span
                  className="setup-progress-active"
                  initial={reduceMotion ? false : { opacity: 0, scale: 0.9 }}
                  animate={{ opacity: 1, scale: 1 }}
                  exit={reduceMotion ? { opacity: 0 } : { opacity: 0, scale: 0.9 }}
                  transition={
                    reduceMotion
                      ? { duration: 0 }
                      : { type: "spring", stiffness: 520, damping: 42, mass: 0.72 }
                  }
                />
              )}
              <AnimatePresence initial={false} mode="wait">
                <motion.span
                  key={state === "complete" ? "check" : "number"}
                  className="setup-progress-symbol"
                  initial={reduceMotion ? false : { opacity: 0, scale: 0.82 }}
                  animate={{ opacity: 1, scale: 1 }}
                  exit={reduceMotion ? { opacity: 0 } : { opacity: 0, scale: 0.82 }}
                  transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}
                >
                  {state === "complete" ? <Icon name="check" size={14} /> : index + 1}
                </motion.span>
              </AnimatePresence>
            </span>
            <motion.span
              className="setup-progress-label"
              animate={{ opacity: state === "upcoming" ? 0.72 : 1 }}
              transition={{ duration: reduceMotion ? 0 : 0.16 }}
            >
              {label}
            </motion.span>
            {index < labels.length - 1 && (
              <span
                className="setup-progress-connector"
                data-complete={index < current || undefined}
                aria-hidden="true"
              />
            )}
          </li>
        );
      })}
    </ol>
  );
}

export type SelectOption = {
  value: string;
  label: ReactNode;
  description?: ReactNode;
};

export function AnimatedSelect({
  value,
  onValueChange,
  options,
  ariaLabel,
  placeholder,
  variant = "default",
}: {
  value: string;
  onValueChange: (value: string) => void;
  options: SelectOption[];
  ariaLabel?: string;
  placeholder?: string;
  variant?: "default" | "compact" | "dark" | "toolbar";
}) {
  const [open, setOpen] = useState(false);
  const reduceMotion = useReducedMotion();
  return (
    <Select.Root
      items={options}
      value={value}
      open={open}
      onOpenChange={setOpen}
      onValueChange={(next) => {
        if (typeof next === "string") onValueChange(next);
      }}
    >
      <Select.Trigger
        className={`animated-select-trigger ${variant}`}
        aria-label={ariaLabel}
      >
        <Select.Value className="animated-select-value" placeholder={placeholder} />
        <Select.Icon
          render={
            <motion.span
              className="animated-select-icon"
              animate={{ rotate: open ? 180 : 0 }}
              transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}
            />
          }
        >
          <Icon name="down" size={15} />
        </Select.Icon>
      </Select.Trigger>
      <Select.Portal>
        <Select.Positioner
          className={`animated-select-positioner ${variant}`}
          sideOffset={6}
          alignItemWithTrigger={false}
        >
          <Select.Popup className={`animated-select-popup ${variant}`}>
            <Select.List className="animated-select-list">
              {options.map((option) => (
                <Select.Item
                  key={option.value}
                  value={option.value}
                  className="animated-select-item"
                >
                  <Select.ItemText className="animated-select-item-text">
                    <span>{option.label}</span>
                    {option.description && <small>{option.description}</small>}
                  </Select.ItemText>
                  <Select.ItemIndicator className="animated-select-check">
                    <Icon name="check" size={15} />
                  </Select.ItemIndicator>
                </Select.Item>
              ))}
            </Select.List>
          </Select.Popup>
        </Select.Positioner>
      </Select.Portal>
    </Select.Root>
  );
}

export function StoreModeControl({
  value,
  onValueChange,
  options,
}: {
  value: string;
  onValueChange: (value: string) => void;
  options: SelectOption[];
}) {
  const [previous, setPrevious] = useState<string | null>(null);
  const [announcement, setAnnouncement] = useState("");
  const reduceMotion = useReducedMotion();
  const selected = options.find((option) => option.value === value);
  const changeMode = (next: string) => {
    if (next === value) return;
    setPrevious(value);
    onValueChange(next);
    const nextOption = options.find((option) => option.value === next);
    setAnnouncement(
      `${String(nextOption?.label ?? next)}. ${String(nextOption?.description ?? "")}`.trim(),
    );
  };
  return (
    <div className="store-mode-control">
      <span className={`mode-dot ${value.toLowerCase()}`} aria-hidden="true" />
      <AnimatedSelect
        ariaLabel="Store ordering mode"
        variant="dark"
        value={value}
        onValueChange={changeMode}
        options={options}
      />
      <AnimatePresence initial={false}>
        {announcement && (
          <motion.div
            className="store-mode-status"
            initial={reduceMotion ? false : { opacity: 0, y: -4 }}
            animate={{ opacity: 1, y: 0 }}
            exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -3 }}
            transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}
          >
            <div>
              <strong>{selected?.label} mode set</strong>
            </div>
            {previous && (
              <button
                type="button"
                onClick={() => {
                  const restore = previous;
                  setPrevious(null);
                  setAnnouncement("");
                  onValueChange(restore);
                }}
              >
                Undo
              </button>
            )}
            <button
              type="button"
              aria-label="Dismiss store mode message"
              onClick={() => setAnnouncement("")}
            >
              <Icon name="close" size={15} />
            </button>
          </motion.div>
        )}
      </AnimatePresence>
      <span className="sr-only" role="status" aria-live="polite">
        {announcement}
      </span>
    </div>
  );
}

export function OrderNotification({
  orderId,
  automaticallyAccepted,
  onView,
  onDismiss,
}: {
  orderId: string;
  automaticallyAccepted: boolean;
  onView: () => void;
  onDismiss: () => void;
}) {
  const reduceMotion = useReducedMotion();
  return (
    <>
      <motion.div
        className="order-notification"
        initial={reduceMotion ? false : { opacity: 0, y: -8, scale: 0.99 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -6, scale: 0.99 }}
        transition={{ duration: reduceMotion ? 0 : 0.17, ease: [0.22, 1, 0.36, 1] }}
      >
        <span className="order-notification-icon" aria-hidden="true">
          <Icon name="bell" size={18} />
        </span>
        <div className="order-notification-copy">
          <strong>New order #{orderId}</strong>
          <small>
            {automaticallyAccepted
              ? "Automatically accepted and sent to the picking queue."
              : "Waiting for an operator to review it."}
          </small>
        </div>
        <Button secondary onClick={onView}>View order</Button>
        <button
          type="button"
          className="order-notification-dismiss"
          aria-label="Dismiss new order notification"
          onClick={onDismiss}
        >
          <Icon name="close" size={16} />
        </button>
      </motion.div>
      <span className="sr-only" role="status" aria-live="polite">
        New order {orderId}.{" "}
        {automaticallyAccepted
          ? "Automatically accepted and sent to the picking queue."
          : "Waiting for an operator to review it."}
      </span>
    </>
  );
}

const timeOptions: SelectOption[] = Array.from({ length: 96 }, (_, index) => {
  const hour = Math.floor(index / 4);
  const minute = (index % 4) * 15;
  const value = `${String(hour).padStart(2, "0")}:${String(minute).padStart(2, "0")}`;
  return { value, label: value };
});

export function TimeSelect({
  value,
  onValueChange,
  ariaLabel,
}: {
  value: string;
  onValueChange: (value: string) => void;
  ariaLabel: string;
}) {
  return (
    <div className="time-select">
      <AnimatedSelect
        value={value}
        onValueChange={onValueChange}
        ariaLabel={ariaLabel}
        options={timeOptions}
      />
      <span className="time-select-clock" aria-hidden="true">
        <Icon name="clock" size={16} />
      </span>
    </div>
  );
}

export function MotionSlider({
  value,
  onValueChange,
  min,
  max,
  step,
  ariaLabel,
  ariaValueText,
}: {
  value: number;
  onValueChange: (value: number) => void;
  min: number;
  max: number;
  step: number;
  ariaLabel: string;
  ariaValueText?: (value: number) => string;
}) {
  const reduceMotion = useReducedMotion();
  const percentage = ((value - min) / (max - min)) * 100;
  return (
    <Slider.Root
      className="motion-slider"
      value={value}
      min={min}
      max={max}
      step={step}
      onValueChange={(next) =>
        onValueChange(Array.isArray(next) ? Number(next[0]) : Number(next))
      }
    >
      <Slider.Control className="motion-slider-control">
        <Slider.Track className="motion-slider-track">
          <span
            className="motion-slider-fill"
            aria-hidden="true"
            style={{ transform: `scaleX(${percentage / 100})` }}
          />
          <Slider.Thumb
            aria-label={ariaLabel}
            aria-valuetext={ariaValueText ? ariaValueText(value) : String(value)}
            className="motion-slider-thumb"
            render={(props, state) => (
              <div {...props}>
                {props.children}
                <motion.span
                  className="motion-slider-thumb-visual"
                  animate={reduceMotion ? undefined : { scale: state.dragging ? 1.08 : 1 }}
                  whileHover={reduceMotion ? undefined : { scale: 1.05 }}
                  transition={{ type: "spring", stiffness: 560, damping: 36, mass: 0.65 }}
                />
              </div>
            )}
          />
        </Slider.Track>
      </Slider.Control>
    </Slider.Root>
  );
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
  return (
    <div className="disclosure">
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
          <Icon name="down" size={16} />
        </motion.span>
      </button>
      <AnimatePresence initial={false} mode="popLayout">
        {open && (
          <motion.div
            id={panelId}
            className="disclosure-panel"
            layout="position"
            initial={reduceMotion ? false : { opacity: 0, y: -4 }}
            animate={{ opacity: 1, y: 0 }}
            exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -3 }}
            transition={{ duration: reduceMotion ? 0 : 0.2, ease: [0.22, 1, 0.36, 1] }}
          >
            <div className="disclosure-content">{children}</div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
export function Heading({
  title,
  children,
}: {
  title: string;
  children?: ReactNode;
}) {
  return (
    <header className="heading">
      <h1 tabIndex={-1}>{title}</h1>
      {children && <p>{children}</p>}
    </header>
  );
}
export function Field({
  label,
  children,
  hint,
  help,
}: {
  label: ReactNode;
  children: ReactNode;
  hint?: string;
  help?: ReactNode;
}) {
  if (help) {
    return (
      <div className="field field-with-help">
        <div className="field-label-row">
          <span>{label}</span>
          {help}
        </div>
        {children}
        {hint && <small>{hint}</small>}
      </div>
    );
  }
  return (
    <label className="field">
      <span>{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  );
}
export function Badge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "positive" | "warning" | "danger" | "neutral";
}) {
  return <span className={`badge ${tone}`}>{children}</span>;
}
export function Notice({
  children,
  tone = "neutral",
  announce,
}: {
  children: ReactNode;
  tone?: string;
  announce?: "polite" | "assertive";
}) {
  return (
    <div
      className={`notice ${tone}`}
      data-tone={tone}
      role={announce === "assertive" ? "alert" : announce ? "status" : undefined}
      aria-live={announce}
    >
      {children}
    </div>
  );
}
export type SkeletonVariant =
  | "Overview"
  | "Orders"
  | "Catalog"
  | "Inventory"
  | "Fulfilment"
  | "Settings"
  | "Storefront"
  | "ImportInspect";

const SkeletonBar = ({ className = "" }: { className?: string }) => (
  <div className={`skeleton ${className}`} aria-hidden="true" />
);

function SkeletonRows({ count = 3 }: { count?: number }) {
  return (
    <div className="skeleton-list" aria-hidden="true">
      {Array.from({ length: count }, (_, index) => (
        <div key={index} className="skeleton-structured-row">
          <SkeletonBar className="row-title" />
          <SkeletonBar className="row-meta" />
        </div>
      ))}
    </div>
  );
}

export function Skeleton({
  variant = "Overview",
}: {
  variant?: SkeletonVariant;
}) {
  const anatomy = {
    Overview: (
      <>
        <div className="skeleton-stat-row" aria-hidden="true">
          {[1, 2, 3, 4].map((item) => (
            <div key={item}>
              <SkeletonBar className="stat-value" />
              <SkeletonBar className="stat-label" />
            </div>
          ))}
        </div>
        <SkeletonBar className="section-heading" />
        <SkeletonRows count={3} />
        <SkeletonBar className="section-heading short" />
        <SkeletonBar className="summary-line" />
      </>
    ),
    Orders: (
      <>
        <div className="skeleton-table orders" aria-hidden="true">
          <div className="skeleton-table-head">
            {[1, 2, 3, 4, 5, 6, 7].map((item) => (
              <SkeletonBar key={item} className="table-head-cell" />
            ))}
          </div>
          {[1, 2, 3].map((row) => (
            <div key={row} className="skeleton-table-row">
              <SkeletonBar className="table-order" />
              <SkeletonBar className="table-state" />
              <SkeletonBar className="table-window" />
              <SkeletonBar className="table-state" />
              <SkeletonBar className="table-state" />
              <SkeletonBar className="table-total" />
              <SkeletonBar className="table-state" />
            </div>
          ))}
        </div>
        <SkeletonBar className="section-heading" />
        <SkeletonRows count={3} />
      </>
    ),
    Catalog: (
      <>
        <div className="skeleton-tabs" aria-hidden="true">
          {[1, 2, 3].map((item) => (
            <SkeletonBar key={item} className="tab" />
          ))}
        </div>
        <SkeletonBar className="catalog-search" />
        <div className="skeleton-product-grid" aria-hidden="true">
          {[1, 2, 3, 4].map((item) => (
            <div key={item}>
              <SkeletonBar className="catalog-art" />
              <SkeletonBar className="catalog-line" />
              <SkeletonBar className="catalog-line short" />
            </div>
          ))}
        </div>
      </>
    ),
    Inventory: (
      <>
        <div className="skeleton-inventory-summary" aria-hidden="true">
          <div>
            <SkeletonBar className="summary-number" />
            <SkeletonBar className="summary-label" />
          </div>
          <SkeletonBar className="summary-action" />
        </div>
        <SkeletonBar className="section-heading" />
        <div className="skeleton-table compact" aria-hidden="true">
          <div className="skeleton-table-head">
            {[1, 2, 3, 4].map((item) => (
              <SkeletonBar key={item} className="table-head-cell" />
            ))}
          </div>
          {[1, 2, 3].map((row) => (
            <div key={row} className="skeleton-table-row">
              <SkeletonBar className="table-order" />
              <SkeletonBar className="table-window" />
              <SkeletonBar className="table-state" />
              <SkeletonBar className="table-total" />
            </div>
          ))}
        </div>
      </>
    ),
    Fulfilment: (
      <>
        <div className="skeleton-run-summary" aria-hidden="true">
          <div>
            <SkeletonBar className="run-title" />
            <SkeletonBar className="run-meta" />
          </div>
          <SkeletonBar className="run-status" />
        </div>
        <div className="skeleton-stop-list" aria-hidden="true">
          {[1, 2].map((item) => (
            <div key={item} className="skeleton-stop-row">
              <SkeletonBar className="stop-number-shape" />
              <div>
                <SkeletonBar className="stop-title" />
                <SkeletonBar className="stop-meta" />
              </div>
              <SkeletonBar className="stop-state" />
            </div>
          ))}
        </div>
        <SkeletonBar className="section-heading short" />
        <SkeletonBar className="summary-line" />
      </>
    ),
    Settings: (
      <>
        <div className="skeleton-tabs" aria-hidden="true">
          {[1, 2, 3, 4, 5].map((item) => (
            <SkeletonBar key={item} className="tab" />
          ))}
        </div>
        <SkeletonBar className="section-heading" />
        <div className="skeleton-settings-grid" aria-hidden="true">
          {[1, 2, 3].map((item) => (
            <div key={item} className="skeleton-field">
              <SkeletonBar className="field-label-shape" />
              <SkeletonBar className="field-control-shape" />
            </div>
          ))}
        </div>
        <SkeletonBar className="section-heading short" />
        <div className="skeleton-settings-grid two-column" aria-hidden="true">
          {[1, 2, 3, 4].map((item) => (
            <div key={item} className="skeleton-field">
              <SkeletonBar className="field-label-shape" />
              <SkeletonBar className="field-control-shape" />
            </div>
          ))}
        </div>
      </>
    ),
    Storefront: (
      <>
        <SkeletonBar className="preview-search" />
        <SkeletonBar className="preview-heading" />
        <div className="preview-product-skeletons" aria-hidden="true">
          {[1, 2, 3, 4].map((item) => (
            <div key={item}>
              <SkeletonBar className="preview-product-art" />
              <SkeletonBar className="preview-product-line" />
              <SkeletonBar className="preview-product-line short" />
            </div>
          ))}
        </div>
      </>
    ),
    ImportInspect: (
      <>
        <div className="skeleton-import-file" aria-hidden="true">
          <SkeletonBar className="import-file-icon" />
          <div>
            <SkeletonBar className="import-file-name" />
            <SkeletonBar className="import-file-meta" />
          </div>
          <SkeletonBar className="import-file-badge" />
        </div>
        <div className="skeleton-table compact import-inspect" aria-hidden="true">
          <div className="skeleton-table-head">
            {[1, 2, 3, 4].map((item) => (
              <SkeletonBar key={item} className="table-head-cell" />
            ))}
          </div>
          {[1, 2, 3].map((row) => (
            <div key={row} className="skeleton-table-row">
              <SkeletonBar className="table-order" />
              <SkeletonBar className="table-window" />
              <SkeletonBar className="table-state" />
              <SkeletonBar className="table-total" />
            </div>
          ))}
        </div>
        <SkeletonBar className="section-heading short" />
        <SkeletonBar className="field-control-shape" />
      </>
    ),
  } satisfies Record<SkeletonVariant, ReactNode>;

  return (
    <motion.div
      className={`skeleton-shell skeleton-${variant.toLowerCase()}`}
      role="status"
      aria-label={`Loading ${variant.toLowerCase()} content`}
      initial={{ opacity: 0.65 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.16 }}
    >
      {variant !== "Storefront" && variant !== "ImportInspect" && (
        <>
          <div className="skeleton title" aria-hidden="true" />
          <div className="skeleton meta" aria-hidden="true" />
        </>
      )}
      {anatomy[variant]}
    </motion.div>
  );
}
