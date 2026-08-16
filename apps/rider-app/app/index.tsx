import { logoutZapnaSession, type ZapnaApiClient } from "@zapna/api-client-ts";
import * as ExpoCrypto from "expo-crypto";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Linking,
  Platform,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";

import {
  bootstrapRiderAppRuntime,
  disposeRiderAppLifecycleHandlers,
  registerRiderLoginCompletionPolicyCheck,
  type RiderAppRuntime,
} from "../src/api-client";
import {
  clearRiderPhoneCodeFlow,
  resendRiderPhoneCode,
  startRiderPhoneCode,
  verifyRiderPhoneCode,
} from "../src/auth/rider-phone-code";
import {
  restoreRiderSession,
  type RiderSession,
} from "../src/auth/rider-session-bootstrap";
import {
  applyRiderAction,
  deliveryAddressLabel,
  listRiderTasks,
  type RiderAction,
  type RiderFailureReason,
  type RiderTask,
} from "../src/fulfilment/rider-workflow";
import { createExpoSecureAuthStorage } from "../src/security/secure-auth-storage";

registerRiderLoginCompletionPolicyCheck();

type Screen = "booting" | "phone" | "code" | "tasks";

export default function RiderAppRoot() {
  const [screen, setScreen] = useState<Screen>("booting");
  const [runtime, setRuntime] = useState<RiderAppRuntime | null>(null);
  const [session, setSession] = useState<RiderSession | null>(null);
  const [tasks, setTasks] = useState<readonly RiderTask[]>([]);
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const actionKeys = useRef(new Map<string, string>());

  const refreshTasks = useCallback(async (client: ZapnaApiClient) => {
    setMessage(null);
    try {
      setTasks(await listRiderTasks(client));
    } catch {
      setMessage("Deliveries could not be loaded. Check the connection and retry.");
    }
  }, []);

  useEffect(() => {
    let active = true;
    void (async () => {
      try {
        const nextRuntime = await bootstrapRiderAppRuntime();
        if (!active) return;
        if (nextRuntime === null) {
          setMessage("This build is missing its mobile runtime configuration.");
          setScreen("phone");
          return;
        }
        setRuntime(nextRuntime);
        const storage = await createExpoSecureAuthStorage({
          surface: "rider-app",
        });
        const [token, proof] = await Promise.all([
          storage.getKratosNativeSessionToken(),
          storage.getZapnaDeviceBindingProof(),
        ]);
        if (!active) return;
        if (token && proof) {
          const restored = await restoreRiderSession({
            client: nextRuntime.client,
            deviceBindingProof: proof,
          });
          if (!active) return;
          if (restored) {
            setSession(restored);
            setScreen("tasks");
            await refreshTasks(nextRuntime.client);
            return;
          }
          await storage.clearAuthSession();
        } else if (token || proof) {
          await storage.clearAuthSession();
        }
        if (active) setScreen("phone");
      } catch {
        if (active) {
          setMessage("Rider sign-in is unavailable. Check the connection and retry.");
          setScreen("phone");
        }
      }
    })();
    return () => {
      active = false;
      disposeRiderAppLifecycleHandlers();
    };
  }, [refreshTasks]);

  const requestCode = useCallback(async () => {
    if (!/^[6-9]\d{9}$/.test(phone)) {
      setMessage("Enter a valid 10-digit Indian mobile number.");
      return;
    }
    setBusy(true);
    setMessage(null);
    try {
      await startRiderPhoneCode(`+91${phone}`);
      setCode("");
      setScreen("code");
    } catch {
      setMessage("Verification is unavailable. Try again.");
    } finally {
      setBusy(false);
    }
  }, [phone]);

  const verifyCode = useCallback(async () => {
    if (!/^\d{6}$/.test(code) || runtime === null) {
      setMessage("Enter the 6-digit verification code.");
      return;
    }
    setBusy(true);
    setMessage(null);
    const result = await verifyRiderPhoneCode(code);
    if (result.status === "error") {
      setMessage(result.message);
      setBusy(false);
      return;
    }
    try {
      await runtime.onLoginComplete();
      setSession(result.session);
      setScreen("tasks");
      await refreshTasks(runtime.client);
    } finally {
      setBusy(false);
    }
  }, [code, refreshTasks, runtime]);

  const resendCode = useCallback(async () => {
    setBusy(true);
    setMessage(null);
    try {
      await resendRiderPhoneCode(`+91${phone}`);
      setCode("");
      setMessage("A new verification code was sent.");
    } catch {
      setMessage("A new code could not be sent. Try again.");
    } finally {
      setBusy(false);
    }
  }, [phone]);

  const runAction = useCallback(
    async (
      task: RiderTask,
      action: RiderAction,
      failureReason?: RiderFailureReason,
    ) => {
      if (runtime === null) return;
      const fingerprint = `${task.order_id}:${action}:${failureReason ?? "-"}`;
      let idempotencyKey = actionKeys.current.get(fingerprint);
      if (!idempotencyKey) {
        idempotencyKey = secureUUID();
        actionKeys.current.set(fingerprint, idempotencyKey);
      }
      setBusy(true);
      setMessage(null);
      try {
        await applyRiderAction(runtime.client, {
          orderId: task.order_id,
          action,
          idempotencyKey,
          ...(action === "cod_collected"
            ? { codPaise: task.cod_due_paise }
            : {}),
          ...(failureReason ? { failureReason } : {}),
        });
        actionKeys.current.delete(fingerprint);
        await refreshTasks(runtime.client);
      } catch {
        setMessage(
          "That delivery update was not accepted. Refresh before retrying.",
        );
      } finally {
        setBusy(false);
      }
    },
    [refreshTasks, runtime],
  );

  const openNavigation = useCallback(async (task: RiderTask) => {
    const address = deliveryAddressLabel(task.address_snapshot);
    if (!address) {
      setMessage("The delivery address is not available before pickup.");
      return;
    }
    const url = `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(address)}`;
    try {
      await Linking.openURL(url);
    } catch {
      setMessage("Google Maps could not be opened on this device.");
    }
  }, []);

  const refresh = useCallback(async () => {
    if (runtime === null) return;
    setRefreshing(true);
    try {
      await refreshTasks(runtime.client);
    } finally {
      setRefreshing(false);
    }
  }, [refreshTasks, runtime]);

  const signOut = useCallback(async () => {
    if (runtime === null) return;
    setBusy(true);
    try {
      const storage = await createExpoSecureAuthStorage({
        surface: "rider-app",
      });
      await logoutZapnaSession(
        runtime.client,
        secureUUID(),
        storage.clearAuthSession,
      );
    } catch {
      setMessage("Sign out could not be completed. Try again.");
      setBusy(false);
      return;
    }
    clearRiderPhoneCodeFlow();
    setSession(null);
    setTasks([]);
    setCode("");
    setPhone("");
    setScreen("phone");
    setBusy(false);
  }, [runtime]);

  if (screen === "booting") return <LoadingScreen />;
  if (screen === "phone" || screen === "code") {
    return (
      <SignInScreen
        busy={busy}
        code={code}
        message={message}
        phone={phone}
        screen={screen}
        onBack={() => {
          clearRiderPhoneCodeFlow();
          setCode("");
          setMessage(null);
          setScreen("phone");
        }}
        onChangeCode={(value) => setCode(digits(value, 6))}
        onChangePhone={(value) => setPhone(digits(value, 10))}
        onRequestCode={requestCode}
        onResend={resendCode}
        onVerify={verifyCode}
      />
    );
  }
  return (
    <TaskScreen
      busy={busy}
      message={message}
      refreshing={refreshing}
      session={session}
      tasks={tasks}
      onAction={runAction}
      onNavigate={openNavigation}
      onRefresh={refresh}
      onSignOut={signOut}
    />
  );
}

