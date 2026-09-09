"use client";
import { useEffect, useState } from "react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import {
  AnimatedSelect,
  AnimatedTabs,
  Badge,
  Button,
  CheckboxField,
  ChoiceCard,
  ConditionalReveal,
  Disclosure,
  Field,
  FileUpload,
  Heading,
  HelpTooltip,
  Icon,
  MotionSlider,
  Notice,
  PreviewFrame,
  Skeleton,
  SetupStepTransition,
  tabTriggerId,
  TimeSelect,
  ToggleSwitch,
} from "./ui";
import { products, type Step } from "./seed";
import { Storefront } from "./storefront";

export const weekdays = [
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
  "Sunday",
] as const;
export type Weekday = (typeof weekdays)[number];
export type DayHours = {
  closed: boolean;
  opens: string;
  closes: string;
};
export type SpecialHoursOverride = {
  id: string;
  date: string;
  label: string;
  closed: boolean;
  opens: string;
  closes: string;
};

export interface Setup {
  name: string;
  supportPhone: string;
  storeOpens: string;
  storeCloses: string;
  weeklyHours: Record<Weekday, DayHours>;
  specialHours: SpecialHoursOverride[];
  address: string;
  pinOffset: number;
  radius: number;
  minimum: string;
  fee: string;
  freeDelivery: string;
  opens: string;
  closes: string;
  morningCapacity: string;
  afternoonCapacity: string;
  eveningCapacity: string;
  acceptance: string;
  stops: string;
  riderCapacityMode: "preset" | "custom";
  customStopsDraft: string;
  deliveryEnabled: boolean;
  pickupEnabled: boolean;
  onlinePaymentEnabled: boolean;
  cashOnDeliveryEnabled: boolean;
  pickupUseStoreHours: boolean;
  pickupOpens: string;
  pickupCloses: string;
  razorpayStatus: "not-started" | "under-review" | "action-needed" | "active";
  payoutBankLast4: string;
  legalSellerName: string;
  invoiceAddress: string;
}
export const initialSetup: Setup = {
  name: "Neighbourhood Supermarket",
  supportPhone: "9000000000",
  storeOpens: "09:00",
  storeCloses: "20:00",
  weeklyHours: {
    Monday: { closed: false, opens: "09:00", closes: "20:00" },
    Tuesday: { closed: false, opens: "09:00", closes: "20:00" },
    Wednesday: { closed: false, opens: "09:00", closes: "20:00" },
    Thursday: { closed: false, opens: "09:00", closes: "20:00" },
    Friday: { closed: false, opens: "09:00", closes: "20:00" },
    Saturday: { closed: false, opens: "09:00", closes: "20:00" },
    Sunday: { closed: false, opens: "16:00", closes: "20:00" },
  },
  specialHours: [],
  address: "12, 12th Main Road, Indiranagar, Bengaluru",
  pinOffset: 0,
  radius: 3,
  minimum: "200",
  fee: "25",
  freeDelivery: "500",
  opens: "09:00",
  closes: "20:00",
  morningCapacity: "12",
  afternoonCapacity: "12",
  eveningCapacity: "12",
  acceptance: "auto",
  stops: "2",
  riderCapacityMode: "preset",
  customStopsDraft: "5",
  deliveryEnabled: true,
  pickupEnabled: false,
  onlinePaymentEnabled: false,
  cashOnDeliveryEnabled: true,
  pickupUseStoreHours: true,
  pickupOpens: "09:00",
  pickupCloses: "20:00",
  razorpayStatus: "not-started",
  payoutBankLast4: "4821",
  legalSellerName: "Neighbourhood Supermarket",
  invoiceAddress: "12, 12th Main Road, Indiranagar, Bengaluru",
};

function timeMinutes(value: string) {
  const [hour, minute] = value.split(":").map(Number);
  if (!Number.isInteger(hour) || !Number.isInteger(minute)) return Number.NaN;
  return hour * 60 + minute;
}

function validTimeRange(start: string, end: string) {
  const startMinutes = timeMinutes(start);
  const endMinutes = timeMinutes(end);
  return Number.isFinite(startMinutes) && Number.isFinite(endMinutes) && endMinutes > startMinutes;
}

function timeRangeWithin(start: string, end: string, outerStart: string, outerEnd: string) {
  if (!validTimeRange(start, end) || !validTimeRange(outerStart, outerEnd)) return false;
  return timeMinutes(start) >= timeMinutes(outerStart) && timeMinutes(end) <= timeMinutes(outerEnd);
}

function nonNegativeNumber(value: string, allowBlank = false) {
  if (allowBlank && value.trim() === "") return true;
  const number = Number(value);
  return value.trim() !== "" && Number.isFinite(number) && number >= 0;
}

function positiveWholeNumber(value: string) {
  const number = Number(value);
  return /^\d+$/.test(value) && Number.isInteger(number) && number >= 1;
}

function formatClock(minutes: number) {
  const hour24 = Math.floor(minutes / 60) % 24;
  const minute = minutes % 60;
  const suffix = hour24 >= 12 ? "PM" : "AM";
  const hour12 = hour24 % 12 || 12;
  return `${hour12}:${String(minute).padStart(2, "0")} ${suffix}`;
}

export function formatTimeValue(value: string) {
  const minutes = timeMinutes(value);
  return Number.isFinite(minutes) ? formatClock(minutes) : value;
}

function rangesOverlap(start: string, end: string, otherStart: string, otherEnd: string) {
  if (!validTimeRange(start, end) || !validTimeRange(otherStart, otherEnd)) return false;
  return timeMinutes(start) < timeMinutes(otherEnd) && timeMinutes(end) > timeMinutes(otherStart);
}

function rangeOverlapsOpenDay(
  start: string,
  end: string,
  weeklyHours: Record<Weekday, DayHours>,
) {
  return weekdays.some((day) => {
    const hours = weeklyHours[day];
    return !hours.closed && rangesOverlap(start, end, hours.opens, hours.closes);
  });
}

export function weeklyHoursValidation(weeklyHours: Record<Weekday, DayHours>) {
  const errors: string[] = [];
  if (!weekdays.some((day) => !weeklyHours[day].closed)) {
    errors.push("Keep at least one day open each week.");
  }
  for (const day of weekdays) {
    const hours = weeklyHours[day];
    if (!hours.closed && !validTimeRange(hours.opens, hours.closes)) {
      errors.push(`${day}: closing time must be later than opening time.`);
    }
  }
  return errors;
}

export function weeklyHoursSummary(weeklyHours: Record<Weekday, DayHours>) {
  const groups: Array<{ start: number; end: number; key: string; label: string }> = [];
  weekdays.forEach((day, index) => {
    const hours = weeklyHours[day];
    const key = hours.closed ? "closed" : `${hours.opens}-${hours.closes}`;
    const label = hours.closed
      ? "Closed"
      : `${formatTimeValue(hours.opens)}–${formatTimeValue(hours.closes)}`;
    const previous = groups.at(-1);
    if (previous?.key === key) {
      previous.end = index;
    } else {
      groups.push({ start: index, end: index, key, label });
    }
  });
  return groups
    .map((group) => {
      const start = weekdays[group.start].slice(0, 3);
      const end = weekdays[group.end].slice(0, 3);
      const dayLabel = group.start === group.end ? start : `${start}–${end}`;
      return `${dayLabel} ${group.label}`;
    })
    .join(" · ");
}

function deliveryPeriods(start: string, end: string) {
  const startMinutes = timeMinutes(start);
  const endMinutes = timeMinutes(end);
  const definitions = [
    { label: "Morning", key: "morningCapacity" as const, start: startMinutes, end: Math.min(endMinutes, 12 * 60) },
    { label: "Afternoon", key: "afternoonCapacity" as const, start: Math.max(startMinutes, 12 * 60), end: Math.min(endMinutes, 17 * 60) },
    { label: "Evening", key: "eveningCapacity" as const, start: Math.max(startMinutes, 17 * 60), end: endMinutes },
  ];
  return definitions.map((period) => ({
    ...period,
    active: Number.isFinite(period.start) && Number.isFinite(period.end) && period.end > period.start,
    range:
      Number.isFinite(period.start) && Number.isFinite(period.end) && period.end > period.start
        ? `${formatClock(period.start)}–${formatClock(period.end)}`
        : "Not used with these delivery hours",
  }));
}

