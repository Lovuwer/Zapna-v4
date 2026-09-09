"use client";
// Three V5-003 structural variants. Local throwaway state; no production clients.
import { useEffect, useRef, useState } from "react";
import {
  AnimatePresence,
  LayoutGroup,
  MotionConfig,
  motion,
  useReducedMotion,
} from "motion/react";
import {
  AnimatedSelect,
  Badge,
  Brand,
  Icon,
  OrderNotification,
  SetupProgressRail,
  StoreModeControl,
} from "../components/ui";
import {
  families,
  modeCopy,
  navItems,
  orderingModeDescription,
  steps,
  type Page,
  type Step,
} from "../components/seed";
import {
  initialSetup,
  Onboarding,
  Preparation,
  type PreparationState,
} from "../components/onboarding";
import { Storefront } from "../components/storefront";
import {
  Workspace,
  type DemoState,
  type NotificationPreferences,
} from "../components/workspace";
const variants = ["Stripe Focus", "Live Context", "Focus View"];
export default function Prototype() {
  const [variant, setVariant] = useState(0);
  const [step, setStep] = useState<Step>("Welcome");
  const [workspace, setWorkspace] = useState(false);
  const [page, setPage] = useState<Page>("Overview");
  const [setup, setSetup] = useState(initialSetup);
  const [ready, setReady] = useState(6184);
  const [progress, setProgress] = useState<PreparationState>("Preparing");
  const [preparedCount, setPreparedCount] = useState(3901);
  const [preparationStarted, setPreparationStarted] = useState(false);
  const [mode, setMode] = useState<keyof typeof modeCopy>("Open");
  const [scenario, setScenario] = useState<DemoState>("Normal");
  const [notificationPreferences, setNotificationPreferences] = useState<NotificationPreferences>({
    newOrders: true,
    sound: true,
  });
  const [orderNotification, setOrderNotification] = useState(false);
  const [orderNavigationRequest, setOrderNavigationRequest] = useState(0);
  const [help, setHelp] = useState(false);
  const [mobileNav, setMobileNav] = useState(false);
  const [prototypeOpen, setPrototypeOpen] = useState(false);
  const reduceMotion = useReducedMotion();
  const helpButtonRef = useRef<HTMLButtonElement>(null);
  const helpDialogRef = useRef<HTMLDialogElement>(null);
  const mobileMenuButtonRef = useRef<HTMLButtonElement>(null);
  const mobileNavDialogRef = useRef<HTMLDialogElement>(null);
  const mobileNavNavigatedRef = useRef(false);
  useEffect(() => {
    const params = new URLSearchParams(location.search);
    const v = params.get("variant");
    if (v && ["A", "B", "C"].includes(v))
      setVariant(["A", "B", "C"].indexOf(v));
    const s = params.get("step");
    if (s && steps.includes(s as Step)) setStep(s as Step);
    const w = params.get("workspace");
    if (w === "true") setWorkspace(true);
    const p = params.get("page");
    if (p && navItems.some(([name]) => name === p)) setPage(p as Page);
  }, []);
  const changeVariant = (n: number) => {
    const next = (n + 3) % 3;
    setVariant(next);
    const url = new URL(location.href);
    url.searchParams.set("variant", ["A", "B", "C"][next]);
    history.replaceState(null, "", url);
  };
  useEffect(() => {
    const listener = (e: KeyboardEvent) => {
      const el = e.target as HTMLElement;
      if (el.closest("input,textarea,select,button,[contenteditable]")) return;
      if (e.key === "ArrowLeft") {
        e.preventDefault();
        changeVariant(variant - 1);
      }
      if (e.key === "ArrowRight") {
        e.preventDefault();
        changeVariant(variant + 1);
      }
    };
    window.addEventListener("keydown", listener);
    return () => window.removeEventListener("keydown", listener);
  }, [variant]);
  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      const heading = workspace
        ? document.querySelector<HTMLHeadingElement>(".workspace-page-transition h1")
        : document.querySelector<HTMLHeadingElement>(`[data-step-key="${step}"] h1`);
      heading?.focus({ preventScroll: true });
      window.scrollTo({ top: 0, left: 0, behavior: "auto" });
    });
    return () => cancelAnimationFrame(frame);
  }, [step, page, workspace]);
  useEffect(() => {
    if (step === "Prepare") setPreparationStarted(true);
  }, [step]);
  useEffect(() => {
    if (progress === "Prepared") setPreparedCount(5887);
  }, [progress]);
  useEffect(() => {
    if (!preparationStarted || progress !== "Preparing") return;
    const snapshotByStep: Partial<Record<Step, number>> = {
      Prepare: 3901,
      Delivery: 4388,
      Location: 4894,
      Payments: 5396,
      Review: 5887,
    };
    const next = snapshotByStep[step];
    if (!next || next <= preparedCount) return;
    setPreparedCount(next);
    if (next >= 5887) setProgress("Prepared");
  }, [preparedCount, preparationStarted, progress, step]);
  useEffect(() => {
    const dialog = helpDialogRef.current;
    if (!dialog) return;
    if (help && !dialog.open) {
      dialog.showModal();
      requestAnimationFrame(() =>
        dialog.querySelector<HTMLElement>("[data-autofocus]")?.focus(),
      );
    }
  }, [help]);
  useEffect(() => {
    const dialog = mobileNavDialogRef.current;
    if (!dialog) return;
    if (mobileNav && !dialog.open) {
      dialog.showModal();
      requestAnimationFrame(() =>
        dialog.querySelector<HTMLElement>("nav button:not([aria-disabled='true'])")?.focus(),
      );
    }
  }, [mobileNav]);
  const go = (s: Step) => setStep(s);
  const canReceiveNewOrders =
    setup.onlinePaymentEnabled ||
    (setup.deliveryEnabled && setup.cashOnDeliveryEnabled);
  const playOrderChime = () => {
    if (
      !notificationPreferences.newOrders ||
      !notificationPreferences.sound ||
      typeof AudioContext === "undefined"
    ) return;
    const context = new AudioContext();
    const oscillator = context.createOscillator();
    const gain = context.createGain();
    oscillator.type = "sine";
    oscillator.frequency.setValueAtTime(740, context.currentTime);
    oscillator.frequency.exponentialRampToValueAtTime(980, context.currentTime + 0.11);
    gain.gain.setValueAtTime(0.0001, context.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.12, context.currentTime + 0.015);
    gain.gain.exponentialRampToValueAtTime(0.0001, context.currentTime + 0.15);
    oscillator.connect(gain);
    gain.connect(context.destination);
    oscillator.start();
    oscillator.stop(context.currentTime + 0.16);
    oscillator.onended = () => void context.close();
  };
  const previewOrderAlert = () => {
    if (!canReceiveNewOrders) return;
    if (notificationPreferences.newOrders) setOrderNotification(true);
    playOrderChime();
  };
  const focusWorkspace = variant === 2 && !workspace;
  const notificationOrderId = "1048";
  const storeModeOptions = (Object.keys(modeCopy) as Array<keyof typeof modeCopy>).map(
    (label) => ({
      value: label,
      label,
      description: orderingModeDescription(label, setup),
    }),
  );
  const renderNav = (activeLayoutId: string) => (
    <>
      <div className="nav-store">
        <span className="store-initial">N</span>
        <div>
          <strong>{setup.name}</strong>
          <small>Indiranagar</small>
        </div>
      </div>
      <LayoutGroup id={activeLayoutId}>
      <nav aria-label="Operator navigation">
        {navItems.map(([p, icon]) => (
          <button
            key={p}
            aria-current={workspace && page === p ? "page" : undefined}
            aria-disabled={focusWorkspace || undefined}
            onClick={() => {
              if (focusWorkspace) return;
              if (mobileNav) mobileNavNavigatedRef.current = true;
              setWorkspace(true);
              setPage(p);
              setMobileNav(false);
            }}
          >
            {workspace && page === p && (
              <motion.span
                className="nav-active-indicator"
                layoutId="active-page"
                transition={
                  reduceMotion
                    ? { duration: 0 }
                    : { type: "spring", stiffness: 520, damping: 42, mass: 0.72 }
                }
              />
            )}
            <Icon name={icon} />
            <span className="nav-label">{p}</span>
            {p === "Catalog" && <small>{6276 - ready}</small>}
          </button>
        ))}
      </nav>
      </LayoutGroup>
      <div className="nav-bottom">
        <Badge tone={focusWorkspace ? "neutral" : "positive"}>
          {focusWorkspace ? "Setup in progress" : "Live store"}
        </Badge>
        <small>{setup.name}</small>
      </div>
    </>
  );
  return (
    <MotionConfig reducedMotion="user">
    <div
      className={`prototype variant-${variant} ${workspace ? "is-workspace" : "is-onboarding"}`}
    >
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="topbar">
        <Brand />
        <div className="topbar-right">
          {workspace ? (
            <>
              <StoreModeControl
                value={mode}
                onValueChange={(next) => setMode(next as keyof typeof modeCopy)}
                options={storeModeOptions}
              />
              <button
                ref={mobileMenuButtonRef}
                className="mobile-menu"
                aria-label={mobileNav ? "Close navigation" : "Open navigation"}
                aria-expanded={mobileNav}
                aria-controls="mobile-operator-navigation"
                onClick={() => setMobileNav((value) => !value)}
              >
                <Icon name="menu" />
              </button>
            </>
          ) : (
            <span className="not-live">
              {step === "Live" ? "Live" : "Not live yet"}
            </span>
          )}
          <button
            ref={helpButtonRef}
            className="help"
            aria-expanded={help}
            aria-controls="prototype-help-dialog"
            onClick={() => setHelp((value) => !value)}
          >
            Help
          </button>
          <span className="avatar">NS</span>
        </div>
      </header>
      <dialog
        ref={helpDialogRef}
        id="prototype-help-dialog"
        className="help-dialog"
        aria-labelledby="prototype-help-title"
        onCancel={(event) => {
          event.preventDefault();
          setHelp(false);
        }}
        onClick={(event) => {
          if (event.target === event.currentTarget) setHelp(false);
        }}
      >
        <AnimatePresence
          initial={false}
          onExitComplete={() => {
            const dialog = helpDialogRef.current;
            if (!help && dialog?.open) {
              dialog.close();
              helpButtonRef.current?.focus({ preventScroll: true });
            }
          }}
        >
          {help && (
            <motion.div
              className="help-panel"
              initial={{ opacity: 0, y: -8, scale: 0.985 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: -6, scale: 0.99 }}
              transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
            >
              <strong id="prototype-help-title">Explore the prototype</strong>
              <p>
                Use the bottom toolbar to compare layouts and load sample states.
                Start at Welcome for the complete journey.
              </p>
              <p>All integrations are mocked. Reloading resets local state.</p>
              <button data-autofocus onClick={() => setHelp(false)}>
                Close help
              </button>
            </motion.div>
          )}
        </AnimatePresence>
      </dialog>
      <AnimatePresence initial={false}>
        {workspace && orderNotification && (
          <OrderNotification
            orderId={notificationOrderId}
            automaticallyAccepted={setup.acceptance === "auto"}
            onView={() => {
              setOrderNotification(false);
              setPage("Orders");
              setOrderNavigationRequest((request) => request + 1);
            }}
            onDismiss={() => setOrderNotification(false)}
          />
        )}
      </AnimatePresence>
      <div className="app-layout">
        {(workspace || focusWorkspace) && (
          <aside className={`sidebar ${focusWorkspace ? "context-sidebar" : ""}`}>
            {renderNav("workspace-nav-active-desktop")}
          </aside>
        )}
        <main
          id="main"
          data-step={workspace ? undefined : step.toLowerCase()}
          className={
            workspace
              ? "workspace-main"
              : `onboarding-main viewport-fit-shell ${["Location", "Review", "Preview"].includes(step) ? "wide" : ""}`
          }
        >
          {workspace ? (
            <div className="workspace-page-transition">
              <Workspace
                page={page}
                navigate={setPage}
                setup={setup}
                setSetup={setSetup}
                ready={ready}
                resolve={() => setReady(6185)}
                mode={mode}
                scenario={scenario}
                notificationPreferences={notificationPreferences}
                setNotificationPreferences={setNotificationPreferences}
                previewOrderNotification={previewOrderAlert}
                openOrderId={notificationOrderId}
                openOrderRequest={orderNavigationRequest}
              />
            </div>
          ) : (
            <>
              {focusWorkspace && (
                <div className="focus-context">
                  <span>Overview</span>
                  <p>Complete your store setup to begin accepting orders.</p>
                </div>
              )}
              <div className="setup-layout">
                <aside className="setup-chrome" aria-label="Setup progress and navigation">
                  <button
                    className="back-link"
                    onClick={() =>
                      go(steps[Math.max(0, steps.indexOf(step) - 1)])
                    }
                    disabled={step === "Welcome"}
                  >
                    <Icon name="back" size={16} /> Back
                  </button>
                  <SetupProgressRail
                    current={families[step]}
                    labels={[
                      "Store",
                      "Products",
                      "Fulfilment",
                      "Payments",
                      "Review",
                      "Go live",
                    ]}
                  />
                </aside>
                <div className="setup-body">
                <div className="setup-task">
                  <Onboarding
                    step={step}
                    go={go}
                    setup={setup}
                    setSetup={setSetup}
                    ready={ready}
                    resolve={() => setReady(6185)}
                    progress={progress}
                    preparedCount={preparedCount}
                    setProgress={setProgress}
                    publish={() =>
                      step === "Live" ? setWorkspace(true) : go("Live")
                    }
                  />
                </div>
                {variant === 1 &&
                  !["Location", "Payments", "Preview", "Review", "Business", "Publish", "Live"].includes(step) && (
                    <aside className="live-context">
                      <small>YOUR CUSTOMER STORE</small>
                      <h2>From your shelf to their screen.</h2>
                      {step === "Prepare" ? (
                        <Preparation state={progress} preparedCount={preparedCount} announce={false} />
                      ) : (
                        <Storefront name={setup.name} compact />
                      )}
                      <p className="muted small">
                        Customer preview. Products become visible only after
                        publication.
                      </p>
                    </aside>
                  )}
                </div>
              </div>
            </>
          )}
        </main>
      </div>
      <footer className={`prototype-toolbar ${prototypeOpen ? "is-open" : ""}`} aria-label="Prototype controls">
        <button
          className="prototype-collapse"
          aria-expanded={prototypeOpen}
          onClick={() => setPrototypeOpen((value) => !value)}
        >
          Prototype · {["A", "B", "C"][variant]}
          <motion.span
            animate={{ rotate: prototypeOpen ? 180 : 0 }}
            transition={{ duration: reduceMotion ? 0 : 0.16 }}
          >
            <Icon name="down" size={14} />
          </motion.span>
        </button>
        <div className="prototype-expanded">
        <span className="prototype-label">Prototype</span>
        <div className="variant-switch">
          <button
            aria-label="Previous variant"
            onClick={() => changeVariant(variant - 1)}
          >
            <Icon name="back" size={16} />
          </button>
          <strong>
            {["A", "B", "C"][variant]} · {variants[variant]}
          </strong>
          <button
            aria-label="Next variant"
            onClick={() => changeVariant(variant + 1)}
          >
            <Icon name="arrow" size={16} />
          </button>
        </div>
        <div>
          <AnimatedSelect
            ariaLabel="Demo screen"
            variant="toolbar"
            value={workspace ? "Workspace" : step}
            onValueChange={(next) => {
              if (next === "Workspace") {
                setWorkspace(true);
              } else {
                setWorkspace(false);
                go(next as Step);
              }
            }}
            options={[...steps, "Workspace"].map((label) => ({ value: label, label }))}
          />
        </div>
        {workspace ? (
          <AnimatedSelect
            ariaLabel="Demo state"
            variant="toolbar"
            value={scenario}
            onValueChange={(next) => {
              const demoState = next as DemoState;
              setScenario(demoState);
              if (demoState === "New order") previewOrderAlert();
            }}
            options={[
              "Normal",
              "New order",
              "Loading",
              "Empty",
              "Error",
              "Unavailable line",
              "Rider progress",
            ].map((label) => ({ value: label, label }))}
          />
        ) : (
          <AnimatedSelect
            ariaLabel="Preparation snapshot"
            variant="toolbar"
            value={progress}
            onValueChange={(next) => setProgress(next as PreparationState)}
            options={["Preparing", "Prepared", "Interrupted"].map((label) => ({
              value: label,
              label,
            }))}
          />
        )}
        <button aria-label="Reset prototype" onClick={() => location.reload()}>
          Reset
        </button>
        </div>
      </footer>
      <dialog
        ref={mobileNavDialogRef}
        id="mobile-operator-navigation"
        className="mobile-nav-dialog"
        aria-label="Operator navigation"
        onCancel={(event) => {
          event.preventDefault();
          setMobileNav(false);
        }}
        onClick={(event) => {
          if (event.target === event.currentTarget) setMobileNav(false);
        }}
      >
        <AnimatePresence
          initial={false}
          onExitComplete={() => {
            const dialog = mobileNavDialogRef.current;
            if (!mobileNav && dialog?.open) {
              dialog.close();
              if (mobileNavNavigatedRef.current) {
                mobileNavNavigatedRef.current = false;
                requestAnimationFrame(() =>
                  document
                    .querySelector<HTMLHeadingElement>("main h1")
                    ?.focus({ preventScroll: true }),
                );
              } else {
                mobileMenuButtonRef.current?.focus({ preventScroll: true });
              }
            }
          }}
        >
          {mobileNav && (
            <motion.div
              className="mobile-nav-sheet"
              initial={{ x: -28, opacity: 0 }}
              animate={{ x: 0, opacity: 1 }}
              exit={{ x: -24, opacity: 0 }}
              transition={{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }}
            >
              {renderNav("workspace-nav-active-mobile")}
              <button className="mobile-nav-close" onClick={() => setMobileNav(false)}>
                <Icon name="close" /> Close navigation
              </button>
            </motion.div>
          )}
        </AnimatePresence>
      </dialog>
    </div>
    </MotionConfig>
  );
}