function LoadingScreen() {
  return (
    <SafeAreaView style={styles.loading}>
      <Text style={styles.mark}>Z</Text>
      <Text style={styles.loadingTitle}>Zapna Rider</Text>
      <ActivityIndicator color="#FFFFFF" />
      <Text style={styles.loadingHint}>Checking secure session…</Text>
    </SafeAreaView>
  );
}

function SignInScreen(props: Readonly<{
  busy: boolean;
  code: string;
  message: string | null;
  phone: string;
  screen: "phone" | "code";
  onBack(): void;
  onChangeCode(value: string): void;
  onChangePhone(value: string): void;
  onRequestCode(): void;
  onResend(): void;
  onVerify(): void;
}>) {
  const isCode = props.screen === "code";
  return (
    <SafeAreaView style={styles.page}>
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : undefined}
        style={styles.flex}
      >
        <View style={styles.hero}>
          <Text style={styles.heroMark}>Z</Text>
          <Text style={styles.eyebrow}>ZAPNA RIDER</Text>
          <Text style={styles.heroTitle}>
            {isCode ? "Confirm your code" : "Start your delivery shift"}
          </Text>
          <Text style={styles.heroCopy}>
            {isCode
              ? `Enter the code sent to +91 ${props.phone}.`
              : "Use the mobile number assigned by your supermarket owner."}
          </Text>
        </View>
        <View style={styles.sheet}>
          {isCode ? (
            <>
              <Text style={styles.label}>Verification code</Text>
              <TextInput
                accessibilityLabel="Rider verification code"
                testID="golden-rider-otp-input"
                autoComplete="sms-otp"
                editable={!props.busy}
                keyboardType="number-pad"
                maxLength={6}
                onChangeText={props.onChangeCode}
                style={styles.codeInput}
                textContentType="oneTimeCode"
                value={props.code}
              />
              <PrimaryButton
                disabled={props.busy || props.code.length !== 6}
                label={props.busy ? "Verifying…" : "Verify and continue"}
                onPress={props.onVerify}
                testID="golden-rider-verify"
              />
              <View style={styles.inlineActions}>
                <TextButton label="Edit number" onPress={props.onBack} />
                <TextButton label="Resend code" onPress={props.onResend} />
              </View>
            </>
          ) : (
            <>
              <Text style={styles.label}>Mobile number</Text>
              <View style={styles.phoneRow}>
                <Text style={styles.countryCode}>+91</Text>
                <TextInput
                  accessibilityLabel="Rider mobile number"
                  testID="golden-rider-phone-input"
                  autoComplete="tel"
                  editable={!props.busy}
                  keyboardType="phone-pad"
                  maxLength={10}
                  onChangeText={props.onChangePhone}
                  placeholder="98765 43210"
                  placeholderTextColor="#8C879B"
                  style={styles.phoneInput}
                  textContentType="telephoneNumber"
                  value={props.phone}
                />
              </View>
              <PrimaryButton
                disabled={props.busy || props.phone.length !== 10}
                label={props.busy ? "Sending…" : "Send verification code"}
                onPress={props.onRequestCode}
                testID="golden-rider-send-code"
              />
            </>
          )}
          {props.message ? (
            <Text accessibilityLiveRegion="polite" style={styles.message}>
              {props.message}
            </Text>
          ) : null}
          <Text style={styles.privacyCopy}>
            Only staff identities provisioned for this pilot outlet can sign in.
          </Text>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

function TaskScreen(props: Readonly<{
  busy: boolean;
  message: string | null;
  refreshing: boolean;
  session: RiderSession | null;
  tasks: readonly RiderTask[];
  onAction(
    task: RiderTask,
    action: RiderAction,
    failureReason?: RiderFailureReason,
  ): void;
  onNavigate(task: RiderTask): void;
  onRefresh(): void;
  onSignOut(): void;
}>) {
  return (
    <SafeAreaView style={styles.taskPage} testID="golden-rider-workspace">
      <View style={styles.taskHeader}>
        <View>
          <Text style={styles.taskEyebrow}>RIDER WORKSPACE</Text>
          <Text style={styles.taskTitle}>Deliveries</Text>
        </View>
        <TextButton label="Sign out" onPress={props.onSignOut} />
      </View>
      {props.session ? (
        <View style={styles.sessionBadge}>
          <View style={styles.onlineDot} />
          <Text style={styles.sessionText}>Secure rider session active</Text>
        </View>
      ) : null}
      {props.message ? (
        <View style={styles.errorBanner}>
          <Text style={styles.errorText}>{props.message}</Text>
          <TextButton label="Retry" onPress={props.onRefresh} />
        </View>
      ) : null}
      <ScrollView
        contentContainerStyle={styles.taskList}
        refreshControl={
          <RefreshControl
            refreshing={props.refreshing}
            onRefresh={props.onRefresh}
            tintColor="#165C4A"
          />
        }
      >
        {props.tasks.length === 0 ? (
          <View style={styles.emptyCard}>
            <Text style={styles.emptyIcon}>✓</Text>
            <Text style={styles.emptyTitle}>No packed orders waiting</Text>
            <Text style={styles.emptyCopy}>
              Pull to refresh. Packed orders will enter this pool.
            </Text>
          </View>
        ) : (
          props.tasks.map((task) => (
            <DeliveryCard
              busy={props.busy}
              key={task.order_id}
              onAction={props.onAction}
              onNavigate={props.onNavigate}
              task={task}
            />
          ))
        )}
      </ScrollView>
      {props.busy ? (
        <View style={styles.busyOverlay}>
          <ActivityIndicator color="#FFFFFF" />
          <Text style={styles.busyText}>Saving server state…</Text>
        </View>
      ) : null}
    </SafeAreaView>
  );
}

function DeliveryCard(props: Readonly<{
  busy: boolean;
  task: RiderTask;
  onAction(
    task: RiderTask,
    action: RiderAction,
    failureReason?: RiderFailureReason,
  ): void;
  onNavigate(task: RiderTask): void;
}>) {
  const [failureOpen, setFailureOpen] = useState(false);
  const state = props.task.delivery_task_state;
  const address = deliveryAddressLabel(props.task.address_snapshot);
  return (
    <View style={styles.taskCard} testID={`golden-rider-task-${props.task.order_id}`}>
      <View style={styles.cardTop}>
        <View>
          <Text style={styles.orderNumber}>{props.task.order_number}</Text>
          <Text style={styles.orderMeta}>
            COD ₹{(props.task.cod_due_paise / 100).toFixed(2)}
          </Text>
        </View>
        <View style={styles.statePill}>
          <Text style={styles.statePillText}>
            {(state ?? "waiting").replaceAll("_", " ")}
          </Text>
        </View>
      </View>
      {address ? (
        <View style={styles.addressBox}>
          <Text style={styles.addressLabel}>DELIVERY ADDRESS</Text>
          <Text style={styles.addressText}>{address}</Text>
          <SecondaryButton
            disabled={props.busy}
            label="Open in Google Maps"
            onPress={() => props.onNavigate(props.task)}
          />
        </View>
      ) : null}
      <View style={styles.actionStack}>
        {state === "available" ? (
          <PrimaryButton
            disabled={props.busy}
            label="Claim delivery"
            onPress={() => props.onAction(props.task, "rider_claim")}
            testID={`golden-rider-claim-${props.task.order_id}`}
          />
        ) : null}
        {state === "claimed" ? (
          <PrimaryButton
            disabled={props.busy}
            label="Picked up from store"
            onPress={() => props.onAction(props.task, "rider_pickup")}
            testID={`golden-rider-pickup-${props.task.order_id}`}
          />
        ) : null}
        {state === "picked_up" ? (
          <PrimaryButton
            disabled={props.busy}
            label="Start delivery"
            onPress={() => props.onAction(props.task, "out_for_delivery")}
            testID={`golden-rider-start-${props.task.order_id}`}
          />
        ) : null}
        {state === "out_for_delivery" &&
        props.task.cod_collected_paise !== props.task.cod_due_paise ? (
          <PrimaryButton
            disabled={props.busy}
            label={`Collect COD ₹${(props.task.cod_due_paise / 100).toFixed(2)}`}
            onPress={() => props.onAction(props.task, "cod_collected")}
            testID={`golden-rider-cod-${props.task.order_id}`}
          />
        ) : null}
        {state === "out_for_delivery" &&
        props.task.cod_collected_paise === props.task.cod_due_paise ? (
          <PrimaryButton
            disabled={props.busy}
            label="Mark delivered"
            onPress={() => props.onAction(props.task, "delivered")}
            testID={`golden-rider-delivered-${props.task.order_id}`}
          />
        ) : null}
        {state === "out_for_delivery" ? (
          <TextButton
            label={failureOpen ? "Hide delivery issues" : "Report delivery issue"}
            onPress={() => setFailureOpen((open) => !open)}
          />
        ) : null}
        {failureOpen && state === "out_for_delivery" ? (
          <View style={styles.failureBox}>
            <SecondaryButton
              disabled={props.busy}
              label="Customer unavailable"
              onPress={() =>
                props.onAction(
                  props.task,
                  "delivery_failed",
                  "customer_unavailable",
                )
              }
            />
            <SecondaryButton
              disabled={props.busy}
              label="Address unreachable"
              onPress={() =>
                props.onAction(
                  props.task,
                  "delivery_failed",
                  "address_unreachable",
                )
              }
            />
            <SecondaryButton
              disabled={props.busy}
              label="Customer refused"
              onPress={() =>
                props.onAction(
                  props.task,
                  "delivery_failed",
                  "customer_refused",
                )
              }
            />
          </View>
        ) : null}
      </View>
    </View>
  );
}

function PrimaryButton(props: Readonly<{
  disabled?: boolean;
  label: string;
  onPress(): void;
  testID?: string;
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      disabled={props.disabled}
      onPress={props.onPress}
      testID={props.testID}
      style={({ pressed }) => [
        styles.primaryButton,
        pressed && styles.pressed,
        props.disabled && styles.disabled,
      ]}
    >
      <Text style={styles.primaryButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function SecondaryButton(props: Readonly<{
  disabled?: boolean;
  label: string;
  onPress(): void;
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      disabled={props.disabled}
      onPress={props.onPress}
      style={styles.secondaryButton}
    >
      <Text style={styles.secondaryButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function TextButton(props: Readonly<{ label: string; onPress(): void }>) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={props.onPress}
      style={styles.textButton}
    >
      <Text style={styles.textButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function digits(value: string, length: number): string {
  return value.replace(/\D/g, "").slice(0, length);
}

function secureUUID(): string {
  const bytes = ExpoCrypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  page: { backgroundColor: "#F4F2ED", flex: 1 },
  loading: {
    alignItems: "center",
    backgroundColor: "#153E35",
    flex: 1,
    gap: 14,
    justifyContent: "center",
  },
  mark: {
    backgroundColor: "#E9FF7A",
    borderRadius: 28,
    color: "#153E35",
    fontSize: 30,
    fontWeight: "900",
    overflow: "hidden",
    paddingHorizontal: 18,
    paddingVertical: 10,
  },
  loadingTitle: { color: "#FFFFFF", fontSize: 28, fontWeight: "800" },
  loadingHint: { color: "#B9CDC7", fontSize: 14 },
  hero: {
    backgroundColor: "#153E35",
    gap: 10,
    paddingHorizontal: 24,
    paddingBottom: 42,
    paddingTop: 34,
  },
  heroMark: {
    alignSelf: "flex-start",
    backgroundColor: "#E9FF7A",
    borderRadius: 20,
    color: "#153E35",
    fontSize: 22,
    fontWeight: "900",
    overflow: "hidden",
    paddingHorizontal: 13,
    paddingVertical: 7,
  },
  eyebrow: {
    color: "#E9FF7A",
    fontSize: 12,
    fontWeight: "800",
    letterSpacing: 1.5,
  },
  heroTitle: { color: "#FFFFFF", fontSize: 30, fontWeight: "800" },
  heroCopy: { color: "#C8D9D4", fontSize: 16, lineHeight: 23 },
  sheet: {
    backgroundColor: "#FFFFFF",
    borderRadius: 24,
    gap: 16,
    marginHorizontal: 18,
    marginTop: -22,
    padding: 22,
  },
  label: { color: "#302D38", fontSize: 13, fontWeight: "700" },
  phoneRow: { flexDirection: "row", gap: 10 },
  countryCode: {
    backgroundColor: "#F1F0EB",
    borderRadius: 12,
    color: "#302D38",
    fontSize: 17,
    fontWeight: "700",
    paddingHorizontal: 16,
    paddingVertical: 15,
  },
  phoneInput: {
    backgroundColor: "#F1F0EB",
    borderRadius: 12,
    color: "#17151C",
    flex: 1,
    fontSize: 18,
    paddingHorizontal: 16,
  },
  codeInput: {
    backgroundColor: "#F1F0EB",
    borderRadius: 12,
    color: "#17151C",
    fontSize: 28,
    fontWeight: "800",
    letterSpacing: 10,
    paddingHorizontal: 18,
    paddingVertical: 14,
    textAlign: "center",
  },
  primaryButton: {
    alignItems: "center",
    backgroundColor: "#176B55",
    borderRadius: 13,
    paddingHorizontal: 18,
    paddingVertical: 15,
  },
  primaryButtonText: { color: "#FFFFFF", fontSize: 15, fontWeight: "800" },
  secondaryButton: {
    alignItems: "center",
    borderColor: "#176B55",
    borderRadius: 12,
    borderWidth: 1,
    paddingHorizontal: 14,
    paddingVertical: 12,
  },
  secondaryButtonText: { color: "#176B55", fontSize: 14, fontWeight: "700" },
  pressed: { opacity: 0.82 },
  disabled: { opacity: 0.45 },
  inlineActions: { flexDirection: "row", justifyContent: "space-between" },
  textButton: { paddingHorizontal: 6, paddingVertical: 9 },
  textButtonText: { color: "#176B55", fontSize: 14, fontWeight: "700" },
  message: { color: "#A43737", fontSize: 14, lineHeight: 20 },
  privacyCopy: { color: "#747079", fontSize: 12, lineHeight: 18 },
  taskPage: { backgroundColor: "#F4F2ED", flex: 1 },
  taskHeader: {
    alignItems: "center",
    flexDirection: "row",
    justifyContent: "space-between",
    paddingHorizontal: 20,
    paddingTop: 16,
  },
  taskEyebrow: {
    color: "#176B55",
    fontSize: 11,
    fontWeight: "800",
    letterSpacing: 1.2,
  },
  taskTitle: { color: "#17151C", fontSize: 28, fontWeight: "800" },
  sessionBadge: {
    alignItems: "center",
    alignSelf: "flex-start",
    backgroundColor: "#E4F4EA",
    borderRadius: 20,
    flexDirection: "row",
    gap: 8,
    marginHorizontal: 20,
    marginTop: 12,
    paddingHorizontal: 12,
    paddingVertical: 8,
  },
  onlineDot: { backgroundColor: "#2B8B63", borderRadius: 5, height: 10, width: 10 },
  sessionText: { color: "#28634F", fontSize: 12, fontWeight: "700" },
  errorBanner: {
    backgroundColor: "#FFF0EC",
    borderRadius: 14,
    marginHorizontal: 20,
    marginTop: 12,
    padding: 14,
  },
  errorText: { color: "#8B302B", fontSize: 14, lineHeight: 20 },
  taskList: { gap: 14, padding: 20, paddingBottom: 80 },
  emptyCard: {
    alignItems: "center",
    backgroundColor: "#FFFFFF",
    borderRadius: 20,
    gap: 8,
    padding: 30,
  },
  emptyIcon: { color: "#176B55", fontSize: 34, fontWeight: "900" },
  emptyTitle: { color: "#17151C", fontSize: 19, fontWeight: "800" },
  emptyCopy: { color: "#747079", fontSize: 14, textAlign: "center" },
  taskCard: {
    backgroundColor: "#FFFFFF",
    borderRadius: 20,
    gap: 16,
    padding: 18,
  },
  cardTop: {
    alignItems: "flex-start",
    flexDirection: "row",
    justifyContent: "space-between",
  },
  orderNumber: { color: "#17151C", fontSize: 20, fontWeight: "800" },
  orderMeta: { color: "#747079", fontSize: 14, marginTop: 4 },
  statePill: {
    backgroundColor: "#E4F4EA",
    borderRadius: 16,
    paddingHorizontal: 10,
    paddingVertical: 7,
  },
  statePillText: {
    color: "#28634F",
    fontSize: 11,
    fontWeight: "800",
    textTransform: "capitalize",
  },
  addressBox: { backgroundColor: "#F4F7F5", borderRadius: 14, gap: 8, padding: 14 },
  addressLabel: {
    color: "#176B55",
    fontSize: 10,
    fontWeight: "800",
    letterSpacing: 1,
  },
  addressText: { color: "#302D38", fontSize: 15, lineHeight: 21 },
  actionStack: { gap: 10 },
  failureBox: { gap: 8 },
  busyOverlay: {
    alignItems: "center",
    backgroundColor: "#153E35E8",
    bottom: 18,
    borderRadius: 22,
    flexDirection: "row",
    gap: 10,
    left: 40,
    paddingHorizontal: 18,
    paddingVertical: 12,
    position: "absolute",
    right: 40,
  },
  busyText: { color: "#FFFFFF", fontSize: 13, fontWeight: "700" },
});