export function fulfilmentValidation(setup: Setup) {
  const errors: string[] = [];
  errors.push(...weeklyHoursValidation(setup.weeklyHours));
  if (!nonNegativeNumber(setup.minimum)) errors.push("Enter a minimum order value of ₹0 or more.");
  if (setup.deliveryEnabled) {
    if (!nonNegativeNumber(setup.fee)) errors.push("Enter a delivery fee of ₹0 or more.");
    if (!nonNegativeNumber(setup.freeDelivery, true)) errors.push("Free-delivery value must be ₹0 or more.");
    if (!validTimeRange(setup.opens, setup.closes)) {
      errors.push("Delivery end time must be later than the start time.");
    } else if (!rangeOverlapsOpenDay(setup.opens, setup.closes, setup.weeklyHours)) {
      errors.push("Delivery hours must overlap at least one day your store is open.");
    }
    const periods = deliveryPeriods(setup.opens, setup.closes).filter((period) => period.active);
    if (!periods.length) errors.push("Choose delivery hours before setting delivery limits.");
    for (const period of periods) {
      if (!positiveWholeNumber(setup[period.key])) {
        errors.push(`${period.label} delivery limit must be at least 1 order.`);
      }
    }
    if (!positiveWholeNumber(setup.stops)) errors.push("A rider must be able to take at least 1 delivery.");
  }
  if (setup.pickupEnabled && !setup.pickupUseStoreHours) {
    if (!validTimeRange(setup.pickupOpens, setup.pickupCloses)) {
      errors.push("Pickup end time must be later than the start time.");
    } else if (!rangeOverlapsOpenDay(setup.pickupOpens, setup.pickupCloses, setup.weeklyHours)) {
      errors.push("Pickup hours must overlap at least one day your store is open.");
    }
  }
  return errors;
}

export function WeeklyHoursEditor({
  setup,
  setSetup,
}: {
  setup: Setup;
  setSetup: (setup: Setup) => void;
}) {
  const [scheduleError, setScheduleError] = useState("");
  const [specialDate, setSpecialDate] = useState("");
  const [specialLabel, setSpecialLabel] = useState("");
  const [specialMode, setSpecialMode] = useState<"closed" | "custom">("closed");
  const [specialOpens, setSpecialOpens] = useState("09:00");
  const [specialCloses, setSpecialCloses] = useState("20:00");

  const updateDay = (day: Weekday, nextHours: DayHours) => {
    if (!nextHours.closed && !validTimeRange(nextHours.opens, nextHours.closes)) {
      setScheduleError(`${day}: closing time must be later than opening time.`);
      return;
    }
    setScheduleError("");
    const weeklyHours = { ...setup.weeklyHours, [day]: nextHours };
    setSetup({
      ...setup,
      weeklyHours,
      ...(day === "Monday"
        ? { storeOpens: nextHours.opens, storeCloses: nextHours.closes }
        : {}),
    });
  };

  const addSpecialHours = () => {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(specialDate)) {
      setScheduleError("Choose the calendar date for this override.");
      return;
    }
    if (setup.specialHours.some((item) => item.date === specialDate)) {
      setScheduleError("That date already has a special-hours override.");
      return;
    }
    const label = specialLabel.trim();
    if (specialMode === "custom" && !validTimeRange(specialOpens, specialCloses)) {
      setScheduleError("Special-date closing time must be later than opening time.");
      return;
    }
    setScheduleError("");
    setSetup({
      ...setup,
      specialHours: [
        ...setup.specialHours,
        {
          id: specialDate,
          date: specialDate,
          label,
          closed: specialMode === "closed",
          opens: specialOpens,
          closes: specialCloses,
        },
      ],
    });
    setSpecialDate("");
    setSpecialLabel("");
  };

  return (
    <div className="weekly-hours-editor">
      <div className="weekly-hours-summary">
        <span>Normal week</span>
        <strong>{weeklyHoursSummary(setup.weeklyHours)}</strong>
      </div>
      <Disclosure title="Set hours by day">
        <p>
          Delivery and pickup automatically stop when the store is closed. A shorter
          day, such as Sunday from 4 PM, automatically shortens what customers can book.
        </p>
        <div className="weekly-hours-list">
          {weekdays.map((day) => {
            const hours = setup.weeklyHours[day];
            return (
              <div className="weekly-hours-row" key={day}>
                <ToggleSwitch
                  checked={!hours.closed}
                  onCheckedChange={(open) =>
                    updateDay(day, { ...hours, closed: !open })
                  }
                  label={day}
                  description={
                    hours.closed
                      ? "Closed"
                      : `${formatTimeValue(hours.opens)}–${formatTimeValue(hours.closes)}`
                  }
                />
                <ConditionalReveal show={!hours.closed}>
                  <div className="weekly-day-times">
                    <TimeSelect
                      ariaLabel={`${day} opening time`}
                      value={hours.opens}
                      onValueChange={(opens) => updateDay(day, { ...hours, opens })}
                    />
                    <span aria-hidden="true">to</span>
                    <TimeSelect
                      ariaLabel={`${day} closing time`}
                      value={hours.closes}
                      onValueChange={(closes) => updateDay(day, { ...hours, closes })}
                    />
                  </div>
                </ConditionalReveal>
              </div>
            );
          })}
        </div>

        <div className="special-hours-editor">
          <h3>Special dates and holidays</h3>
          <p>These override the normal week for one holiday or special trading day.</p>
          {setup.specialHours.length > 0 && (
            <div className="special-hours-list">
              {setup.specialHours.map((override) => (
                <div key={override.id} className="special-hours-row">
                  <span>
                    <strong>{override.label || override.date}</strong>
                    <small>
                      {override.label ? `${override.date} · ` : ""}
                      {override.closed
                        ? "Closed"
                        : `${formatTimeValue(override.opens)}–${formatTimeValue(override.closes)}`}
                    </small>
                  </span>
                  <button
                    className="text-button"
                    onClick={() =>
                      setSetup({
                        ...setup,
                        specialHours: setup.specialHours.filter((item) => item.id !== override.id),
                      })
                    }
                  >
                    Remove
                  </button>
                </div>
              ))}
            </div>
          )}
          <Field label="Date" hint="This date overrides the normal weekday schedule.">
            <input
              type="date"
              value={specialDate}
              onChange={(event) => setSpecialDate(event.target.value)}
            />
          </Field>
          <Field label="Holiday or note" hint="Optional. Example: Onam">
            <input
              value={specialLabel}
              onChange={(event) => setSpecialLabel(event.target.value)}
              placeholder="Holiday name or note"
            />
          </Field>
          <Field label="Hours for this date">
            <AnimatedSelect
              ariaLabel="Special-date hours"
              value={specialMode}
              onValueChange={(value) => setSpecialMode(value as "closed" | "custom")}
              options={[
                { value: "closed", label: "Closed all day" },
                { value: "custom", label: "Open for custom hours" },
              ]}
            />
          </Field>
          <ConditionalReveal show={specialMode === "custom"}>
            <div className="field-grid">
              <Field label="Opens">
                <TimeSelect ariaLabel="Special date opens" value={specialOpens} onValueChange={setSpecialOpens} />
              </Field>
              <Field label="Closes">
                <TimeSelect ariaLabel="Special date closes" value={specialCloses} onValueChange={setSpecialCloses} />
              </Field>
            </div>
          </ConditionalReveal>
          <Button secondary onClick={addSpecialHours}>Add special date</Button>
        </div>
      </Disclosure>
      {scheduleError && (
        <Notice tone="warning" announce="polite">
          {scheduleError}
        </Notice>
      )}
    </div>
  );
}

