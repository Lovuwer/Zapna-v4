"use client";
import { useEffect, useRef, useState } from "react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import {
  AnimatedSelect,
  AnimatedTabs,
  Badge,
  Button,
  ChoiceCard,
  ConditionalReveal,
  Disclosure,
  Field,
  FileUpload,
  Heading,
  Icon,
  Notice,
  Skeleton,
  tabTriggerId,
  ToggleSwitch,
} from "./ui";
import { modeCopy, orderingModeDescription, products, type Page } from "./seed";
import {
  Delivery,
  formatTimeValue,
  fulfilmentValidation,
  PaymentsSetup,
  Review,
  WeeklyHoursEditor,
  type Setup,
} from "./onboarding";
export type DemoState =
  | "Normal"
  | "New order"
  | "Loading"
  | "Empty"
  | "Error"
  | "Unavailable line"
  | "Rider progress";

export type NotificationPreferences = {
  newOrders: boolean;
  sound: boolean;
};

const journeyStages = [
  "accepted",
  "picker-claimed",
  "picking",
  "packed",
  "run-proposed",
  "released",
  "rider-claimed",
  "cod-collected",
  "delivered",
] as const;

type JourneyStage = (typeof journeyStages)[number];

type TeamRole = "Picker" | "Rider" | "Operator";
type TeamMember = {
  id: number;
  name: string;
  phone: string;
  role: TeamRole;
  status: "Active" | "Pending";
};

const journeyLabels: Record<JourneyStage, string> = {
  accepted: "Accepted",
  "picker-claimed": "Picker claimed",
  picking: "Picking",
  packed: "Packed",
  "run-proposed": "Delivery Run proposed",
  released: "Released to riders",
  "rider-claimed": "Rider claimed",
  "cod-collected": "COD collected",
  delivered: "Delivered",
};