export function validateStoreHoursChange(
  setup: Setup,
  storeOpens: string,
  storeCloses: string,
) {
  const errors: string[] = [];
  if (!validTimeRange(storeOpens, storeCloses)) {
    errors.push("Store closing time must be later than opening time.");
    return errors;
  }
  if (
    setup.deliveryEnabled &&
    !timeRangeWithin(setup.opens, setup.closes, storeOpens, storeCloses)
  ) {
    errors.push(
      `Delivery is currently available ${setup.opens}–${setup.closes}. Change delivery hours first, or keep store hours wide enough to contain them.`,
    );
  }
  if (
    setup.pickupEnabled &&
    !setup.pickupUseStoreHours &&
    !timeRangeWithin(setup.pickupOpens, setup.pickupCloses, storeOpens, storeCloses)
  ) {
    errors.push(
      `Custom pickup is currently available ${setup.pickupOpens}–${setup.pickupCloses}. Change pickup hours first, or keep store hours wide enough to contain them.`,
    );
  }
  return errors;
}
export type PreparationState = "Preparing" | "Prepared" | "Interrupted";
export function Preparation({
  state,
  preparedCount,
  announce = true,
}: {
  state: PreparationState;
  preparedCount?: number;
  announce?: boolean;
}) {
  const reduceMotion = useReducedMotion();
  const complete = state === "Prepared";
  const failed = state === "Interrupted";
  const prepared = complete
    ? 5887
    : Math.max(0, Math.min(5887, preparedCount ?? 3901));
  const grouping = !complete && prepared >= 5600;
  return (
    <div
      className="preparation-status"
      role={announce ? "status" : undefined}
      aria-live={announce ? "polite" : undefined}
      aria-atomic="true"
    >
      <div className="progress-list">
        <div>
          <span className="done">
            <Icon name="check" size={16} />
          </span>
          <span>6,308 products found</span>
          <small>Complete</small>
        </div>
        <div>
          <span className="done">
            <Icon name="check" size={16} />
          </span>
          <span>421 matched with known products</span>
          <small>Reused</small>
        </div>
        <div>
          <span className={complete ? "done" : "current"}>
            {complete ? <Icon name="check" size={16} /> : "3"}
          </span>
          <span>{prepared.toLocaleString("en-IN")} of 5,887 products prepared</span>
          <small>
            {complete ? "Complete" : failed ? "Waiting" : "In progress"}
          </small>
        </div>
        <div>
          <span className={complete ? "done" : grouping ? "current" : "pending"}>
            {complete ? <Icon name="check" size={16} /> : "4"}
          </span>
          <span>Grouping packs of the same product</span>
          <small>{complete ? "Complete" : grouping ? "In progress" : "Up next"}</small>
        </div>
      </div>
      <div
        className="preparation-progress"
        role="progressbar"
        aria-label="Products prepared"
        aria-valuemin={0}
        aria-valuemax={5887}
        aria-valuenow={prepared}
      >
        <motion.div
          className="preparation-progress-fill"
          initial={false}
          animate={{ scaleX: prepared / 5887 }}
          transition={{ duration: reduceMotion ? 0 : 0.7, ease: [0.22, 1, 0.36, 1] }}
        />
      </div>
      {failed ? (
        <Notice tone="warning">
          <strong>We couldn’t finish preparing 100 products.</strong>
          <p>
            Completed work is preserved. Retry the remaining work when
            preparation is available.
          </p>
        </Notice>
      ) : complete ? (
        <Notice tone="positive">
          <strong>Catalog preparation is complete.</strong>
          <p>All saved results are ready for the catalog review.</p>
        </Notice>
      ) : (
        <p className="muted">
          You can continue setting up your store or close this page while
          products are prepared.
        </p>
      )}
    </div>
  );
}
export function Location({
  setup,
  setSetup,
}: {
  setup: Setup;
  setSetup: (s: Setup) => void;
}) {
  const [search, setSearch] = useState("Indiranagar");
  const [test, setTest] = useState(false);
  const [radiusDraft, setRadiusDraft] = useState(String(setup.radius));
  const reduceMotion = useReducedMotion();
  return (
    <div className="map-layout">
      <div>
        <Field label="Find your store">
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search by name or address"
          />
        </Field>
        <button
          className="place-result"
          onClick={() =>
            setSetup({
              ...setup,
              address: "12, 12th Main Road, Indiranagar, Bengaluru",
            })
          }
        >
          <Icon name="pin" />
          <span>
            <strong>{setup.name}</strong>
            <small>12th Main Road, Indiranagar, Bengaluru</small>
          </span>
          <Icon name="check" size={16} />
        </button>
        <Field label="Store address">
          <textarea
            value={setup.address}
            onChange={(e) => setSetup({ ...setup, address: e.target.value })}
          />
        </Field>
        {setup.deliveryEnabled ? (
          <>
            <Field
              label={`Delivery radius · ${setup.radius} km`}
              hint="The circle is a guide. Zapna checks each customer address before offering delivery."
            >
              <MotionSlider
                ariaLabel="Delivery radius"
                min={1}
                max={5}
                step={0.5}
                value={setup.radius}
                ariaValueText={(radius) => `${radius} kilometres`}
                onValueChange={(radius) => {
                  setRadiusDraft(String(radius));
                  setSetup({ ...setup, radius });
                }}
              />
            </Field>
            <Field label="Exact radius (km)">
              <input
                type="number"
                min="1"
                max="5"
                step="0.5"
                value={radiusDraft}
                onChange={(e) => setRadiusDraft(e.target.value)}
                onBlur={() => {
                  const parsed = Number(radiusDraft);
                  const radius = Math.max(
                    1,
                    Math.min(5, Number.isFinite(parsed) && parsed > 0 ? parsed : setup.radius),
                  );
                  setRadiusDraft(String(radius));
                  setSetup({ ...setup, radius });
                }}
              />
            </Field>
            <button className="text-button" onClick={() => setTest(!test)}>
              Check a delivery address
            </button>
            <ConditionalReveal show={test}>
              <Notice>
                Customers at 100 Feet Road can be offered delivery from this store.
              </Notice>
            </ConditionalReveal>
          </>
        ) : (
          <Notice>
            This outlet address is used for store pickup. Scheduled delivery is currently off.
          </Notice>
        )}
      </div>
      <div className="map-panel">
        <div className="sample-map-label">
          {setup.deliveryEnabled ? "Delivery area · Indiranagar" : "Pickup location · Indiranagar"}
        </div>
        <svg
          viewBox="0 0 500 460"
          role="img"
          aria-label={
            setup.deliveryEnabled
              ? `Street map with ${setup.radius} kilometre delivery radius`
              : "Street map showing the store pickup location"
          }
        >
          <rect width="500" height="460" fill="#F0F0ED" />
          <g fill="#e2e8dc">
            <rect x="22" y="24" width="104" height="100" rx="6" />
            <rect x="325" y="289" width="155" height="140" rx="6" />
          </g>
          <g stroke="white" strokeWidth="16">
            <path d="M0 150h500M0 270h500M0 380h500M155 0v460M295 0v460M425 0v460" />
            <path d="m0 50 500 180" strokeWidth="24" />
          </g>
          <g fill="#737776" fontSize="12" fontFamily="sans-serif">
            <text x="170" y="145">
              12th Main Road
            </text>
            <text x="15" y="265">
              100 Feet Road
            </text>
            <text x="324" y="365">
              Neighbourhood park
            </text>
            <text x="42" y="85">
              Indiranagar
            </text>
          </g>
          {setup.deliveryEnabled && (
            <motion.circle
              cx={250 + setup.pinOffset}
              cy="220"
              initial={false}
              animate={{ r: setup.radius * 35 }}
              transition={
                reduceMotion
                  ? { duration: 0 }
                  : { type: "spring", stiffness: 360, damping: 34, mass: 0.8 }
              }
              fill="#FF8A00"
              fillOpacity=".09"
              stroke="#A45900"
              strokeDasharray="5 5"
            />
          )}
          <motion.g
            initial={false}
            animate={{ x: 250 + setup.pinOffset, y: 220 }}
            transition={
              reduceMotion
                ? { duration: 0 }
                : { type: "spring", stiffness: 420, damping: 32, mass: 0.75 }
            }
          >
            <circle r="16" fill="#18181B" />
            <path
              d="m-5 0 5 5 5-10"
              fill="none"
              stroke="#FF8A00"
              strokeWidth="2"
            />
          </motion.g>
        </svg>
        <div className="map-bottom">
          <strong>Confirm your store entrance</strong>
          <p>Move the pin to the correct entrance.</p>
          <div className="inline">
            <button
              aria-label="Move pin west"
              onClick={() =>
                setSetup({
                  ...setup,
                  pinOffset: Math.max(-70, setup.pinOffset - 10),
                })
              }
            >
              <Icon name="back" />
            </button>
            <button
              aria-label="Move pin east"
              onClick={() =>
                setSetup({
                  ...setup,
                  pinOffset: Math.min(70, setup.pinOffset + 10),
                })
              }
            >
              <Icon name="arrow" />
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
export function Delivery({
  setup,
  setSetup,
  surface = "onboarding",
}: {
  setup: Setup;
  setSetup: (s: Setup) => void;
  surface?: "onboarding" | "settings";
}) {
  const fulfilmentChoice =
    setup.deliveryEnabled && setup.pickupEnabled
      ? "both"
      : setup.pickupEnabled
        ? "pickup"
        : "delivery";
  const setFulfilmentChoice = (choice: "delivery" | "both" | "pickup") => {
    const deliveryEnabled = choice !== "pickup";
    const pickupEnabled = choice !== "delivery";
    setSetup({
      ...setup,
      deliveryEnabled,
      pickupEnabled,
    });
  };
  const stopChoice = setup.riderCapacityMode === "custom" ? "custom" : setup.stops;
  const periods = deliveryPeriods(setup.opens, setup.closes);
  const validationErrors = fulfilmentValidation(setup);
  const commitCustomStops = () => {
    const parsed = Number(setup.customStopsDraft);
    const next = Math.max(1, Math.min(99, Number.isFinite(parsed) && parsed > 0 ? parsed : 5));
    setSetup({
      ...setup,
      riderCapacityMode: "custom",
      customStopsDraft: String(next),
      stops: String(next),
    });
  };
  return (
    <div className="fulfilment-form">
      <section className="policy-section fulfilment-choice-section">
        <div className="choice-card-grid" role="group" aria-label="Customer fulfilment method">
          <ChoiceCard
            title="Delivery"
            description="Customers choose an eligible delivery window."
            selected={fulfilmentChoice === "delivery"}
            onSelect={() => setFulfilmentChoice("delivery")}
          />
          <ChoiceCard
            title="Delivery + store pickup"
            description="Customers can choose delivery or collect a packed order."
            selected={fulfilmentChoice === "both"}
            onSelect={() => setFulfilmentChoice("both")}
          />
          <ChoiceCard
            title="Store pickup"
            description="Customers collect a packed order from your store."
            selected={fulfilmentChoice === "pickup"}
            onSelect={() => setFulfilmentChoice("pickup")}
          />
        </div>
      </section>

      <Field
        label="Minimum order value (₹)"
        hint={`${
          setup.deliveryEnabled && setup.pickupEnabled
            ? "Applies to both delivery and store-pickup orders."
            : setup.deliveryEnabled
              ? "Applies to delivery orders."
              : "Applies to store-pickup orders."
        } Use ₹0 if you do not want a minimum.`}
      >
        <input
          type="number"
          min="0"
          value={setup.minimum}
          onChange={(e) => setSetup({ ...setup, minimum: e.target.value })}
        />
      </Field>

      <ConditionalReveal show={setup.deliveryEnabled} className="policy-reveal">
        <section className="policy-section">
          <h2>Delivery</h2>
          <div className="field-grid">
            <Field label="Delivery fee (₹)">
              <input
                type="number"
                min="0"
                value={setup.fee}
                onChange={(e) => setSetup({ ...setup, fee: e.target.value })}
              />
            </Field>
            <Field
              label="Free delivery from (₹)"
              hint="Optional. Leave blank to always charge the delivery fee."
            >
              <input
                type="number"
                min="0"
                value={setup.freeDelivery}
                onChange={(e) =>
                  setSetup({ ...setup, freeDelivery: e.target.value })
                }
              />
            </Field>
            <Field label="Delivery starts">
              <TimeSelect
                ariaLabel="Delivery starts"
                value={setup.opens}
                onValueChange={(opens) => setSetup({ ...setup, opens })}
              />
            </Field>
            <Field label="Delivery ends">
              <TimeSelect
                ariaLabel="Delivery ends"
                value={setup.closes}
                onValueChange={(closes) => setSetup({ ...setup, closes })}
              />
            </Field>
          </div>
          <p className="small muted">
            Your weekly store schedule always wins. For example, if Sunday opens at
            4:00 PM, customers only see delivery times from 4:00 PM onward that day.
          </p>

          <div className="policy-subsection rider-capacity-section">
            <Field
              label="How many deliveries can one rider take at once?"
              help={<HelpTooltip content="This limits the number of customer stops in one rider's delivery run. Start with what one rider can safely carry and complete together; you can change it later." />}
              hint="This is the maximum number of customer deliveries in one rider run."
            >
              <AnimatedSelect
                ariaLabel="How many deliveries can one rider take at once?"
                value={stopChoice}
                onValueChange={(value) => {
                  if (value === "custom") {
                    setSetup({
                      ...setup,
                      riderCapacityMode: "custom",
                      customStopsDraft: setup.customStopsDraft || "5",
                    });
                    return;
                  }
                  setSetup({
                    ...setup,
                    riderCapacityMode: "preset",
                    stops: value,
                  });
                }}
                options={[
                  ...[1, 2, 3, 4].map((n) => ({
                    value: String(n),
                    label: `${n} ${n === 1 ? "delivery" : "deliveries"}`,
                  })),
                  { value: "custom", label: "Custom amount" },
                ]}
              />
            </Field>
            <ConditionalReveal show={setup.riderCapacityMode === "custom"}>
              <Field
                label="Deliveries per rider"
                hint="Enter the maximum number of stops one rider can safely complete in a run."
              >
                <input
                  type="number"
                  min="1"
                  max="99"
                  inputMode="numeric"
                  value={setup.customStopsDraft}
                  onChange={(e) => {
                    const next = e.target.value.replace(/\D/g, "").slice(0, 2);
                    const parsed = Number(next);
                    setSetup({
                      ...setup,
                      riderCapacityMode: "custom",
                      customStopsDraft: next,
                      stops: next && parsed >= 1 && parsed <= 99 ? next : setup.stops,
                    });
                  }}
                  onBlur={commitCustomStops}
                />
              </Field>
            </ConditionalReveal>
          </div>

          <Disclosure title="How many delivery orders can you handle?">
            <p>
              Set the most delivery orders your team can handle in each part of the day.
              When a period fills up, Zapna stops offering that period to new delivery
              customers. Store-pickup orders are not counted here.
            </p>
            {periods.map((period) => (
              <Field
                key={period.label}
                label={`${period.label} · ${period.range}`}
                help={
                  <HelpTooltip
                    content={`This is the most delivery orders Zapna will accept during ${period.range}. Once this period is full, customers are offered another available time.`}
                  />
                }
                hint={
                  period.active
                    ? `Maximum delivery orders Zapna should accept from ${period.range}.`
                    : "This period is outside your current delivery hours."
                }
              >
                <input
                  type="number"
                  min="1"
                  max="999"
                  inputMode="numeric"
                  disabled={!period.active}
                  aria-label={`${period.label} delivery limit`}
                  value={setup[period.key]}
                  onChange={(event) => setSetup({ ...setup, [period.key]: event.target.value })}
                />
              </Field>
            ))}
          </Disclosure>

          <div className="policy-subsection">
            <h3>Payment at delivery</h3>
            <ToggleSwitch
              checked={setup.cashOnDeliveryEnabled}
              onCheckedChange={(cashOnDeliveryEnabled) =>
                setSetup({ ...setup, cashOnDeliveryEnabled })
              }
              label="Allow cash on delivery"
              description="The rider collects the exact amount before marking the order delivered."
            />
          </div>

        </section>
      </ConditionalReveal>

      <ConditionalReveal show={setup.pickupEnabled} className="policy-reveal">
        <section className="policy-section pickup-policy-section">
          <h2>Store pickup</h2>
          <p className="muted pickup-hours-summary">
            {setup.pickupUseStoreHours
              ? `Pickup follows your weekly store schedule · ${weeklyHoursSummary(setup.weeklyHours)}.`
              : `Pickup is available ${setup.pickupOpens}–${setup.pickupCloses}.`}
          </p>
          <ToggleSwitch
            checked={!setup.pickupUseStoreHours}
            onCheckedChange={(useDifferentHours) =>
              setSetup({ ...setup, pickupUseStoreHours: !useDifferentHours })
            }
            label="Use different pickup hours"
            description="Only change this if pickup should be available at different times."
          />
          <ConditionalReveal show={!setup.pickupUseStoreHours}>
            <div className="field-grid pickup-hours">
              <Field label="Pickup available from">
                <TimeSelect
                  ariaLabel="Pickup available from"
                  value={setup.pickupOpens}
                  onValueChange={(pickupOpens) => setSetup({ ...setup, pickupOpens })}
                />
              </Field>
              <Field label="Pickup available until">
                <TimeSelect
                  ariaLabel="Pickup available until"
                  value={setup.pickupCloses}
                  onValueChange={(pickupCloses) => setSetup({ ...setup, pickupCloses })}
                />
              </Field>
            </div>
          </ConditionalReveal>
        </section>
      </ConditionalReveal>

      {validationErrors.length > 0 && (
        <Notice tone="warning">
          <strong>
            {surface === "settings"
              ? "Check these settings"
              : "Check these settings before continuing"}
          </strong>
          <ul className="validation-list">
            {validationErrors.map((error) => <li key={error}>{error}</li>)}
          </ul>
        </Notice>
      )}

      <section className="policy-section acceptance-section">
        <h2>When an order arrives</h2>
        <p className="muted">
          Choose whether Zapna sends accepted orders straight to the picking queue or
          waits for an operator to review them first.
        </p>
        <div className="acceptance-choice-grid" role="group" aria-label="Order acceptance">
          <ChoiceCard
            title="Accept orders automatically · Recommended"
            description="New orders go straight to the picking queue when stock and capacity are available."
            selected={setup.acceptance === "auto"}
            onSelect={() => setSetup({ ...setup, acceptance: "auto" })}
          />
          <ChoiceCard
            title="Review each order first"
            description="An operator confirms each order before picking. Stock and capacity may already be reserved while you review."
            selected={setup.acceptance === "manual"}
            onSelect={() => setSetup({ ...setup, acceptance: "manual" })}
          />
        </div>
      </section>
    </div>
  );
}

export function PaymentsSetup({
  setup,
  setSetup,
}: {
  setup: Setup;
  setSetup: (s: Setup) => void;
}) {
  const statusCopy = {
    "not-started": { label: "Not set up", tone: "neutral" as const },
    "under-review": { label: "Under review", tone: "warning" as const },
    "action-needed": { label: "Needs attention", tone: "warning" as const },
    active: { label: "Ready", tone: "positive" as const },
  };
  const status = statusCopy[setup.razorpayStatus];
  const markActive = () =>
    setSetup({
      ...setup,
      razorpayStatus: "active",
      onlinePaymentEnabled: true,
    });
  return (
    <div className="payments-setup">
      <div className="payment-provider-row">
        <div className="payment-provider-mark" aria-hidden="true">R</div>
        <div>
          <strong>Razorpay Route</strong>
          <p>Receive customer payments into your store’s bank account through Razorpay Route.</p>
        </div>
        <Badge tone={status.tone}>{status.label}</Badge>
      </div>

      {setup.razorpayStatus === "not-started" && (
        <>
          <Notice announce="polite">
            <strong>Razorpay handles the payment verification.</strong>
            <p>
              You’ll provide the required business, bank and verification details in
              Razorpay. Zapna only shows the connection status in this prototype.
            </p>
          </Notice>
          <Button
            onClick={() =>
              setSetup({ ...setup, razorpayStatus: "under-review" })
            }
          >
            Set up with Razorpay
            <Icon name="external" size={16} />
          </Button>
        </>
      )}

      {setup.razorpayStatus === "under-review" && (
        <Notice tone="warning" announce="polite">
          <strong>Razorpay is reviewing your details.</strong>
          <p>You can keep setting up Zapna. Online payments become available after approval.</p>
        </Notice>
      )}

      {setup.razorpayStatus === "action-needed" && (
        <>
          <Notice tone="warning" announce="assertive">
            <strong>Razorpay needs more information.</strong>
            <p>Open Razorpay to review the requested business or bank details.</p>
          </Notice>
          <Button
            secondary
            onClick={() => setSetup({ ...setup, razorpayStatus: "under-review" })}
          >
            Continue in Razorpay
            <Icon name="external" size={16} />
          </Button>
        </>
      )}

      {setup.razorpayStatus === "active" && (
        <>
          <Notice tone="positive" announce="polite">
            <strong>Online payments are ready.</strong>
            <p>Customer payments can be received through Razorpay Route.</p>
          </Notice>
          <div className="summary-rows payment-summary-rows">
            <p><span>Provider</span><strong>Razorpay Route</strong></p>
            <p><span>Bank account for payouts</span><strong>•••• {setup.payoutBankLast4}</strong></p>
            <p>
              <span>Cash on delivery</span>
              <strong>
                {setup.deliveryEnabled && setup.cashOnDeliveryEnabled
                  ? "Available for delivery"
                  : "Not offered"}
              </strong>
            </p>
          </div>
        </>
      )}

      {setup.razorpayStatus !== "active" && (
        <Disclosure title="Prototype payment status">
          <p>
            No Razorpay account is created and no bank or KYC data leaves this browser.
            These controls only let you inspect the return states Zapna needs to present.
          </p>
          <div className="inline prototype-state-actions">
            <Button secondary onClick={markActive}>Show verified return</Button>
            <Button
              secondary
              onClick={() =>
                setSetup({
                  ...setup,
                  razorpayStatus: "action-needed",
                  onlinePaymentEnabled: false,
                })
              }
            >
              Show action needed
            </Button>
          </div>
        </Disclosure>
      )}
    </div>
  );
}

export function Review({
  ready,
  resolve,
  initialTab = "Summary",
  showNavigation = true,
}: {
  ready: number;
  resolve: () => void;
  initialTab?: "Summary" | "Ready" | "Needs attention" | "Excluded";
  showNavigation?: boolean;
}) {
  type ReviewTab = "Summary" | "Ready" | "Needs attention" | "Excluded";
  const tabs: ReviewTab[] = ["Summary", "Ready", "Needs attention", "Excluded"];
  const [tab, setTab] = useState(initialTab);
  const [reason, setReason] = useState("All reasons");
  const [categoryChoice, setCategoryChoice] = useState(
    "Snacks & drinks / Chips & Namkeens",
  );
  const reduceMotion = useReducedMotion();
  return (
    <>
      <div className="review-counts">
        {([
          [ready.toLocaleString("en-IN"), "Ready", "positive"],
          [(6276 - ready).toString(), "Needs attention", "warning"],
          ["32", "Excluded", "danger"],
        ] as const).map(([count, label, tone]) =>
          showNavigation ? (
            <button
              className={`count ${tone}`}
              key={label}
              onClick={() => setTab(label)}
            >
              <strong>{count}</strong>
              <span>{label}</span>
            </button>
          ) : (
            <div className={`count ${tone}`} key={label}>
              <strong>{count}</strong>
              <span>{label}</span>
            </div>
          ),
        )}
      </div>
      {showNavigation && (
        <AnimatedTabs
          value={tab}
          onValueChange={setTab}
          ariaLabel="Catalog review"
          className="review-tabs"
          semantic="tabs"
          panelId="catalog-review-panel"
          options={tabs.map((value) => ({ value, label: value }))}
        />
      )}
      <div
        id="catalog-review-panel"
        role={showNavigation ? "tabpanel" : "region"}
        aria-labelledby={showNavigation ? tabTriggerId("catalog-review-panel", tab) : undefined}
        aria-label={showNavigation ? undefined : `${tab} catalog review details`}
        tabIndex={showNavigation ? 0 : undefined}
      >
        <AnimatePresence mode="popLayout" initial={false}>
          <motion.div
          key={tab}
          className="review-tab-panel"
          initial={reduceMotion ? false : { opacity: 0, y: 4 }}
          animate={{ opacity: 1, y: 0 }}
          exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -3 }}
          transition={
            reduceMotion
              ? { duration: 0 }
              : { duration: 0.16, ease: [0.22, 1, 0.36, 1] }
          }
        >
      {tab === "Summary" || tab === "Ready" ? (
        <>
          <div className="section-line">
            <h2>A few of your ready products</h2>
            <span>No individual approval needed</span>
          </div>
          <div className="sample-products">
            {products.map((p) => (
              <div key={p.id}>
                <img src={p.images[0]} alt={p.name} />
                <strong>{p.name}</strong>
                <small>
                  {p.variants[0].label} · {p.variants[0].displayPrice}
                </small>
              </div>
            ))}
          </div>
          <Notice>
            {6276 - ready} products need a decision and 32 have source errors.
            They will stay hidden. You can publish the Ready products now.
          </Notice>
        </>
      ) : tab === "Needs attention" ? (
        <>
          <Field label="Filter by reason">
            <AnimatedSelect
              ariaLabel="Filter by reason"
              value={reason}
              onValueChange={setReason}
              options={["All reasons", "Category", "Product details"].map((label) => ({
                value: label,
                label,
              }))}
            />
          </Field>
          {reason !== "Product details" && (
            <div className="exception">
              <div>
                <Badge tone="warning">Category</Badge>
                <h3>Store-made banana chips</h3>
                <p>
                  Source category: SNACK. Confirm Snacks & drinks / Chips &
                  Namkeens.
                </p>
                <small>
                  Item Code <code>1000</code> · Store-local product
                </small>
                <Field label="Category">
                  <AnimatedSelect
                    ariaLabel="Category for Store-made banana chips"
                    value={categoryChoice}
                    onValueChange={setCategoryChoice}
                    options={[
                      "Snacks & drinks / Chips & Namkeens",
                      "Snacks & drinks / Savouries",
                      "Bakery / Packaged snacks",
                      "Local & store-made / Snacks",
                    ].map((label) => ({ value: label, label }))}
                  />
                </Field>
              </div>
              <Button secondary disabled={ready > 6184} onClick={resolve}>
                {ready > 6184 ? "Category applied" : "Apply category"}
              </Button>
            </div>
          )}
          {reason !== "Category" && (
            <div className="exception">
              <div>
                <Badge tone="warning">Product details</Badge>
                <h3>Product details conflict with barcode evidence</h3>
                <p>
                  Check the item’s barcode in the source file. A category
                  decision cannot resolve this conflict.
                </p>
              </div>
            </div>
          )}
          <small>
            Representative examples from the {6276 - ready}-product queue.
          </small>
        </>
      ) : (
        <>
          <div className="exception">
            <div>
              <Badge tone="danger">Invalid source data</Badge>
              <h3>Two rows use the same Item Code</h3>
              <p>
                Rows 126 and 127 both use <code>100482</code>. Correct the
                duplicate in your inventory export, then upload again.
              </p>
            </div>
          </div>
          <div className="exception">
            <div>
              <h3>Selling price is missing</h3>
              <p>
                Row 318: replace “N/A” with a valid source price. This product
                cannot be published.
              </p>
            </div>
          </div>
          <small>
            Representative examples from 32 Excluded products. Presentation
            uncertainty is kept in Needs attention.
          </small>
        </>
      )}
          </motion.div>
        </AnimatePresence>
      </div>
    </>
  );
}
export function Onboarding({
  step,
  go,
  setup,
  setSetup,
  ready,
  resolve,
  progress,
  preparedCount,
  setProgress,
  publish,
}: {
  step: Step;
  go: (s: Step) => void;
  setup: Setup;
  setSetup: (s: Setup) => void;
  ready: number;
  resolve: () => void;
  progress: PreparationState;
  preparedCount: number;
  setProgress: (state: PreparationState) => void;
  publish: () => void;
}) {
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [otpError, setOtpError] = useState("");
  const [otpInfo, setOtpInfo] = useState("");
  const [fileError, setFileError] = useState("");
  const [file, setFile] = useState("");
  const [sheet, setSheet] = useState("ITEMS");
  const [headerRow, setHeaderRow] = useState("1");
  const [sourceIdentity, setSourceIdentity] = useState<"Item Code" | "Barcode">(
    "Item Code",
  );
  const [mapping, setMapping] = useState("");
  const [mobile, setMobile] = useState(false);
  const [legal, setLegal] = useState(false);
  const [entry, setEntry] = useState<"invite" | "signup">("invite");
  const [showLiveStore, setShowLiveStore] = useState(false);
  const [inspectLoaded, setInspectLoaded] = useState(false);
  const reduceMotion = useReducedMotion();
  const complete = progress === "Prepared";
  const failed = progress === "Interrupted";
  const storeHoursValid = weeklyHoursValidation(setup.weeklyHours).length === 0;
  const fulfilmentErrors = fulfilmentValidation(setup);
  useEffect(() => {
    if (step !== "Inspect" || inspectLoaded) return;
    const timer = window.setTimeout(() => setInspectLoaded(true), 850);
    return () => window.clearTimeout(timer);
  }, [inspectLoaded, step]);
  const next = (s: Step, label = "Continue", disabled = false) => (
    <div className="step-actions">
      <Button disabled={disabled} onClick={() => go(s)}>
        {label}
        <Icon name="arrow" size={17} />
      </Button>
    </div>
  );
  const content = (() => {
  switch (step) {
    case "Welcome":
      return (
        <>
          <AnimatePresence mode="wait" initial={false}>
            <motion.div
              key={entry}
              initial={{ opacity: 0, x: reduceMotion ? 0 : 8 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: reduceMotion ? 0 : -6 }}
              transition={{ duration: reduceMotion ? 0 : 0.18, ease: [0.22, 1, 0.36, 1] }}
            >
              <Heading
                title={entry === "invite" ? "Welcome to Zapna" : "Start selling with Zapna"}
              >
                {entry === "invite"
                  ? `You’ve been invited to set up ${setup.name}. Let’s start with your mobile number.`
                  : "Create your store account, then we’ll guide you through the same setup."}
              </Heading>
            </motion.div>
          </AnimatePresence>
          <AnimatedTabs
            value={entry}
            onValueChange={setEntry}
            ariaLabel="Choose how to start"
            className="entry-tabs"
            options={[
              { value: "invite", label: "I have an invite" },
              { value: "signup", label: "Start a new store" },
            ]}
          />
          <Field label="Mobile number" hint="Use any 10-digit example number here.">
            <div className="phone-input">
              <span>+91</span>
              <input
                type="tel"
                inputMode="numeric"
                maxLength={10}
                value={phone}
                onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))}
                placeholder="Enter mobile number"
              />
            </div>
          </Field>
          <div className="step-actions">
            <Button disabled={phone.length !== 10} onClick={() => go("Verify")}>
              Continue
              <Icon name="arrow" size={17} />
            </Button>
          </div>
          <p className="muted small">
            Prototype only: this screen does not send a text message.
          </p>
        </>
      );
    case "Verify":
      return (
        <>
          <Heading title="Check your phone">
            This prototype uses the sample code shown below. A live Zapna setup would send the code by SMS.
          </Heading>
          <p className="prototype-code-hint">
            Prototype code <code>123456</code>
          </p>
          <label className="otp-field">
            <span>Verification code</span>
            <input
              autoComplete="one-time-code"
              className="otp-hidden-input"
              inputMode="numeric"
              maxLength={6}
              value={code}
              onChange={(e) => {
                setCode(e.target.value.replace(/\D/g, ""));
                setOtpError("");
                setOtpInfo("");
              }}
              aria-invalid={!!otpError}
              aria-describedby={otpError ? "otp-error" : undefined}
            />
            <div className="otp-cells" aria-hidden="true">
              {Array.from({ length: 6 }, (_, index) => (
                <span
                  key={index}
                  className={
                    index < code.length
                      ? "filled"
                      : index === code.length
                        ? "active"
                        : ""
                  }
                >
                  {code[index] ?? ""}
                </span>
              ))}
            </div>
          </label>
          {otpError && (
            <p id="otp-error" role="alert">
              {otpError}
            </p>
          )}
          {otpInfo && (
            <p className="muted small" role="status" aria-live="polite">
              {otpInfo}
            </p>
          )}
          <div className="step-actions">
            <Button
              disabled={code.length !== 6}
              onClick={() => {
                if (code === "123456") {
                  setOtpError("");
                  go("Store");
                } else {
                  setOtpError("That code is not valid.");
                }
              }}
            >
              Verify and continue
              <Icon name="arrow" size={17} />
            </Button>
          </div>
          <div className="inline secondary-actions">
            <button
              className="text-button"
              onClick={() => {
                setOtpError("");
                setOtpInfo("A new verification code is ready.");
              }}
            >
              Resend code
            </button>
            <button
              className="text-button"
              onClick={() => {
                setCode("");
                setOtpError("");
                setOtpInfo("");
                go("Welcome");
              }}
            >
              Use another number
            </button>
          </div>
        </>
      );
    case "Store":
      return (
        <>
          <Heading title="What’s your store called?">
            This is the name customers will see when they shop.
          </Heading>
          <Field label="Store name">
            <input
              value={setup.name}
              onChange={(e) =>
                setSetup({
                  ...setup,
                  name: e.target.value,
                  legalSellerName: e.target.value,
                })
              }
            />
          </Field>
          <Field
            label="Customer support number"
            hint="Use an example contact number here."
          >
            <input
              type="tel"
              inputMode="numeric"
              maxLength={10}
              value={setup.supportPhone}
              onChange={(e) =>
                setSetup({
                  ...setup,
                  supportPhone: e.target.value.replace(/\D/g, ""),
                })
              }
              placeholder="Store contact number"
            />
          </Field>
          <div className="policy-subsection store-hours-section">
            <h2>Store operating hours</h2>
            <p className="muted">
              Set the normal week once. You can close individual days, open later on
              Sundays, and add holiday exceptions when needed.
            </p>
            <WeeklyHoursEditor setup={setup} setSetup={setSetup} />
          </div>
          {!storeHoursValid && (
            <Notice tone="warning">
              Check the weekly schedule before continuing. Overnight hours are not
              supported in this prototype.
            </Notice>
          )}
          {next(
            "Upload",
            "Continue",
            !setup.name.trim() ||
              setup.supportPhone.length !== 10 ||
              !storeHoursValid,
          )}
        </>
      );
    case "Upload":
      return (
        <>
          <Heading title="Add your products">
            Upload the CSV or Excel inventory export your supermarket already
            uses.
          </Heading>
          <FileUpload
            variant="dropzone"
            fileName={file}
            accept=".csv,.xlsx"
            hint="CSV or XLSX · Upload your complete inventory file"
            onFile={(f) => {
              if (/\.(csv|xlsx)$/i.test(f.name)) {
                setFile(f.name);
                setFileError("");
              } else setFileError("Choose a CSV or XLSX file.");
            }}
          />
          {fileError && <p role="alert">{fileError}</p>}
          <button
            className="text-button"
            onClick={() => {
              setFile("inventory-september.xlsx");
              setFileError("");
            }}
          >
            Use an example inventory file
          </button>
          {file && (
            <Notice>
              Selected: {file}. Next, Zapna checks the file and shows the product
              rows it found before anything is prepared.
            </Notice>
          )}
          {next("Inspect", "Continue", !file)}
          <p className="small muted">
            You’ll review the products before anything becomes visible to
            customers.
          </p>
        </>
      );
    case "Inspect":
      if (!inspectLoaded) {
        return (
          <>
            <Heading title="Checking your inventory file">
              Loading the table structure you will review next.
            </Heading>
            <Skeleton variant="ImportInspect" />
          </>
        );
      }
      return (
        <>
          <Heading title="We found 6,308 product rows">
            Check a few rows, then tell Zapna which code should stay attached to the
            same product on future uploads.
          </Heading>
          <div className="file-summary">
            <Icon name="orders" />
            <div>
              <strong>{file || "inventory-september.xlsx"}</strong>
              <p>
                Sheet: {sheet} <span>·</span> Header row: {headerRow}
              </p>
            </div>
            <Badge tone="positive">Table found</Badge>
          </div>
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>Item Code</th>
                  <th>Product name</th>
                  <th>Selling price</th>
                  <th>Stock</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>
                    <code>1000</code>
                  </td>
                  <td>BANANA CHIPS 200G</td>
                  <td>₹65</td>
                  <td>24</td>
                </tr>
                <tr>
                  <td>
                    <code>100482</code>
                  </td>
                  <td>TONED MILK 500ML</td>
                  <td>₹28</td>
                  <td>48</td>
                </tr>
                <tr>
                  <td>
                    <code>100483</code>
                  </td>
                  <td>BASMATI RICE 1KG</td>
                  <td>₹149</td>
                  <td>32</td>
                </tr>
              </tbody>
            </table>
          </div>
          <h2>Match the same products next time</h2>
          <Field label="Which code stays the same in future inventory files?">
            <AnimatedSelect
              ariaLabel="Which code stays the same in future inventory files?"
              value={sourceIdentity}
              onValueChange={(next) =>
                setSourceIdentity(next as "Item Code" | "Barcode")
              }
              options={[
                {
                  value: "Item Code",
                  label: "Item Code · Recommended",
                  description: "The product number from your own inventory system.",
                },
                {
                  value: "Barcode",
                  label: "Barcode",
                  description: "Use when the barcode is the stable code in every export.",
                },
              ]}
            />
          </Field>
          <p className="muted">
            {sourceIdentity === "Item Code" ? (
              <>
                Item Code <code>1000</code> is your store’s own product number.
                Zapna saves it for this store so the next stock file updates the
                same product instead of creating another one.
              </>
            ) : (
              <>
                Zapna will match later uploads using the barcode in your file. Your
                store Item Code is still kept separately.
              </>
            )}
          </p>
          <Disclosure title="Change table">
            <Field label="Sheet">
              <AnimatedSelect
                ariaLabel="Sheet"
                value={sheet}
                onValueChange={setSheet}
                options={[
                  { value: "ITEMS", label: "ITEMS" },
                  { value: "STOCK", label: "STOCK" },
                ]}
              />
            </Field>
            <Field label="Header row">
              <input
                type="number"
                min="1"
                value={headerRow}
                onChange={(e) => setHeaderRow(e.target.value)}
              />
            </Field>
            <small>
              Changing these fields updates the table choice shown in this flow.
            </small>
          </Disclosure>
          {next("Columns", "Looks right")}
        </>
      );
    case "Columns":
      return (
        <>
          <Heading title="One column needs your help">
            We matched 7 of 8 columns. Confirm what this remaining column means.
          </Heading>
          <div className="source-sample">
            <small>Column in your file</small>
            <h2>DEPT</h2>
            <p>DAIRY · GROCERY · SNACK</p>
          </div>
          <Field label="What does DEPT contain?">
            <AnimatedSelect
              ariaLabel="What does DEPT contain?"
              value={mapping}
              onValueChange={setMapping}
              placeholder="Choose a field"
              options={[
                { value: "Source category", label: "Source category" },
                { value: "Ignore this column", label: "Ignore this column" },
              ]}
            />
          </Field>
          <Disclosure title="View all matched columns">
            <p>
              ITEMCODE → Item Code
              <br />
              ITEMNAME → Product name
              <br />
              BARCODE → Barcode (validated separately)
              <br />
              RATE → Selling price
              <br />
              MRP → MRP
              <br />
              BALQTY → Stock
              <br />
              PACK → Pack label
            </p>
          </Disclosure>
          <Notice>
            <strong>How Zapna understands unfamiliar files</strong>
            <p>
              Zapna may use AI with a bounded sample of column names and
              representative product data. Your Item Code, barcode, prices, MRP,
              stock and product facts still come from your source file.
            </p>
          </Notice>
          <Disclosure title="Technical details">
            <p>No external AI request is made by this local prototype.</p>
          </Disclosure>
          {next("Prepare", "Confirm and prepare products", !mapping)}
        </>
      );
    case "Prepare":
      return (
        <>
          <Heading
            title={
              complete
                ? "Your products are prepared"
                : failed
                  ? "Preparation needs another try"
                  : "Preparing your products"
            }
          >
            Known products are reused. New products are prepared for your
            customers, with completed work saved as it finishes.
          </Heading>
          <Preparation state={progress} preparedCount={preparedCount} />
          {failed && (
            <button
              className="text-button"
              onClick={() => setProgress("Preparing")}
            >
              Retry remaining work
            </button>
          )}
          {next(
            "Delivery",
            "Set up delivery and pickup",
          )}
        </>
      );
    case "Delivery":
      return (
        <>
          <Heading title="How customers get their orders">
            Choose delivery, store pickup, or both. We’ll only ask for settings that apply.
          </Heading>
          <Delivery setup={setup} setSetup={setSetup} />
          {next(
            "Location",
            "Continue to store location",
            fulfilmentErrors.length > 0,
          )}
        </>
      );
    case "Location":
      return (
        <>
          <Heading title="Confirm your store location">
            {setup.deliveryEnabled
              ? "Find your store, confirm the entrance, and set the delivery area customers can order from."
              : "Find your store and confirm the entrance customers will use for pickup."}
          </Heading>
          <Location setup={setup} setSetup={setSetup} />
          {next("Payments", "Continue to payments", !setup.address.trim())}
        </>
      );
    case "Payments":
      return (
        <>
          <Heading title="Set up online payments">
            Connect Razorpay Route so customer payments can be received by your store.
          </Heading>
          <PaymentsSetup setup={setup} setSetup={setSetup} />
          {next(
            "Review",
            setup.razorpayStatus === "under-review"
              ? "Continue while Razorpay reviews"
              : "Continue to review",
            setup.razorpayStatus === "not-started" ||
              setup.razorpayStatus === "action-needed",
          )}
        </>
      );
    case "Review":
      return (
        <>
          <Heading
            title={
              complete
                ? "Your catalog is ready to review"
                : "Products are still being prepared"
            }
          >
            {complete
              ? "Publish the safe products. Come back to the exceptions when you’re ready."
              : "Completed work is preserved while you continue setting up your store."}
          </Heading>
          {complete ? (
            <>
              <Review ready={ready} resolve={resolve} />
              {next("Preview", "Preview customer store")}
            </>
          ) : (
            <>
              <Preparation state={progress} preparedCount={preparedCount} />
              <Notice>
                Preparation is still in progress. Completed work remains saved
                while the remaining products are prepared.
              </Notice>
              {failed && (
                <button
                  className="text-button"
                  onClick={() => setProgress("Preparing")}
                >
                  Retry remaining work
                </button>
              )}
              <Disclosure title="Prototype scenario controls">
                <button
                  className="text-button"
                  onClick={() => setProgress("Prepared")}
                >
                  Show completed preparation
                </button>
              </Disclosure>
            </>
          )}
        </>
      );
    case "Preview":
      return (
        <>
          <div className="section-line">
            <Heading title="See what your customers see">
              A representative sample of your Ready products, grouped by product
              and pack.
            </Heading>
            <AnimatedTabs
              value={mobile ? "mobile" : "desktop"}
              onValueChange={(value) => setMobile(value === "mobile")}
              ariaLabel="Customer preview size"
              className="preview-tabs"
              options={[
                { value: "desktop", label: "Desktop" },
                { value: "mobile", label: "Mobile" },
              ]}
            />
          </div>
          <div className="preview-stage">
            <PreviewFrame
              device={mobile ? "mobile" : "desktop"}
              label={`${mobile ? "Mobile" : "Desktop"} customer store preview`}
            >
              <Storefront
                name={setup.name}
                compact={mobile}
                serviceLabel={
                  setup.pickupEnabled
                    ? setup.deliveryEnabled
                      ? "Delivery + store pickup"
                      : "Store pickup"
                    : "Scheduled delivery"
                }
              />
            </PreviewFrame>
          </div>
          {next("Business", "Continue")}
        </>
      );
    case "Business":
      return (
        <>
          <Heading title="Business & invoice details">
            Confirm the seller details Zapna will show on operational documents.
          </Heading>
          <Field label="Legal seller name">
            <input
              value={setup.legalSellerName}
              onChange={(e) => setSetup({ ...setup, legalSellerName: e.target.value })}
            />
          </Field>
          <Field label="Invoice address">
            <textarea
              value={setup.invoiceAddress}
              onChange={(e) => setSetup({ ...setup, invoiceAddress: e.target.value })}
            />
          </Field>
          <Notice>
            Razorpay payment verification is handled in the Payments step. These
            fields only control the seller details shown inside this Zapna prototype.
          </Notice>
          <CheckboxField
            checked={legal}
            onCheckedChange={setLegal}
            label="I’ve reviewed the seller details."
          />
          {next(
            "Publish",
            "Review publication",
            !legal || !setup.legalSellerName.trim() || !setup.invoiceAddress.trim(),
          )}
        </>
      );
    case "Publish":
      return (
        <>
          <Heading title="Ready to open your store?">
            {setup.name} is not live yet. Review what customers will see and the operating settings Zapna will use.
          </Heading>
          <div className="publish-summary">
            <Icon name="store" size={32} />
            <strong>{ready.toLocaleString("en-IN")} products</strong>
            <span>Ready for your customer store</span>
          </div>
          <div className="summary-rows">
            <p>
              <span>Needs attention</span>
              <strong>{6276 - ready} · stays hidden</strong>
            </p>
            <p>
              <span>Excluded</span>
              <strong>32 · stays hidden</strong>
            </p>
            <p>
              <span>Minimum order value</span>
              <strong>₹{setup.minimum}</strong>
            </p>
            <p>
              <span>Store hours</span>
              <strong>{weeklyHoursSummary(setup.weeklyHours)}</strong>
            </p>
            {setup.specialHours.length > 0 && (
              <p>
                <span>Special-date overrides</span>
                <strong>{setup.specialHours.length} configured</strong>
              </p>
            )}
            {setup.deliveryEnabled && (
              <>
                <p>
                  <span>Delivery area</span>
                  <strong>{setup.radius} km around your outlet</strong>
                </p>
                <p>
                  <span>Delivery fee</span>
                  <strong>
                    ₹{setup.fee}
                    {setup.freeDelivery ? ` · Free from ₹${setup.freeDelivery}` : ""}
                  </strong>
                </p>
                <p>
                  <span>Delivery hours</span>
                  <strong>
                    {formatTimeValue(setup.opens)}–{formatTimeValue(setup.closes)} · only while the store is open
                  </strong>
                </p>
                <p>
                  <span>Delivery limits</span>
                  <strong>
                    {deliveryPeriods(setup.opens, setup.closes)
                      .filter((period) => period.active)
                      .map((period) => `${period.range}: ${setup[period.key]} orders`)
                      .join(" · ")}
                  </strong>
                </p>
              </>
            )}
            {setup.pickupEnabled && (
              <p>
                <span>Pickup hours</span>
                <strong>
                  {setup.pickupUseStoreHours
                    ? weeklyHoursSummary(setup.weeklyHours)
                    : `${formatTimeValue(setup.pickupOpens)}–${formatTimeValue(setup.pickupCloses)} · only while the store is open`}
                </strong>
              </p>
            )}
            <p>
              <span>Order acceptance</span>
              <strong>
                {setup.acceptance === "auto" ? "Automatic" : "Manual review"}
              </strong>
            </p>
            <p>
              <span>Customer fulfilment</span>
              <strong>
                {[
                  setup.deliveryEnabled ? "Delivery" : "",
                  setup.pickupEnabled ? "Store pickup" : "",
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </strong>
            </p>
            <p>
              <span>Online payments</span>
              <strong>
                {setup.razorpayStatus === "active"
                  ? `Razorpay Route · Ready · •••• ${setup.payoutBankLast4}`
                  : setup.razorpayStatus === "under-review"
                    ? "Razorpay Route · Under review"
                    : setup.razorpayStatus === "action-needed"
                      ? "Razorpay Route · Needs attention"
                      : "Razorpay Route · Not set up"}
              </strong>
            </p>
            {setup.deliveryEnabled && (
              <p>
                <span>Cash on delivery</span>
                <strong>{setup.cashOnDeliveryEnabled ? "Available" : "Not offered"}</strong>
              </p>
            )}
            {setup.deliveryEnabled && (
              <p>
                <span>Rider load</span>
                <strong>
                  {setup.stops} {setup.stops === "1" ? "delivery" : "deliveries"} at once
                </strong>
              </p>
            )}
          </div>
          {setup.razorpayStatus !== "active" && (
            <Notice tone="warning">
              <strong>Online payments are not ready yet.</strong>
              <p>
                Return to Payments and complete the Razorpay Route setup before opening
                the store in this prototype.
              </p>
            </Notice>
          )}
          <div className="step-actions">
            <Button disabled={setup.razorpayStatus !== "active"} onClick={publish}>
              {setup.razorpayStatus === "active"
                ? `Publish ${ready.toLocaleString("en-IN")} products`
                : "Waiting for Razorpay verification"}
              <Icon name="arrow" size={17} />
            </Button>
          </div>
        </>
      );
    case "Live":
      return (
        <>
          <div className="success-mark">
            <Icon name="check" size={30} />
          </div>
          <Heading title="Your store is live">
            {ready.toLocaleString("en-IN")} products are visible in your customer
            store.
          </Heading>
          <Notice>
            {6276 - ready} products still need attention and 32 are excluded.
            They remain hidden until resolved.
          </Notice>
          <Notice tone="positive">
            Razorpay Route is ready for online customer payments to your store.
          </Notice>
          <div className="step-actions">
            <Button onClick={publish}>
              Open Operator dashboard
              <Icon name="arrow" size={17} />
            </Button>
          </div>
          <button
            className="text-button"
            onClick={() => setShowLiveStore((shown) => !shown)}
          >
            {showLiveStore ? "Hide customer store" : "View customer store"}
          </button>
          <ConditionalReveal show={showLiveStore}>
            <div className="live-store-preview">
              <PreviewFrame device="desktop" label="Live customer store preview">
                <Storefront
                  name={setup.name}
                  serviceLabel={
                    setup.pickupEnabled
                      ? setup.deliveryEnabled
                        ? "Delivery + store pickup"
                        : "Store pickup"
                      : "Scheduled delivery"
                  }
                />
              </PreviewFrame>
            </div>
          </ConditionalReveal>
        </>
      );
  }
  })();
  return <SetupStepTransition stepKey={step}>{content}</SetupStepTransition>;
}