export function Workspace({
  page,
  navigate,
  setup,
  setSetup,
  ready,
  resolve,
  mode,
  scenario,
  notificationPreferences,
  setNotificationPreferences,
  previewOrderNotification,
  openOrderId,
  openOrderRequest,
}: {
  page: Page;
  navigate: (p: Page) => void;
  setup: Setup;
  setSetup: (s: Setup) => void;
  ready: number;
  resolve: () => void;
  mode: keyof typeof modeCopy;
  scenario: DemoState;
  notificationPreferences: NotificationPreferences;
  setNotificationPreferences: (preferences: NotificationPreferences) => void;
  previewOrderNotification: () => void;
  openOrderId?: string;
  openOrderRequest?: number;
}) {
  const [updated, setUpdated] = useState(false);
  const [updatePreview, setUpdatePreview] = useState(false);
  const [order, setOrder] = useState("");
  const [accepted, setAccepted] = useState(false);
  const [stockReviewed, setStockReviewed] = useState(false);
  const [deliveryReviewed, setDeliveryReviewed] = useState(false);
  const [photo, setPhoto] = useState(false);
  const [photoName, setPhotoName] = useState("toned-milk-500ml.jpg");
  const [photoSrc, setPhotoSrc] = useState("/products/toned-milk-pouch.webp");
  const [photoAccepted, setPhotoAccepted] = useState(false);
  const [photoStatus, setPhotoStatus] = useState("");
  const [view, setView] = useState("Products");
  const [catalogQuery, setCatalogQuery] = useState("");
  const [settingsSection, setSettingsSection] = useState<
    "Store" | "Fulfilment" | "Payments" | "Printing" | "Team"
  >("Store");
  const [inventoryFile, setInventoryFile] = useState("");
  const [journey, setJourney] = useState<JourneyStage>("accepted");
  const [team, setTeam] = useState<TeamMember[]>([
    { id: 1, name: "Asha P.", phone: "•••• 4821", role: "Picker", status: "Active" },
    { id: 2, name: "Ravi K.", phone: "•••• 7314", role: "Rider", status: "Active" },
  ]);
  const [addingTeamMember, setAddingTeamMember] = useState(false);
  const [inviteName, setInviteName] = useState("");
  const [invitePhone, setInvitePhone] = useState("");
  const [inviteRole, setInviteRole] = useState<TeamRole>("Picker");
  const [teamStatus, setTeamStatus] = useState("");
  const [printPreview, setPrintPreview] = useState("");
  const [fulfilmentPrint, setFulfilmentPrint] = useState("");
  const [storeScheduleError, setStoreScheduleError] = useState("");
  const [fulfilmentDraft, setFulfilmentDraft] = useState(setup);
  const [fulfilmentApplied, setFulfilmentApplied] = useState(false);
  const [billHeader, setBillHeader] = useState(setup.name);
  const [billFooter, setBillFooter] = useState("Thank you for shopping with us");
  const [printSettings, setPrintSettings] = useState({
    bill: true,
    packing: true,
    pickup: true,
    deliveryLabel: true,
    largeOrderNumber: true,
  });
  const [printerConnection, setPrinterConnection] = useState<"usb" | "network">("usb");
  const [printerStatus, setPrinterStatus] = useState<"idle" | "searching" | "connected">("idle");
  const [printerIp, setPrinterIp] = useState("192.168.1.45");
  const [printerName, setPrinterName] = useState("");
  const [printerTestStatus, setPrinterTestStatus] = useState("");
  const teamTriggerRef = useRef<HTMLButtonElement>(null);
  const orderTriggerRefs = useRef<Record<string, HTMLButtonElement | null>>({});
  const orderDetailRef = useRef<HTMLElement>(null);
  const printerSearchTimerRef = useRef<number | null>(null);
  const reduceMotion = useReducedMotion();
  const unavailable = scenario === "Unavailable line";
  const inTransit = scenario === "Rider progress";
  const deliveryUsesCod = setup.deliveryEnabled && setup.cashOnDeliveryEnabled;
  const canReceiveNewOrders =
    setup.onlinePaymentEnabled ||
    (setup.deliveryEnabled && setup.cashOnDeliveryEnabled);
  const activeJourneyStages = deliveryUsesCod
    ? journeyStages
    : journeyStages.filter((stage) => stage !== "cod-collected");
  const effectiveJourney: JourneyStage =
    !deliveryUsesCod && journey === "cod-collected" ? "rider-claimed" : journey;
  const storedJourneyIndex = journeyStages.indexOf(effectiveJourney);
  const displayJourney: JourneyStage =
    inTransit && storedJourneyIndex < journeyStages.indexOf("rider-claimed")
      ? "rider-claimed"
      : effectiveJourney;
  const journeyIndex = journeyStages.indexOf(displayJourney);
  const catalogAttention = Math.max(0, 6276 - ready);
  const stockAttention =
    unavailable && setup.deliveryEnabled && setup.cashOnDeliveryEnabled && !stockReviewed;
  const deliveryAttention =
    setup.deliveryEnabled && scenario === "Rider progress" && !deliveryReviewed;
  const attentionAreas =
    (catalogAttention > 0 ? 1 : 0) +
    (stockAttention ? 1 : 0) +
    (deliveryAttention ? 1 : 0);
  const selectedOrderIsPickup =
    order === "1046" || (order === "1048" && !setup.deliveryEnabled);
  const selectedOrderPaidOnline =
    order === "1046" ||
    order === "1044" ||
    (order === "1043" && !deliveryUsesCod) ||
    (order === "1048" && setup.onlinePaymentEnabled);
  const advanceJourney = (next: JourneyStage) => setJourney(next);
  useEffect(() => {
    return () => {
      if (printerSearchTimerRef.current !== null) {
        window.clearTimeout(printerSearchTimerRef.current);
      }
    };
  }, []);
  useEffect(() => {
    if (page !== "Orders" || !openOrderId || !openOrderRequest) return;
    setOrder(openOrderId);
    setPrintPreview("");
    let secondFrame = 0;
    const firstFrame = requestAnimationFrame(() => {
      secondFrame = requestAnimationFrame(() => {
        orderDetailRef.current?.focus({ preventScroll: true });
        orderDetailRef.current?.scrollIntoView({ block: "nearest" });
      });
    });
    return () => {
      cancelAnimationFrame(firstFrame);
      if (secondFrame) cancelAnimationFrame(secondFrame);
    };
  }, [openOrderId, openOrderRequest, page]);
  const cancelPrinterSearch = () => {
    if (printerSearchTimerRef.current === null) return;
    window.clearTimeout(printerSearchTimerRef.current);
    printerSearchTimerRef.current = null;
  };
  const setPrintOption = (
    key: keyof typeof printSettings,
    enabled: boolean,
  ) => {
    setPrintSettings((current) => ({ ...current, [key]: enabled }));
    setPrintPreview("");
    setFulfilmentPrint("");
  };
  const updateStoreSchedule = (next: Setup) => {
    const errors = fulfilmentValidation(next);
    if (errors.length > 0) {
      setStoreScheduleError(errors[0]);
      return;
    }
    setStoreScheduleError("");
    setSetup(next);
    setFulfilmentDraft((current) => ({
      ...current,
      weeklyHours: next.weeklyHours,
      specialHours: next.specialHours,
      storeOpens: next.storeOpens,
      storeCloses: next.storeCloses,
    }));
  };
  const findPrinter = () => {
    cancelPrinterSearch();
    const requestedConnection = printerConnection;
    const requestedIp = printerIp.trim();
    setPrinterStatus("searching");
    setPrinterTestStatus("");
    printerSearchTimerRef.current = window.setTimeout(() => {
      setPrinterName(
        requestedConnection === "usb"
          ? "EPSON TM-T82X · USB"
          : `Thermal printer · ${requestedIp}`,
      );
      setPrinterStatus("connected");
      printerSearchTimerRef.current = null;
    }, 750);
  };
  const updateFulfilmentDraft = (next: Setup) => {
    setFulfilmentDraft(next);
    setFulfilmentApplied(false);
  };
  const applyFulfilmentDraft = () => {
    if (fulfilmentValidation(fulfilmentDraft).length !== 0) return;
    setSetup({
      ...setup,
      minimum: fulfilmentDraft.minimum,
      fee: fulfilmentDraft.fee,
      freeDelivery: fulfilmentDraft.freeDelivery,
      opens: fulfilmentDraft.opens,
      closes: fulfilmentDraft.closes,
      morningCapacity: fulfilmentDraft.morningCapacity,
      afternoonCapacity: fulfilmentDraft.afternoonCapacity,
      eveningCapacity: fulfilmentDraft.eveningCapacity,
      acceptance: fulfilmentDraft.acceptance,
      stops: fulfilmentDraft.stops,
      riderCapacityMode: fulfilmentDraft.riderCapacityMode,
      customStopsDraft: fulfilmentDraft.customStopsDraft,
      deliveryEnabled: fulfilmentDraft.deliveryEnabled,
      pickupEnabled: fulfilmentDraft.pickupEnabled,
      cashOnDeliveryEnabled: fulfilmentDraft.cashOnDeliveryEnabled,
      pickupUseStoreHours: fulfilmentDraft.pickupUseStoreHours,
      pickupOpens: fulfilmentDraft.pickupOpens,
      pickupCloses: fulfilmentDraft.pickupCloses,
    });
    setFulfilmentApplied(true);
  };
  const journeyProgress = (
    <div className="progress-list" role="group" aria-label="First order progress">
      {activeJourneyStages.map((stage, index) => {
        const stageIndex = journeyStages.indexOf(stage);
        return (
          <div key={stage}>
            <span
              className={
                stageIndex < journeyIndex
                  ? "done"
                  : stageIndex === journeyIndex
                    ? "current"
                    : "pending"
              }
            >
              {stageIndex < journeyIndex ? <Icon name="check" size={16} /> : index + 1}
            </span>
            <span>{journeyLabels[stage]}</span>
            <small>
              {stageIndex < journeyIndex
                ? "Complete"
                : stageIndex === journeyIndex
                  ? "Now"
                  : "Up next"}
            </small>
          </div>
        );
      })}
    </div>
  );
  const journeyOrderState: Record<JourneyStage, string> = {
    accepted: "Accepted",
    "picker-claimed": "Picker claimed",
    picking: "Picking",
    packed: "Packed",
    "run-proposed": "Ready for dispatch",
    released: "Released",
    "rider-claimed": "Out for delivery",
    "cod-collected": "Out for delivery",
    delivered: "Delivered",
  };
  const journeyLineState =
    journeyIndex < journeyStages.indexOf("picking")
      ? "Waiting to pick"
      : journeyIndex === journeyStages.indexOf("picking")
        ? "Picking"
        : "Picked";
  const counts = (
    <div className="operating-counts">
      <div>
        <strong>8</strong>
        <span>Orders in sample</span>
      </div>
      <div>
        <strong>3</strong>
        <span>Picking</span>
      </div>
      <div>
        <strong>2</strong>
        <span>Packed</span>
      </div>
      {setup.deliveryEnabled && (
        <div>
          <strong>2</strong>
          <span>Out for delivery</span>
        </div>
      )}
      {setup.pickupEnabled && (
        <div>
          <strong>1</strong>
          <span>Ready for pickup</span>
        </div>
      )}
    </div>
  );
  const orderRows: Array<{
    id: string;
    method: "Delivery" | "Pickup";
    window: string;
    state: string;
    payment: "COD" | "Paid online";
    total: string;
  }> = [];
  if (canReceiveNewOrders) {
    orderRows.push({
      id: "1048",
      method: setup.deliveryEnabled ? "Delivery" : "Pickup",
      window: setup.deliveryEnabled
        ? `${formatTimeValue(setup.opens)}–${formatTimeValue(setup.closes)}`
        : setup.pickupUseStoreHours
          ? "Within store hours"
          : `${formatTimeValue(setup.pickupOpens)}–${formatTimeValue(setup.pickupCloses)}`,
      state:
        setup.acceptance === "manual" && !accepted
          ? "Awaiting review"
          : "Accepted",
      payment: setup.onlinePaymentEnabled ? "Paid online" : "COD",
      total: "₹540",
    });
  }
  if (setup.deliveryEnabled) {
    if (setup.cashOnDeliveryEnabled) {
      orderRows.push({
        id: "1042",
        method: "Delivery",
        window: "4–6 PM",
        state: unavailable ? "Picking · Adjusted" : "Picking",
        payment: "COD",
        total: unavailable ? "₹265" : "₹310",
      });
    }
    orderRows.push({
      id: "1043",
      method: "Delivery",
      window: "4–6 PM",
      state: journeyOrderState[displayJourney],
      payment: deliveryUsesCod ? "COD" : "Paid online",
      total: "₹485",
    });
    orderRows.push({
      id: "1045",
      method: "Delivery",
      window: "4–6 PM",
      state:
        journeyIndex >= journeyStages.indexOf("rider-claimed")
          ? "Out for delivery"
          : "Packed",
      payment: deliveryUsesCod ? "COD" : "Paid online",
      total: "₹390",
    });
    if (setup.onlinePaymentEnabled) {
      orderRows.push({
        id: "1044",
        method: "Delivery",
        window: "6–8 PM",
        state:
          setup.acceptance === "manual" && !accepted
            ? "Awaiting review"
            : "Accepted",
        payment: "Paid online",
        total: "₹620",
      });
    }
  }
  if (setup.pickupEnabled && setup.onlinePaymentEnabled) {
    orderRows.push({
      id: "1046",
      method: "Pickup",
      window: "Ready from 5:10 PM",
      state: "Ready for pickup",
      payment: "Paid online",
      total: "₹275",
    });
  }
  if (scenario === "Loading")
    return (
      <>
        <Heading title={page}>
          Loading existing {page.toLowerCase()} content.
        </Heading>
        <Skeleton variant={page} />
      </>
    );
  if (scenario === "Error")
    return (
      <>
        <Heading title={page} />
        <Notice tone="warning">
          <strong>We couldn’t load {page.toLowerCase()}.</strong>
          <p>
            Your previous work is preserved. Try opening this section again.
          </p>
        </Notice>
      </>
    );
  if (scenario === "Empty")
    return (
      <>
        <Heading title={page} />
        <div className="empty-state">
          <Icon name={page === "Orders" ? "orders" : "box"} size={32} />
          <h2>
            {page === "Orders"
              ? "No orders yet"
              : page === "Inventory"
                ? "No inventory updates yet"
                : page === "Fulfilment"
                  ? "No runs ready to release"
                  : "Nothing needs your attention"}
          </h2>
          <p>
            {page === "Orders"
              ? "New accepted orders will appear here."
              : page === "Fulfilment"
                ? "Packed orders in eligible windows will appear here."
                : "New work will appear here when it needs your attention."}
          </p>
        </div>
      </>
    );
  if (page === "Overview")
    return (
      <>
        <div className="section-line">
          <Heading title={setup.name}>Indiranagar, Bengaluru</Heading>
          <Badge
            tone={mode === "Open" ? "positive" : mode === "Paused" ? "danger" : "warning"}
          >
            {mode}
          </Badge>
        </div>
        <p className="mode-description">{orderingModeDescription(mode, setup)}</p>
        <section>
          <div className="section-line">
            <h2>Store snapshot</h2>
            <span>Sample data · 6 September</span>
          </div>
          {counts}
          <button className="text-button" onClick={() => navigate("Orders")}>
            View orders <Icon name="arrow" size={16} />
          </button>
        </section>
        <section>
          <div className="section-line">
            <h2>Needs attention</h2>
            <span>
              {attentionAreas === 0
                ? "Nothing waiting"
                : `${attentionAreas} ${attentionAreas === 1 ? "area" : "areas"} to review`}
            </span>
          </div>
          {attentionAreas === 0 ? (
            <div className="empty-state">
              <h2>Nothing needs your attention</h2>
              <p>Orders, inventory, catalog and delivery work are clear.</p>
            </div>
          ) : (
            <>
              {stockAttention && (
                <button className="attention-row" onClick={() => navigate("Inventory")}>
                  <span className="attention-icon">
                    <Icon name="warning" />
                  </span>
                  <span>
                    <strong>Inventory · check a stock discrepancy</strong>
                    <p>
                      Milk Bread was unavailable during picking. Missing stock has not
                      been returned to sellable stock.
                    </p>
                  </span>
                  <Badge tone="warning">Action required</Badge>
                  <Icon name="arrow" />
                </button>
              )}
              {catalogAttention > 0 && (
                <button
                  className="attention-row"
                  onClick={() => {
                    setView("Needs attention");
                    navigate("Catalog");
                  }}
                >
                  <span className="attention-icon">
                    <Icon name="box" />
                  </span>
                  <span>
                    <strong>{catalogAttention} products need your review</strong>
                    <p>
                      Your {ready.toLocaleString("en-IN")} published products remain
                      available.
                    </p>
                  </span>
                  <Badge>For your review</Badge>
                  <Icon name="arrow" />
                </button>
              )}
              {deliveryAttention && (
                <button className="attention-row" onClick={() => navigate("Fulfilment")}>
                  <span className="attention-icon">
                    <Icon name="truck" />
                  </span>
                  <span>
                    <strong>Review a delivery address note</strong>
                    <p>
                      Delivery Run 9 · a Rider reported that the building entrance
                      differs from the saved customer note.
                    </p>
                  </span>
                  <Badge>For your review</Badge>
                  <Icon name="arrow" />
                </button>
              )}
            </>
          )}
        </section>
        <section>
          <div className="section-line">
            <h2>Inventory is up to date</h2>
            <Badge tone="positive">Current</Badge>
          </div>
          <p className="muted">
            Last successful update: {updated ? "just now" : "sample · 6 Sep, 9:41 AM"} ·{" "}
            {ready.toLocaleString("en-IN")} products online
          </p>
          <button className="text-button" onClick={() => navigate("Inventory")}>
            Upload stock file <Icon name="arrow" size={16} />
          </button>
        </section>
        <section>
          <div className="section-line">
            <h2>Team ready</h2>
            <Badge tone="positive">Picker + Rider active</Badge>
          </div>
          <p className="muted">
            Asha can claim picking work and Ravi can claim released Delivery Runs.
          </p>
          <button
            className="text-button"
            onClick={() => {
              setSettingsSection("Team");
              navigate("Settings");
            }}
          >
            Manage team
          </button>
        </section>
      </>
    );
  if (page === "Inventory")
    return (
      <>
        <div className="section-line">
          <Heading title="Inventory">
            {ready.toLocaleString("en-IN")} products online · Last updated{" "}
            {updated ? "just now" : "sample · 6 Sep at 9:41 AM"}
          </Heading>
          <Button onClick={() => setUpdatePreview(true)}>
            <Icon name="upload" size={17} />
            Upload stock file
          </Button>
        </div>
        {unavailable && (
          <section>
            <div className="section-line">
              <h2>Stock discrepancy</h2>
              <Badge tone={stockReviewed ? "neutral" : "warning"}>
                {stockReviewed ? "Reviewed" : "Action required"}
              </Badge>
            </div>
            <p>Milk Bread · one unit reported missing during picking on Order #1042.</p>
            <p className="muted">
              Investigate the physical stock before correcting inventory. This
              acknowledgement does not restore stock or make the unit sellable.
            </p>
            <Button
              secondary
              disabled={stockReviewed}
              onClick={() => setStockReviewed(true)}
            >
              {stockReviewed
                ? "Acknowledged · stock unchanged"
                : "Acknowledge discrepancy"}
            </Button>
          </section>
        )}
        {updatePreview ? (
          <div className="inventory-update">
            <h2>Upload stock file</h2>
            <FileUpload
              variant="dropzone"
              fileName={inventoryFile}
              accept=".xlsx,.csv"
              hint="Excel (.xlsx) or CSV · Use the same export shape you normally upload"
              onFile={(file) => setInventoryFile(file.name)}
            />
            {!inventoryFile && (
              <button
                className="text-button"
                onClick={() => setInventoryFile("inventory-september-06.xlsx")}
              >
                Use example stock file
              </button>
            )}
            {inventoryFile && (
              <>
                <h2>We recognise this file</h2>
                <p className="muted">
                  {inventoryFile} · Your confirmed Item Code and column choices are reused.
                </p>
                <div className="summary-rows">
                  <p>
                    <span>Existing products</span>
                    <strong>6,170 stock and price updates</strong>
                  </p>
                  <p>
                    <span>New products</span>
                    <strong>11 need preparation</strong>
                  </p>
                  <p>
                    <span>Unchanged products</span>
                    <strong>14</strong>
                  </p>
                </div>
                <Notice tone="warning">
                  New-product preparation is temporarily unavailable. Known stock
                  and price updates can still be applied.
                </Notice>
                <Button
                  onClick={() => {
                    setUpdated(true);
                    setUpdatePreview(false);
                    setInventoryFile("");
                  }}
                >
                  Apply 6,170 existing-product updates
                </Button>
              </>
            )}
            <Disclosure title="Technical details">
              <p>
                This local prototype does not read the selected file or write inventory.
                The counts shown here are fixed demonstration data.
              </p>
            </Disclosure>
          </div>
        ) : (
          <>
            {updated && (
              <Notice tone="positive" announce="polite">
                <strong>6,170 existing products updated</strong>
                <p>
                  11 new products remain hidden until preparation is available.
                  No column review was needed.
                </p>
              </Notice>
            )}
            <section>
              <h2>Recent inventory updates</h2>
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>File</th>
                      <th>When</th>
                      <th>Result</th>
                      <th>Products</th>
                    </tr>
                  </thead>
                  <tbody>
                    {updated && (
                      <tr>
                        <td>inventory-september-06.xlsx</td>
                        <td>Just now</td>
                        <td>
                          <Badge tone="positive">Updated</Badge>
                        </td>
                        <td>6,170 updated · 11 waiting</td>
                      </tr>
                    )}
                    <tr>
                      <td>inventory-september-06.xlsx</td>
                      <td>6 Sep, 9:41 AM</td>
                      <td>
                        <Badge tone="positive">Published</Badge>
                      </td>
                      <td>{ready.toLocaleString("en-IN")} visible</td>
                    </tr>
                    <tr>
                      <td>inventory-september-05.xlsx</td>
                      <td>5 Sep, 8:12 AM</td>
                      <td>
                        <Badge>No changes</Badge>
                      </td>
                      <td>Known products reused</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
          </>
        )}
      </>
    );
  if (page === "Catalog")
    return (
      <>
        <Heading title="Catalog">
          The products your customers see, and the ones that still need a
          decision.
        </Heading>
        <AnimatedTabs
          value={view as "Products" | "Needs attention" | "Images"}
          onValueChange={setView}
          ariaLabel="Catalog sections"
          className="catalog-tabs"
          semantic="tabs"
          panelId="catalog-section-panel"
          options={[
            { value: "Products", label: "Products" },
            { value: "Needs attention", label: "Needs attention" },
            { value: "Images", label: "Images" },
          ]}
        />
        <div
          id="catalog-section-panel"
          role="tabpanel"
          aria-labelledby={tabTriggerId("catalog-section-panel", view)}
          tabIndex={0}
          className="catalog-section-panel"
        >
        {view === "Products" ? (
          <>
          <label className="search operator-catalog-search">
            <Icon name="search" />
            <input
              aria-label="Search catalog products"
              placeholder="Search products or Item Code"
              value={catalogQuery}
              onChange={(e) => setCatalogQuery(e.target.value)}
            />
          </label>
          <div className="operator-catalog-grid" aria-label="Catalog products">
            {products
              .map((product, index) => ({
                product,
                itemCode: ["100482", "100483", "100484", "100485"][index] ?? "100000",
              }))
              .filter(({ product, itemCode }) => {
                const query = catalogQuery.trim().toLowerCase();
                return !query || product.name.toLowerCase().includes(query) || itemCode.includes(query);
              })
              .map(({ product, itemCode }) => {
              const variant = product.variants[0];
              return (
                <article className="operator-product" key={product.id}>
                  <img src={product.images[0]} alt="" />
                  <div className="operator-product-copy">
                    <div className="section-line">
                      <div>
                        <strong>{product.name}</strong>
                        <small>{variant.label} · {variant.displayPrice}</small>
                      </div>
                      <div className="inline catalog-statuses">
                        <Badge tone="positive">Online</Badge>
                        <Badge tone={variant.inStock ? "positive" : "warning"}>
                          {variant.inStock ? "In stock" : "Out of stock"}
                        </Badge>
                      </div>
                    </div>
                    <p>
                      Item Code <code>{itemCode}</code> · {product.categoryId}
                    </p>
                  </div>
                </article>
              );
            })}
          </div>
          </>
        ) : view === "Needs attention" ? (
          <Review
            ready={ready}
            resolve={resolve}
            initialTab="Needs attention"
            showNavigation={false}
          />
        ) : (
          <>
            <h2>Improve a product photo</h2>
            <p className="muted">
              Improve the photo for this exact catalog item. Cleanup must preserve
              the logo, printed claims, flavour, size and packaging.
            </p>
            <div className="summary-rows">
              <p>
                <span>Product</span>
                <strong>Toned Milk · 500 ml</strong>
              </p>
              <p>
                <span>Item Code</span>
                <strong><code>100482</code></strong>
              </p>
              <p>
                <span>Product and pack</span>
                <strong>Exact product and pack retained</strong>
              </p>
            </div>
            {photo ? (
              <>
                <div className="photo-comparison">
                  <figure>
                    <img
                      src={photoSrc}
                      alt="Original photo of Toned Milk 500 ml, Item Code 100482"
                    />
                    <figcaption>Original · {photoName}</figcaption>
                  </figure>
                  <figure>
                    <img
                      src={photoSrc}
                      alt="Cleanup preview of Toned Milk 500 ml, Item Code 100482"
                      style={{
                        filter: "brightness(1.08) contrast(1.1) saturate(0.96)",
                        background: "#fff",
                        padding: "10px",
                      }}
                    />
                    <figcaption>Cleanup preview · lighting and background refined</figcaption>
                  </figure>
                </div>
                <Notice announce="polite">
                  <strong>Product and pack are unchanged.</strong>
                  <p>
                    The preview adjusts presentation only. Package artwork, logo,
                    printed claims, flavour, size and container remain the same item.
                  </p>
                </Notice>
                <Button
                  disabled={photoAccepted}
                  onClick={() => {
                    setPhotoAccepted(true);
                    setPhotoStatus("Cleaned photo accepted for Toned Milk 500 ml.");
                  }}
                >
                  {photoAccepted ? "Photo accepted" : "Accept cleaned photo"}
                </Button>
                <button
                  className="text-button"
                  onClick={() => {
                    setPhoto(false);
                    setPhotoAccepted(false);
                    setPhotoName("toned-milk-500ml.jpg");
                    setPhotoSrc("/products/toned-milk-pouch.webp");
                    setPhotoStatus("Photo cleanup reset. Choose or reuse a product photo.");
                  }}
                >
                  Retake or replace photo
                </button>
              </>
            ) : (
              <>
                <FileUpload
                  label="Photo for Toned Milk · 500 ml"
                  hint="Choose only a genuine photo of Item Code 100482 — the exact package customers will receive."
                  fileName={photoName === "toned-milk-500ml.jpg" ? "" : photoName}
                  accept="image/*"
                  onFile={(file) => {
                    const reader = new FileReader();
                    reader.onload = () => {
                      if (typeof reader.result === "string") {
                        setPhotoSrc(reader.result);
                        setPhotoName(file.name);
                        setPhoto(true);
                        setPhotoStatus("Photo selected. Cleanup preview is ready for review.");
                      }
                    };
                    reader.readAsDataURL(file);
                  }}
                />
                <button
                  className="text-button"
                  onClick={() => {
                    setPhotoName("toned-milk-500ml.jpg");
                    setPhotoSrc("/products/toned-milk-pouch.webp");
                    setPhoto(true);
                    setPhotoStatus("Current product photo selected. Cleanup preview is ready for review.");
                  }}
                >
                  Use current product photo
                </button>
              </>
            )}
            <Disclosure title="Technical details">
              <p>
                This prototype simulates cleanup with a presentation-only visual
                adjustment to the same source image. No image-processing service is
                called, and the product/pack details are not changed.
              </p>
            </Disclosure>
            <p className="sr-only" role="status" aria-live="polite">{photoStatus}</p>
          </>
        )}
        </div>
      </>
    );
  if (page === "Orders")
    return (
      <>
        <div className="section-line">
          <Heading title="Orders">
            Track orders from acceptance to delivery or customer pickup.
          </Heading>
        </div>
        {unavailable && setup.deliveryEnabled && setup.cashOnDeliveryEnabled && (
          <Notice tone="warning">
            <strong>Order #1042 was adjusted</strong>
            <p>
              Milk Bread is unavailable. COD due is now ₹265, reduced from ₹310.
              Missing stock has not been returned to sellable stock.
            </p>
          </Notice>
        )}
        <div className="table-scroll">
          <table className="order-table">
            <thead>
              <tr>
                <th>Order</th>
                <th>Fulfilment</th>
                <th>When</th>
                <th>State</th>
                <th>Payment</th>
                <th>Total</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {orderRows.map(({ id, method, window, state, payment, total }) => (
                <tr key={id}>
                  <td>
                    <strong>#{id}</strong>
                    <small>Sample · 6 Sep · {id === "1042" ? "3:12" : "3:24"} PM</small>
                  </td>
                  <td><Badge>{method}</Badge></td>
                  <td>{window}</td>
                  <td>
                    <Badge
                      tone={state === "Awaiting review" ? "warning" : "neutral"}
                    >
                      {state}
                    </Badge>
                  </td>
                  <td>{payment}</td>
                  <td>{total}</td>
                  <td>
                    <button
                      ref={(element) => {
                        orderTriggerRefs.current[id] = element;
                      }}
                      className="text-button"
                      aria-label={`View order ${id}`}
                      aria-expanded={order === id}
                      aria-controls={`order-detail-${id}`}
                      onClick={() => {
                        setOrder(order === id ? "" : id);
                        setPrintPreview("");
                      }}
                    >
                      View <Icon name="arrow" size={15} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {order && (
          <section
            ref={orderDetailRef}
            className="order-detail"
            id={`order-detail-${order}`}
            tabIndex={-1}
          >
            <div className="section-line">
              <h2>Order #{order}</h2>
              <div className="order-detail-actions">
                {printSettings.bill && (
                  <Button secondary onClick={() => setPrintPreview(`Bill for Order #${order}`)}>
                    Print bill
                  </Button>
                )}
                {selectedOrderIsPickup ? (
                  printSettings.pickup && (
                    <Button
                      secondary
                      onClick={() => setPrintPreview(`Pickup slip for Order #${order}`)}
                    >
                      Print pickup slip
                    </Button>
                  )
                ) : (
                  printSettings.packing && (
                    <Button
                      secondary
                      onClick={() => setPrintPreview(`Packing slip for Order #${order}`)}
                    >
                      Print packing slip
                    </Button>
                  )
                )}
                {!selectedOrderIsPickup && printSettings.deliveryLabel && (
                  <Button secondary onClick={() => setPrintPreview(`Delivery label for Order #${order}`)}>
                    Print delivery label
                  </Button>
                )}
                <button
                  aria-label="Close order details"
                  onClick={() => {
                    const closingOrder = order;
                    setOrder("");
                    setPrintPreview("");
                    requestAnimationFrame(() =>
                      orderTriggerRefs.current[closingOrder]?.focus({ preventScroll: true }),
                    );
                  }}
                >
                  <Icon name="close" />
                </button>
              </div>
            </div>
            {printPreview && (
              <div className="print-document" role="region" aria-label={`${printPreview} preview`}>
                <div className="print-document-heading">
                  <div>
                    <strong>{billHeader}</strong>
                    <small>Zapna · Order #{order}</small>
                    {printSettings.largeOrderNumber && (
                      <strong className="print-order-number">Order #{order}</strong>
                    )}
                  </div>
                  <Badge>{printPreview}</Badge>
                </div>
                <div className="print-document-lines">
                  <p><span>Toned Milk · 500 ml × 2</span><strong>₹56</strong></p>
                  {order === "1042" && unavailable ? (
                    <p>
                      <span>Milk Bread · 400 g · Unavailable</span>
                      <strong>−₹45</strong>
                    </p>
                  ) : (
                    <p><span>Milk Bread · 400 g × 1</span><strong>₹45</strong></p>
                  )}
                  <p>
                    <span>{selectedOrderIsPickup ? "Pickup" : "Fulfilment"}</span>
                    <strong>{selectedOrderIsPickup ? "Store pickup" : "Delivery"}</strong>
                  </p>
                  <p>
                    <span>Payment</span>
                    <strong>
                      {selectedOrderPaidOnline ? "Paid online" : "Cash on delivery"}
                    </strong>
                  </p>
                  <p>
                    <span>
                      {order === "1042" || (order === "1048" && !selectedOrderPaidOnline)
                        ? "COD due"
                        : "Order total"}
                    </span>
                    <strong>
                      {order === "1042"
                        ? unavailable
                          ? "₹265"
                          : "₹310"
                        : order === "1043"
                          ? "₹485"
                          : order === "1045"
                            ? "₹390"
                          : order === "1044"
                            ? "₹620"
                            : order === "1048"
                              ? "₹540"
                              : "₹275"}
                    </strong>
                  </p>
                </div>
                <small className="print-document-footer">{billFooter}</small>
                <p className="small muted">Preview only. No printer is contacted by this prototype.</p>
              </div>
            )}
            {order === "1046" ? (
              <>
                <div className="order-facts">
                  <Badge>Pickup</Badge>
                  <Badge tone="positive">Paid online</Badge>
                </div>
                <p>Customer collection window: 5:10–6:00 PM · Pickup counter.</p>
                <div className="progress-list" role="group" aria-label="Pickup order progress">
                  {["Accepted", "Picking", "Packed", "Ready for pickup", "Picked up"].map(
                    (label, index) => (
                      <div key={label}>
                        <span className={index < 3 ? "done" : index === 3 ? "current" : "pending"}>
                          {index < 3 ? <Icon name="check" size={16} /> : index + 1}
                        </span>
                        <span>{label}</span>
                        <small>{index < 3 ? "Complete" : index === 3 ? "Now" : "Up next"}</small>
                      </div>
                    ),
                  )}
                </div>
              </>
            ) : order === "1044" || order === "1048" ? (
              <>
                <div className="order-facts">
                  <Badge>{selectedOrderIsPickup ? "Pickup" : "Delivery"}</Badge>
                  <Badge tone={selectedOrderPaidOnline ? "positive" : "neutral"}>
                    {selectedOrderPaidOnline ? "Paid online" : "COD"}
                  </Badge>
                </div>
                <p>
                  {setup.acceptance === "manual"
                    ? accepted
                      ? selectedOrderIsPickup
                        ? "Accepted by the Operator — Ready for a picker. Any committed stock remains attached to the order."
                        : "Accepted by the Operator — Ready for a picker. Any committed stock and delivery capacity remain attached to the order."
                      : selectedOrderIsPickup
                        ? "Waiting for your acknowledgement. Stock may already be committed."
                        : "Waiting for your acknowledgement. Stock and delivery capacity may already be committed."
                    : "Accepted automatically — Ready for a picker."}
                </p>
                {setup.acceptance === "manual" && !accepted && (
                  <Button onClick={() => setAccepted(true)}>
                    Accept order
                  </Button>
                )}
              </>
            ) : (
              <>
                <p>
                  {order === "1042"
                    ? "Picker has claimed this order."
                    : `Order #${order} is ${
                        order === "1045"
                          ? journeyIndex >= journeyStages.indexOf("rider-claimed")
                            ? "out for delivery"
                            : "packed"
                          : journeyOrderState[displayJourney].toLowerCase()
                      }.`}
                </p>
                <div className="summary-rows">
                  <p>
                    <span>Toned Milk · 500 ml × 2</span>
                    <strong>{order === "1042" ? "Picked" : journeyLineState}</strong>
                  </p>
                  <p>
                    <span>Milk Bread · 400 g</span>
                    <strong>
                      {unavailable && order === "1042"
                        ? "Unavailable · −₹45"
                        : order === "1042"
                          ? "Picked"
                          : journeyLineState}
                    </strong>
                  </p>
                  <p>
                    <span>
                      {!deliveryUsesCod ? "Payment" : "COD due"}
                    </span>
                    <strong>
                      {order === "1042"
                        ? unavailable
                          ? "₹265"
                          : "₹310"
                        : order === "1045"
                          ? deliveryUsesCod
                            ? "₹390"
                            : "Paid online · ₹390"
                          : deliveryUsesCod
                            ? "₹485"
                            : "Paid online · ₹485"}
                    </strong>
                  </p>
                </div>
              </>
            )}
            <p className="small muted">
              Picker and Rider actions are read-only here. Print actions create local previews only.
            </p>
          </section>
        )}
        {setup.deliveryEnabled && (
          <section>
            <div className="section-line">
              <h2>Order #1043 progress</h2>
              <Badge tone={displayJourney === "delivered" ? "positive" : "neutral"}>
                {journeyOrderState[displayJourney]}
              </Badge>
            </div>
            <p className="muted">
              Picker and Rider status changes appear here as the order moves through
              fulfilment. The Operator does not perform those role actions here.
            </p>
            {journeyProgress}
            {journeyIndex >= journeyStages.indexOf("run-proposed") && (
              <button className="text-button" onClick={() => navigate("Fulfilment")}>
                View Delivery Run <Icon name="arrow" size={16} />
              </button>
            )}
            <Disclosure title="Prototype scenario controls">
              <p>
                These controls only simulate updates that would normally arrive from
                the Picker and Rider applications.
              </p>
              {displayJourney === "accepted" && !inTransit && (
                <Button secondary onClick={() => advanceJourney("picker-claimed")}>
                  Show Picker claim
                </Button>
              )}
              {displayJourney === "picker-claimed" && !inTransit && (
                <Button secondary onClick={() => advanceJourney("picking")}>
                  Show Picking update
                </Button>
              )}
              {displayJourney === "picking" && !inTransit && (
                <Button secondary onClick={() => advanceJourney("packed")}>
                  Show Packed update
                </Button>
              )}
              {displayJourney === "packed" && !inTransit && (
                <Button secondary onClick={() => advanceJourney("run-proposed")}>
                  Show Delivery Run proposal
                </Button>
              )}
              {displayJourney === "delivered" && !inTransit && (
                <button className="text-button" onClick={() => advanceJourney("accepted")}>
                  Restart order progress
                </button>
              )}
            </Disclosure>
          </section>
        )}
      </>
    );
  if (page === "Fulfilment")
    return (
      <>
        <div className="section-line">
          <Heading title="Fulfilment">
            Packed orders, store pickup, Delivery Runs and progress on the road.
          </Heading>
        </div>
        {setup.pickupEnabled && (
          <section className="pickup-queue">
            <div className="section-line">
              <h2>Store pickup</h2>
              <Badge tone="positive">1 ready</Badge>
            </div>
            <div className="pickup-row">
              <div>
                <strong>Order #1046 · Ready for pickup</strong>
                <p>Paid online · Collection window 5:10–6:00 PM · Pickup counter</p>
              </div>
              <div className="inline fulfilment-print-actions">
                {printSettings.pickup && (
                  <Button
                    secondary
                    onClick={() => setFulfilmentPrint("Pickup slip · Order #1046")}
                  >
                    Print pickup slip
                  </Button>
                )}
                <Button
                  secondary
                  onClick={() => {
                    setOrder("1046");
                    navigate("Orders");
                  }}
                >
                  Open pickup order
                </Button>
              </div>
            </div>
            {fulfilmentPrint.startsWith("Pickup") && (
              <div className="print-document" role="region" aria-label="Pickup slip preview">
                <div className="print-document-heading">
                  <div>
                    <strong>{setup.name}</strong>
                    <small>Zapna · Order #1046</small>
                    {printSettings.largeOrderNumber && (
                      <strong className="print-order-number">Order #1046</strong>
                    )}
                  </div>
                  <Badge>Pickup slip</Badge>
                </div>
                <div className="print-document-lines">
                  <p><span>Customer collection</span><strong>5:10–6:00 PM</strong></p>
                  <p><span>Collection point</span><strong>Pickup counter</strong></p>
                  <p><span>Payment</span><strong>Paid online</strong></p>
                </div>
                <p className="small muted">Preview only. No printer is contacted by this prototype.</p>
              </div>
            )}
          </section>
        )}
        {setup.deliveryEnabled && (
          <section className="delivery-run-shell">
          {journeyIndex < journeyStages.indexOf("run-proposed") ? (
            <div className="delivery-run-state">
            <div className="section-line">
              <h2>No run ready to release</h2>
              <Badge>{journeyOrderState[displayJourney]}</Badge>
            </div>
            <p className="muted">
              Order #1043 is still {journeyOrderState[displayJourney].toLowerCase()}.
              Packed orders in an eligible window can be grouped into a Delivery Run.
            </p>
            <button className="text-button" onClick={() => navigate("Orders")}>
              View first order journey <Icon name="arrow" size={16} />
            </button>
          </div>
        ) : (
          <div className="delivery-run-state">
            <div className="section-line">
              <h2>Delivery Run 12</h2>
              <Badge
                tone={
                  journeyIndex >= journeyStages.indexOf("released")
                    ? "positive"
                    : "neutral"
                }
              >
                {displayJourney === "run-proposed"
                  ? "Ready for dispatch"
                  : displayJourney === "released"
                    ? "Released · waiting for a rider"
                    : displayJourney === "delivered" && setup.stops === "1"
                      ? "Completed"
                      : displayJourney === "delivered"
                        ? "Out for delivery · 1 stop remaining"
                        : "Out for delivery"}
              </Badge>
            </div>
            <p className="muted">
              {setup.stops === "1" ? "1 stop" : "2 stops"} · 4–6 PM · Maximum{" "}
              {setup.stops} {setup.stops === "1" ? "stop" : "stops"} per rider
            </p>
            <ol className="run-stops">
              <li>
                <span className="stop-number">1</span>
                <div>
                  <strong>Order #1043 · 12th Main Road</strong>
                  <p>
                    {deliveryUsesCod
                      ? displayJourney === "delivered"
                        ? "Delivered · COD collected ₹485"
                        : displayJourney === "cod-collected"
                          ? "COD collected ₹485 · delivery confirmation pending"
                          : displayJourney === "rider-claimed"
                            ? "Out for delivery · COD due ₹485"
                            : displayJourney === "released"
                              ? "Packed · released to riders"
                              : "Packed · COD due ₹485"
                      : displayJourney === "delivered"
                        ? "Delivered · paid online"
                        : displayJourney === "rider-claimed"
                          ? "Out for delivery · paid online"
                          : displayJourney === "released"
                            ? "Packed · paid online · released to riders"
                            : "Packed · paid online"}
                  </p>
                </div>
                <Badge tone={displayJourney === "delivered" ? "positive" : "neutral"}>
                  {displayJourney === "delivered"
                    ? "Delivered"
                    : displayJourney === "cod-collected"
                      ? "COD collected"
                      : displayJourney === "rider-claimed"
                        ? "On the way"
                        : "Packed"}
                </Badge>
              </li>
              {setup.stops !== "1" && (
                <li>
                  <span className="stop-number">2</span>
                  <div>
                    <strong>Order #1045 · 100 Feet Road</strong>
                    <p>
                      {deliveryUsesCod
                        ? journeyIndex >= journeyStages.indexOf("rider-claimed")
                          ? "Next stop · COD due ₹390"
                          : "Packed · COD due ₹390"
                        : journeyIndex >= journeyStages.indexOf("rider-claimed")
                          ? "Next stop · paid online"
                          : "Packed · paid online"}
                    </p>
                  </div>
                  <Badge>
                    {journeyIndex >= journeyStages.indexOf("rider-claimed")
                      ? "Next stop"
                      : "Packed"}
                  </Badge>
                </li>
              )}
            </ol>
            {(printSettings.deliveryLabel || printSettings.packing) && (
              <div className="inline fulfilment-print-actions">
                {printSettings.deliveryLabel && (
                  <Button
                    secondary
                    onClick={() => setFulfilmentPrint("Delivery labels · Run 12")}
                  >
                    Print delivery labels
                  </Button>
                )}
                {printSettings.packing && (
                  <Button
                    secondary
                    onClick={() => setFulfilmentPrint("Packing slips · Run 12")}
                  >
                    Print packing slips
                  </Button>
                )}
              </div>
            )}
            {fulfilmentPrint.includes("Run 12") && (
              <div className="print-document" role="region" aria-label="Delivery Run print preview">
                <div className="print-document-heading">
                  <div>
                    <strong>{setup.name}</strong>
                    <small>Zapna · Delivery Run 12 · 4–6 PM</small>
                    {printSettings.largeOrderNumber && (
                      <strong className="print-order-number">Orders #1043 + #1045</strong>
                    )}
                  </div>
                  <Badge>{fulfilmentPrint.split(" · ")[0]}</Badge>
                </div>
                <div className="print-document-lines">
                  <p><span>Stop 1 · Order #1043</span><strong>12th Main Road</strong></p>
                  {setup.stops !== "1" && (
                    <p><span>Stop 2 · Order #1045</span><strong>100 Feet Road</strong></p>
                  )}
                  <p><span>Maximum run stops</span><strong>{setup.stops}</strong></p>
                </div>
                <p className="small muted">Preview only. No printer is contacted by this prototype.</p>
              </div>
            )}
            {inTransit ? (
              <Notice>
                Claimed by Rider 01. Rider claim and stop progress are read-only
                Operator visibility.
              </Notice>
            ) : displayJourney === "run-proposed" ? (
              <Button onClick={() => advanceJourney("released")}>
                Release to riders
                <Icon name="arrow" size={16} />
              </Button>
            ) : displayJourney === "released" ? (
              <Notice>
                Released to eligible riders. A rider self-claims the run from
                the Rider app.
              </Notice>
            ) : displayJourney === "rider-claimed" ? (
              <Notice>
                Claimed by Rider 01. Stop progress is read-only here.
                {!deliveryUsesCod && " Payment was completed online before dispatch."}
              </Notice>
            ) : displayJourney === "cod-collected" ? (
              <Notice>
                ₹485 COD is recorded for Order #1043. Delivery confirmation is
                still pending.
              </Notice>
            ) : (
              <Notice tone="positive">
                {deliveryUsesCod
                  ? "Order #1043 was delivered with ₹485 COD collected."
                  : "Order #1043 was delivered. Payment was completed online."}
                {setup.stops === "1"
                  ? " Delivery Run 12 is complete."
                  : " One stop remains on Delivery Run 12."}
              </Notice>
            )}
            {journeyIndex >= journeyStages.indexOf("released") &&
              displayJourney !== "delivered" &&
              !inTransit && (
                <Disclosure title="Prototype scenario controls">
                  <p>
                    These controls only simulate status updates from the separate
                    Rider application. Release to riders is the Operator action.
                  </p>
                  {displayJourney === "released" && (
                    <Button secondary onClick={() => advanceJourney("rider-claimed")}>
                      Show Rider claim
                    </Button>
                  )}
                  {displayJourney === "rider-claimed" && (
                    <Button
                      secondary
                      onClick={() =>
                        advanceJourney(deliveryUsesCod ? "cod-collected" : "delivered")
                      }
                    >
                      {deliveryUsesCod ? "Show COD collection" : "Show Delivered update"}
                    </Button>
                  )}
                  {displayJourney === "cod-collected" && (
                    <Button secondary onClick={() => advanceJourney("delivered")}>
                      Show Delivered update
                    </Button>
                  )}
                </Disclosure>
              )}
            </div>
          )}
          </section>
        )}
        <section>
          <h2>Picking now</h2>
          <p className="muted">
            {setup.deliveryEnabled
              ? "3 orders claimed by pickers. Packed delivery orders in eligible windows can become Delivery Runs."
              : "1 pickup order is claimed by a picker. Packed pickup orders move to Ready for pickup."}
          </p>
          <button className="text-button" onClick={() => navigate("Orders")}>
            View orders
          </button>
        </section>
        {setup.deliveryEnabled && (
        <section>
          <div className="section-line">
            <h2>Delivery issue</h2>
            <Badge>
              {deliveryReviewed ? "Reviewed" : "For your review"}
            </Badge>
          </div>
          <p>
            Delivery Run 9 · the Rider reported that the building entrance differs
            from the saved customer note.
          </p>
          <p className="muted">
            The delivery itself is not blocked. Review the note so future attempts
            use the clearer entrance detail.
          </p>
          <Button
            secondary
            disabled={deliveryReviewed}
            onClick={() => setDeliveryReviewed(true)}
          >
            {deliveryReviewed ? "Delivery note reviewed" : "Mark note reviewed"}
          </Button>
        </section>
        )}
      </>
    );
  return (
    <>
      <Heading title="Settings">Store, fulfilment, payment, printing and team preferences.</Heading>
      <AnimatedTabs
        value={settingsSection}
        onValueChange={setSettingsSection}
        ariaLabel="Settings section"
        className="settings-tabs"
        semantic="tabs"
        panelId="settings-section-panel"
        options={[
          { value: "Store", label: "Store" },
          { value: "Fulfilment", label: "Delivery & pickup" },
          { value: "Payments", label: "Payments & payouts" },
          { value: "Printing", label: "Printing" },
          { value: "Team", label: "Team" },
        ]}
      />
      <div
        id="settings-section-panel"
        role="tabpanel"
        aria-labelledby={tabTriggerId("settings-section-panel", settingsSection)}
        tabIndex={0}
      >
      <AnimatePresence mode="popLayout" initial={false}>
      <motion.div
        key={settingsSection}
        className="settings-panel"
        initial={reduceMotion ? false : { opacity: 0, y: 4 }}
        animate={{ opacity: 1, y: 0 }}
        exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -3 }}
        transition={{ duration: reduceMotion ? 0 : 0.16, ease: [0.22, 1, 0.36, 1] }}
      >
      {settingsSection === "Store" && <section>
        <h2>Store details</h2>
        <Field label="Customer-facing store name">
          <input
            value={setup.name}
            onChange={(e) => setSetup({ ...setup, name: e.target.value })}
          />
        </Field>
        <div className="settings-hours-block">
          <h3>Store operating hours</h3>
          <p className="muted">
            Close individual days, use shorter Sunday hours, and add holiday overrides.
          </p>
          <WeeklyHoursEditor setup={setup} setSetup={updateStoreSchedule} />
          {storeScheduleError && (
            <Notice tone="warning" announce="polite">
              <strong>Store hours were not changed.</strong>
              <p>{storeScheduleError}</p>
            </Notice>
          )}
        </div>
        <div className="notification-settings settings-hours-block">
          <h3>New order alerts</h3>
          <p className="muted">
            Choose how this store computer gets staff attention when a new order arrives.
          </p>
          <div className="notification-setting-list">
            <ToggleSwitch
              checked={notificationPreferences.newOrders}
              onCheckedChange={(newOrders) =>
                setNotificationPreferences({ ...notificationPreferences, newOrders })
              }
              label="Show new order alerts"
              description="Show the order number and whether Zapna accepted it automatically."
            />
            <ToggleSwitch
              checked={notificationPreferences.sound}
              disabled={!notificationPreferences.newOrders}
              onCheckedChange={(sound) =>
                setNotificationPreferences({ ...notificationPreferences, sound })
              }
              label="Play a sound"
              description="Play a short sound with the visible new-order alert on this computer."
            />
          </div>
          <Button
            secondary
            disabled={!notificationPreferences.newOrders || !canReceiveNewOrders}
            onClick={previewOrderNotification}
          >
            <Icon name="volume" size={16} /> Preview new-order alert
          </Button>
          <p className="small muted">
            {canReceiveNewOrders
              ? "Prototype only: this preview does not request operating-system notification permission."
              : "No new-order preview is available until at least one enabled fulfilment method has an eligible payment method."}
          </p>
        </div>
      </section>}
      {settingsSection === "Fulfilment" && (
        <section className="settings-fulfilment">
          <div className="section-line">
            <div>
              <h2>Delivery & pickup</h2>
              <p className="muted">Change how customers can receive orders and the limits staff use.</p>
            </div>
          </div>
          <Delivery
            setup={fulfilmentDraft}
            setSetup={updateFulfilmentDraft}
            surface="settings"
          />
          <div className="settings-save-row">
            <Button
              disabled={fulfilmentValidation(fulfilmentDraft).length > 0}
              onClick={applyFulfilmentDraft}
            >
              Apply fulfilment changes
            </Button>
            {fulfilmentApplied && (
              <span className="small muted" role="status">Fulfilment settings applied.</span>
            )}
          </div>
        </section>
      )}
      {settingsSection === "Payments" && (
        <section className="settings-payments">
          <div className="section-line">
            <div>
              <h2>Payments & payouts</h2>
              <p className="muted">
                Razorpay Route handles online payment verification and payout details.
              </p>
            </div>
          </div>
          <PaymentsSetup setup={setup} setSetup={setSetup} />
          <div className="payment-operations-preview">
            <h3>Recent payouts</h3>
            <div className="summary-rows">
              <p>
                <span>Latest payout</span>
                <strong>{setup.razorpayStatus === "active" ? "₹12,460 · Sent to bank" : "Available after activation"}</strong>
              </p>
              <p>
                <span>Refunds</span>
                <strong>{setup.razorpayStatus === "active" ? "Nothing needs attention" : "—"}</strong>
              </p>
              <p>
                <span>Payment records</span>
                <strong>{setup.razorpayStatus === "active" ? "All payments matched" : "—"}</strong>
              </p>
            </div>
            <p className="small muted">
              Prototype only: these payout/refund rows are seeded UI and do not read Razorpay.
            </p>
          </div>
        </section>
      )}
      {settingsSection === "Printing" && <section className="printing-settings">
        <h2>Printing</h2>
        <p className="muted">
          Configure the documents staff can print from an order. Actual print actions live in Orders and Fulfilment.
        </p>
        <div className="field-grid">
          <Field label="Bill header">
            <input value={billHeader} onChange={(e) => setBillHeader(e.target.value)} />
          </Field>
          <Field label="Bill footer">
            <input value={billFooter} onChange={(e) => setBillFooter(e.target.value)} />
          </Field>
        </div>
        <div className="print-toggle-list">
          <ToggleSwitch
            checked={printSettings.bill}
            onCheckedChange={(checked) => setPrintOption("bill", checked)}
            label="Bill"
            description="Customer invoice or receipt."
          />
          <ToggleSwitch
            checked={printSettings.packing}
            onCheckedChange={(checked) => setPrintOption("packing", checked)}
            label="Packing slip"
            description="Picker-facing item summary."
          />
          <ToggleSwitch
            checked={printSettings.pickup}
            onCheckedChange={(checked) => setPrintOption("pickup", checked)}
            label="Pickup slip"
            description="Collection reference for pickup orders."
          />
          <ToggleSwitch
            checked={printSettings.deliveryLabel}
            onCheckedChange={(checked) => setPrintOption("deliveryLabel", checked)}
            label="Delivery label"
            description="Customer and stop label for delivery orders."
          />
          <ToggleSwitch
            checked={printSettings.largeOrderNumber}
            onCheckedChange={(checked) => setPrintOption("largeOrderNumber", checked)}
            label="Large order number on printouts"
            description="Makes Order #1048 easy to spot at the packing counter."
          />
        </div>
        <div className="printer-setup">
          <div className="section-line">
            <div>
              <h3>Printer connection</h3>
              <p className="muted">
                Connect the thermal printer already used at the store, then run a test print.
              </p>
            </div>
            {printerStatus === "connected" && <Badge tone="positive">Connected</Badge>}
          </div>
          <div className="printer-connection-grid" role="group" aria-label="Printer connection type">
            <ChoiceCard
              title={<> <Icon name="usb" size={17} /> USB printer</>}
              description="Best when the printer is plugged into this store computer."
              selected={printerConnection === "usb"}
              onSelect={() => {
                cancelPrinterSearch();
                setPrinterConnection("usb");
                setPrinterStatus("idle");
                setPrinterName("");
                setPrinterTestStatus("");
              }}
            />
            <ChoiceCard
              title={<> <Icon name="wifi" size={17} /> Network printer</>}
              description="Use a Wi-Fi or LAN printer available on the store network."
              selected={printerConnection === "network"}
              onSelect={() => {
                cancelPrinterSearch();
                setPrinterConnection("network");
                setPrinterStatus("idle");
                setPrinterName("");
                setPrinterTestStatus("");
              }}
            />
          </div>
          <ConditionalReveal show={printerConnection === "network"}>
            <Field label="Printer address" hint="Usually shown in the printer's network settings.">
              <input
                value={printerIp}
                onChange={(event) => {
                  cancelPrinterSearch();
                  setPrinterIp(event.target.value);
                  setPrinterStatus("idle");
                  setPrinterName("");
                }}
                placeholder="192.168.1.45"
              />
            </Field>
          </ConditionalReveal>
          {printerStatus !== "connected" ? (
            <div className="printer-actions">
              <Button
                secondary
                disabled={printerStatus === "searching" || (printerConnection === "network" && !printerIp.trim())}
                onClick={findPrinter}
              >
                <Icon name="printer" size={16} />
                {printerStatus === "searching" ? "Looking for printers…" : "Find printers"}
              </Button>
              {printerStatus === "searching" && (
                <span className="small muted" role="status">Checking this computer and connection…</span>
              )}
            </div>
          ) : (
            <>
              <Notice tone="positive" announce="polite">
                <strong>{printerName}</strong>
                <p>Ready for manual print actions from Orders and Fulfilment.</p>
              </Notice>
              <div className="printer-actions">
                <Button
                  secondary
                  onClick={() => setPrinterTestStatus("Test print preview created. No printer was contacted in this prototype.")}
                >
                  Test print
                </Button>
                <button
                  className="text-button"
                  onClick={() => {
                    cancelPrinterSearch();
                    setPrinterStatus("idle");
                    setPrinterName("");
                    setPrinterTestStatus("");
                  }}
                >
                  Change printer
                </button>
              </div>
            </>
          )}
          {printerTestStatus && <p className="small muted" role="status">{printerTestStatus}</p>}
          <Notice>
            <strong>How Zapna would print from a browser</strong>
            <p>
              A small print helper on the store computer can bridge Zapna to USB or network thermal printers.
              Printing remains manual by default.
            </p>
          </Notice>
          <Disclosure title="Technical details">
            <p>
              Pilot integration candidate: QZ Tray, an open-source local print bridge for web apps.
              This prototype does not install, connect to, or send data to QZ Tray or any printer.
            </p>
          </Disclosure>
        </div>
      </section>}
      {settingsSection !== "Team" && (
        <div className="settings-save-row">
          <p className="small muted">
            {settingsSection === "Fulfilment"
              ? "Fulfilment changes stay in this draft until you apply them. Resolve any warning first."
              : "Changes apply immediately in this local prototype."}
          </p>
        </div>
      )}
      {settingsSection === "Team" && <section className="team-section">
        <div className="section-line">
          <div>
            <div className="inline">
              <h2>Team access</h2>
              <Badge>Owner access</Badge>
            </div>
            <p className="muted">Store owners can invite Pickers, Riders or another Operator.</p>
          </div>
          <Button
            ref={teamTriggerRef}
            type="button"
            secondary
            aria-expanded={addingTeamMember}
            aria-controls="team-invite-panel"
            onClick={() => setAddingTeamMember((value) => !value)}
          >
            <Icon name="plus" size={16} /> Add team member
          </Button>
        </div>
        <AnimatePresence initial={false}>
          {addingTeamMember && (
            <motion.div
              id="team-invite-panel"
              className="team-invite"
              layout="position"
              initial={reduceMotion ? false : { opacity: 0, y: -5 }}
              animate={{ opacity: 1, y: 0 }}
              exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -4 }}
              transition={{ duration: reduceMotion ? 0 : 0.22, ease: [0.22, 1, 0.36, 1] }}
            >
              <div className="field-grid">
                <Field label="Name">
                  <input value={inviteName} onChange={(e) => setInviteName(e.target.value)} />
                </Field>
                <Field label="Mobile number">
                  <input
                    inputMode="numeric"
                    maxLength={10}
                    value={invitePhone}
                    onChange={(e) => setInvitePhone(e.target.value.replace(/\D/g, ""))}
                  />
                </Field>
              </div>
              <Field label="Role">
                <AnimatedSelect
                  ariaLabel="Role"
                  value={inviteRole}
                  onValueChange={(next) => setInviteRole(next as TeamRole)}
                  options={["Picker", "Rider", "Operator"].map((label) => ({
                    value: label,
                    label,
                  }))}
                />
              </Field>
              <div className="inline">
                <Button
                  disabled={!inviteName.trim() || invitePhone.length !== 10}
                  onClick={() => {
                    const invitedName = inviteName.trim();
                    setTeam((members) => [
                      ...members,
                      {
                        id: Date.now(),
                        name: invitedName,
                        phone: `•••• ${invitePhone.slice(-4)}`,
                        role: inviteRole,
                        status: "Pending",
                      },
                    ]);
                    setTeamStatus(`${invitedName} was added as a pending ${inviteRole} invite.`);
                    setInviteName("");
                    setInvitePhone("");
                    setInviteRole("Picker");
                    setAddingTeamMember(false);
                    requestAnimationFrame(() =>
                      teamTriggerRef.current?.focus({ preventScroll: true }),
                    );
                  }}
                >
                  Send invite
                </Button>
                <button
                  className="text-button"
                  onClick={() => {
                    setAddingTeamMember(false);
                    requestAnimationFrame(() =>
                      teamTriggerRef.current?.focus({ preventScroll: true }),
                    );
                  }}
                >
                  Cancel
                </button>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
        <div className="team-list">
          <AnimatePresence initial={false}>
            {team.map((member) => (
              <motion.div
                layout
                key={member.id}
                className="team-row"
                initial={{ opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -6 }}
              >
                <span className="team-avatar">{member.name.charAt(0)}</span>
                <span>
                  <strong>{member.name}</strong>
                  <small>{member.phone}</small>
                </span>
                <Badge>{member.role}</Badge>
                <Badge tone={member.status === "Active" ? "positive" : "warning"}>{member.status}</Badge>
                {member.status === "Pending" && (
                  <button
                    className="text-button"
                    onClick={() => {
                      setTeam((members) => members.filter((item) => item.id !== member.id));
                      setTeamStatus(`${member.name}'s pending invite was revoked.`);
                      requestAnimationFrame(() =>
                        teamTriggerRef.current?.focus({ preventScroll: true }),
                      );
                    }}
                  >
                    Revoke
                  </button>
                )}
              </motion.div>
            ))}
          </AnimatePresence>
        </div>
        <p className="sr-only" role="status" aria-live="polite">{teamStatus}</p>
        <p className="small muted">Prototype only: invites stay in local state and no SMS is sent.</p>
      </section>}
      </motion.div>
      </AnimatePresence>
      </div>
    </>
  );
}
