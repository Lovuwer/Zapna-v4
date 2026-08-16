import { logoutZapnaSession, type ZapnaApiClient } from "@zapna/api-client-ts";
import * as ExpoCrypto from "expo-crypto";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  ActivityIndicator,
  KeyboardAvoidingView,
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
  bootstrapPickerAppRuntime,
  disposePickerAppLifecycleHandlers,
  registerPickerLoginCompletionPolicyCheck,
  type PickerAppRuntime,
} from "../src/api-client";
import {
  clearPickerPhoneCodeFlow,
  resendPickerPhoneCode,
  startPickerPhoneCode,
  verifyPickerPhoneCode,
} from "../src/auth/picker-phone-code";
import {
  restorePickerSession,
  type PickerSession,
} from "../src/auth/picker-session-bootstrap";
import {
  applyPickerAction,
  listPickerTasks,
  type PickerAction,
  type PickerTask,
} from "../src/fulfilment/picker-workflow";
import { createExpoSecureAuthStorage } from "../src/security/secure-auth-storage";

registerPickerLoginCompletionPolicyCheck();

type Screen = "booting" | "phone" | "code" | "tasks";

export default function PickerAppRoot() {
  const [screen, setScreen] = useState<Screen>("booting");
  const [runtime, setRuntime] = useState<PickerAppRuntime | null>(null);
  const [session, setSession] = useState<PickerSession | null>(null);
  const [tasks, setTasks] = useState<readonly PickerTask[]>([]);
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const actionKeys = useRef(new Map<string, string>());

  const refreshTasks = useCallback(async (client: ZapnaApiClient) => {
    setMessage(null);
    try {
      setTasks(await listPickerTasks(client));
    } catch {
      setMessage("Orders could not be loaded. Check the connection and retry.");
    }
  }, []);

  useEffect(() => {
    let active = true;
    void (async () => {
      try {
        const nextRuntime = await bootstrapPickerAppRuntime();
        if (!active) return;
        if (nextRuntime === null) {
          setMessage("This build is missing its mobile runtime configuration.");
          setScreen("phone");
          return;
        }
        setRuntime(nextRuntime);
        const storage = await createExpoSecureAuthStorage({
          surface: "picker-app",
        });
        const [token, proof] = await Promise.all([
          storage.getKratosNativeSessionToken(),
          storage.getZapnaDeviceBindingProof(),
        ]);
        if (!active) return;
        if (token && proof) {
          const restored = await restorePickerSession({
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
          setMessage("Picker sign-in is unavailable. Check the connection and retry.");
          setScreen("phone");
        }
      }
    })();
    return () => {
      active = false;
      disposePickerAppLifecycleHandlers();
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
      await startPickerPhoneCode(`+91${phone}`);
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
    const result = await verifyPickerPhoneCode(code);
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
      await resendPickerPhoneCode(`+91${phone}`);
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
      task: PickerTask,
      action: PickerAction,
      orderLineId?: string,
    ) => {
      if (runtime === null) return;
      const fingerprint = `${task.order_id}:${action}:${orderLineId ?? "-"}`;
      let idempotencyKey = actionKeys.current.get(fingerprint);
      if (!idempotencyKey) {
        idempotencyKey = secureUUID();
        actionKeys.current.set(fingerprint, idempotencyKey);
      }
      setBusy(true);
      setMessage(null);
      try {
        await applyPickerAction(runtime.client, {
          orderId: task.order_id,
          action,
          orderLineId,
          idempotencyKey,
        });
        actionKeys.current.delete(fingerprint);
        await refreshTasks(runtime.client);
      } catch {
        setMessage(
          "That order update was not accepted. Refresh the task before retrying.",
        );
      } finally {
        setBusy(false);
      }
    },
    [refreshTasks, runtime],
  );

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
        surface: "picker-app",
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
    clearPickerPhoneCodeFlow();
    setSession(null);
    setTasks([]);
    setCode("");
    setPhone("");
    setScreen("phone");
    setBusy(false);
  }, [runtime]);

  if (screen === "booting") {
    return <LoadingScreen />;
  }

  if (screen === "phone" || screen === "code") {
    return (
      <SignInScreen
        busy={busy}
        code={code}
        message={message}
        phone={phone}
        screen={screen}
        onBack={() => {
          clearPickerPhoneCodeFlow();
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
      onRefresh={refresh}
      onSignOut={signOut}
    />
  );
}

function LoadingScreen() {
  return (
    <SafeAreaView style={styles.loading}>
      <View style={styles.brandMark}>
        <Text style={styles.brandMarkText}>Z</Text>
      </View>
      <Text style={styles.loadingTitle}>Zapna Picker</Text>
      <ActivityIndicator color="#FFFFFF" style={styles.loadingSpinner} />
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
          <View style={styles.smallBrandMark}>
            <Text style={styles.smallBrandMarkText}>Z</Text>
          </View>
          <Text style={styles.eyebrow}>ZAPNA PICKER</Text>
          <Text style={styles.heroTitle}>
            {isCode ? "Confirm your code" : "Start your picking shift"}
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
                accessibilityLabel="Picker verification code"
                testID="golden-picker-otp-input"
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
                testID="golden-picker-verify"
              />
              <View style={styles.inlineActions}>
                <TextButton
                  disabled={props.busy}
                  label="Edit number"
                  onPress={props.onBack}
                />
                <TextButton
                  disabled={props.busy}
                  label="Resend code"
                  onPress={props.onResend}
                />
              </View>
            </>
          ) : (
            <>
              <Text style={styles.label}>Mobile number</Text>
              <View style={styles.phoneRow}>
                <View style={styles.countryCode}>
                  <Text style={styles.countryCodeText}>+91</Text>
                </View>
                <TextInput
                  accessibilityLabel="Picker mobile number"
                  testID="golden-picker-phone-input"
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
                testID="golden-picker-send-code"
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
  session: PickerSession | null;
  tasks: readonly PickerTask[];
  onAction(
    task: PickerTask,
    action: PickerAction,
    orderLineId?: string,
  ): void;
  onRefresh(): void;
  onSignOut(): void;
}>) {
  return (
    <SafeAreaView style={styles.taskPage} testID="golden-picker-workspace">
      <View style={styles.taskHeader}>
        <View>
          <Text style={styles.taskEyebrow}>PICKER WORKSPACE</Text>
          <Text style={styles.taskTitle}>Orders to pick</Text>
        </View>
        <Pressable
          accessibilityRole="button"
          disabled={props.busy}
          onPress={props.onSignOut}
          style={styles.signOutButton}
        >
          <Text style={styles.signOutText}>Sign out</Text>
        </Pressable>
      </View>
      {props.session ? (
        <View style={styles.sessionBadge}>
          <View style={styles.onlineDot} />
          <Text style={styles.sessionText}>Secure picker session active</Text>
        </View>
      ) : null}
      {props.message ? (
        <View style={styles.errorBanner}>
          <Text style={styles.errorText}>{props.message}</Text>
          <TextButton
            disabled={props.busy}
            label="Retry"
            onPress={props.onRefresh}
          />
        </View>
      ) : null}
      <ScrollView
        contentContainerStyle={styles.taskList}
        refreshControl={
          <RefreshControl
            refreshing={props.refreshing}
            onRefresh={props.onRefresh}
            tintColor="#5134B6"
          />
        }
      >
        {props.tasks.length === 0 ? (
          <View style={styles.emptyCard}>
            <Text style={styles.emptyIcon}>✓</Text>
            <Text style={styles.emptyTitle}>No orders waiting</Text>
            <Text style={styles.emptyCopy}>
              Pull to refresh. New admitted orders will appear here.
            </Text>
          </View>
        ) : (
          props.tasks.map((task) => (
            <TaskCard
              busy={props.busy}
              key={task.order_id}
              onAction={props.onAction}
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

function TaskCard(props: Readonly<{
  busy: boolean;
  task: PickerTask;
  onAction(
    task: PickerTask,
    action: PickerAction,
    orderLineId?: string,
  ): void;
}>) {
  const claimed = props.task.picker_task_state === "claimed";
  const terminalLines = props.task.lines.every(
    (line) => line.state === "picked" || line.state === "unavailable",
  );
  const hasPickedLine = props.task.lines.some((line) => line.state === "picked");
  return (
    <View style={styles.taskCard} testID={`golden-picker-task-${props.task.order_id}`}>
      <View style={styles.taskCardTop}>
        <View>
          <Text style={styles.orderNumber}>{props.task.order_number}</Text>
          <Text style={styles.orderMeta}>
            {props.task.lines.length} item
            {props.task.lines.length === 1 ? "" : "s"} · COD ₹
            {(props.task.cod_due_paise / 100).toFixed(2)}
          </Text>
        </View>
        <View style={styles.statePill}>
          <Text style={styles.statePillText}>
            {(props.task.picker_task_state ?? "waiting").replaceAll("_", " ")}
          </Text>
        </View>
      </View>
      {props.task.lines.map((line) => (
        <View key={line.order_line_id} style={styles.lineRow}>
          <View style={styles.quantityBox}>
            <Text style={styles.quantityText}>{line.quantity}×</Text>
          </View>
          <View style={styles.lineBody}>
            <Text style={styles.lineName}>{line.approved_name}</Text>
            <Text style={styles.linePrice}>
              ₹{(line.unit_price_paise / 100).toFixed(2)} each
            </Text>
            {line.state === "reserved" && claimed ? (
              <View style={styles.lineActions}>
                <SmallAction
                  disabled={props.busy}
                  label="Picked"
                  onPress={() =>
                    props.onAction(props.task, "line_picked", line.order_line_id)
                  }
                  testID={`golden-picker-line-picked-${line.order_line_id}`}
                  tone="positive"
                />
                <SmallAction
                  disabled={props.busy}
                  label="Unavailable"
                  onPress={() =>
                    props.onAction(
                      props.task,
                      "line_unavailable",
                      line.order_line_id,
                    )
                  }
                  tone="negative"
                />
              </View>
            ) : (
              <Text style={styles.lineState}>
                {line.state === "reserved" ? "Waiting to pick" : line.state}
              </Text>
            )}
          </View>
        </View>
      ))}
      {props.task.picker_task_state === "available" ? (
        <PrimaryButton
          disabled={props.busy}
          label="Claim this order"
          onPress={() => props.onAction(props.task, "picker_claim")}
          testID={`golden-picker-claim-${props.task.order_id}`}
        />
      ) : claimed && terminalLines && hasPickedLine ? (
        <PrimaryButton
          disabled={props.busy}
          label="Finish packing"
          onPress={() => props.onAction(props.task, "pack")}
          testID={`golden-picker-pack-${props.task.order_id}`}
        />
      ) : null}
    </View>
  );
}

function PrimaryButton(props: Readonly<{
  disabled: boolean;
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
        pressed && !props.disabled ? styles.pressed : null,
        props.disabled ? styles.disabled : null,
      ]}
    >
      <Text style={styles.primaryButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function TextButton(props: Readonly<{
  disabled: boolean;
  label: string;
  onPress(): void;
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      disabled={props.disabled}
      onPress={props.onPress}
      style={styles.textButton}
    >
      <Text style={styles.textButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function SmallAction(props: Readonly<{
  disabled: boolean;
  label: string;
  onPress(): void;
  testID?: string;
  tone: "positive" | "negative";
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      disabled={props.disabled}
      onPress={props.onPress}
      testID={props.testID}
      style={[
        styles.smallAction,
        props.tone === "positive"
          ? styles.smallActionPositive
          : styles.smallActionNegative,
        props.disabled ? styles.disabled : null,
      ]}
    >
      <Text
        style={
          props.tone === "positive"
            ? styles.smallActionPositiveText
            : styles.smallActionNegativeText
        }
      >
        {props.label}
      </Text>
    </Pressable>
  );
}

function digits(value: string, maximum: number): string {
  return value.replace(/\D/g, "").slice(0, maximum);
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
  page: { flex: 1, backgroundColor: "#21163D" },
  loading: {
    alignItems: "center",
    backgroundColor: "#21163D",
    flex: 1,
    justifyContent: "center",
  },
  brandMark: {
    alignItems: "center",
    backgroundColor: "#A4FFFD",
    borderRadius: 24,
    height: 72,
    justifyContent: "center",
    width: 72,
  },
  brandMarkText: { color: "#21163D", fontSize: 38, fontWeight: "900" },
  loadingTitle: {
    color: "#FFFFFF",
    fontSize: 25,
    fontWeight: "800",
    marginTop: 18,
  },
  loadingSpinner: { marginTop: 28 },
  loadingHint: { color: "#C8C1D8", fontSize: 14, marginTop: 14 },
  hero: { flex: 1, justifyContent: "flex-end", padding: 28 },
  smallBrandMark: {
    alignItems: "center",
    backgroundColor: "#A4FFFD",
    borderRadius: 14,
    height: 44,
    justifyContent: "center",
    marginBottom: 20,
    width: 44,
  },
  smallBrandMarkText: { color: "#21163D", fontSize: 24, fontWeight: "900" },
  eyebrow: {
    color: "#A4FFFD",
    fontSize: 12,
    fontWeight: "800",
    letterSpacing: 1.6,
  },
  heroTitle: {
    color: "#FFFFFF",
    fontSize: 34,
    fontWeight: "800",
    letterSpacing: -0.8,
    lineHeight: 40,
    marginTop: 10,
  },
  heroCopy: {
    color: "#D5D0E0",
    fontSize: 16,
    lineHeight: 23,
    marginTop: 12,
  },
  sheet: {
    backgroundColor: "#FFFFFF",
    borderTopLeftRadius: 28,
    borderTopRightRadius: 28,
    paddingBottom: 24,
    paddingHorizontal: 24,
    paddingTop: 28,
  },
  label: { color: "#302B3B", fontSize: 13, fontWeight: "700" },
  phoneRow: { flexDirection: "row", gap: 10, marginTop: 9 },
  countryCode: {
    alignItems: "center",
    backgroundColor: "#F3F1F7",
    borderRadius: 14,
    justifyContent: "center",
    width: 66,
  },
  countryCodeText: { color: "#302B3B", fontSize: 17, fontWeight: "700" },
  phoneInput: {
    backgroundColor: "#F3F1F7",
    borderRadius: 14,
    color: "#211F28",
    flex: 1,
    fontSize: 18,
    fontWeight: "600",
    height: 56,
    paddingHorizontal: 16,
  },
  codeInput: {
    backgroundColor: "#F3F1F7",
    borderRadius: 14,
    color: "#211F28",
    fontSize: 27,
    fontWeight: "800",
    height: 62,
    letterSpacing: 12,
    marginTop: 9,
    paddingHorizontal: 18,
    textAlign: "center",
  },
  primaryButton: {
    alignItems: "center",
    backgroundColor: "#5134B6",
    borderRadius: 14,
    justifyContent: "center",
    marginTop: 18,
    minHeight: 54,
    paddingHorizontal: 18,
  },
  primaryButtonText: { color: "#FFFFFF", fontSize: 16, fontWeight: "800" },
  pressed: { opacity: 0.84, transform: [{ scale: 0.99 }] },
  disabled: { opacity: 0.45 },
  inlineActions: {
    flexDirection: "row",
    justifyContent: "space-between",
    marginTop: 8,
  },
  textButton: { paddingHorizontal: 2, paddingVertical: 12 },
  textButtonText: { color: "#5134B6", fontSize: 14, fontWeight: "800" },
  message: {
    color: "#B1263C",
    fontSize: 14,
    lineHeight: 20,
    marginTop: 14,
    textAlign: "center",
  },
  privacyCopy: {
    color: "#777181",
    fontSize: 12,
    lineHeight: 18,
    marginTop: 18,
    textAlign: "center",
  },
  taskPage: { backgroundColor: "#F5F3F8", flex: 1 },
  taskHeader: {
    alignItems: "center",
    backgroundColor: "#21163D",
    flexDirection: "row",
    justifyContent: "space-between",
    paddingBottom: 22,
    paddingHorizontal: 20,
    paddingTop: 18,
  },
  taskEyebrow: {
    color: "#A4FFFD",
    fontSize: 11,
    fontWeight: "800",
    letterSpacing: 1.3,
  },
  taskTitle: {
    color: "#FFFFFF",
    fontSize: 27,
    fontWeight: "800",
    marginTop: 4,
  },
  signOutButton: {
    borderColor: "#6E6289",
    borderRadius: 12,
    borderWidth: 1,
    paddingHorizontal: 13,
    paddingVertical: 9,
  },
  signOutText: { color: "#FFFFFF", fontSize: 13, fontWeight: "700" },
  sessionBadge: {
    alignItems: "center",
    backgroundColor: "#E0FAEF",
    flexDirection: "row",
    gap: 8,
    paddingHorizontal: 20,
    paddingVertical: 10,
  },
  onlineDot: {
    backgroundColor: "#00A16C",
    borderRadius: 5,
    height: 10,
    width: 10,
  },
  sessionText: { color: "#087A55", fontSize: 12, fontWeight: "700" },
  errorBanner: {
    alignItems: "center",
    backgroundColor: "#FFECEF",
    flexDirection: "row",
    justifyContent: "space-between",
    paddingHorizontal: 18,
    paddingVertical: 9,
  },
  errorText: { color: "#9A2438", flex: 1, fontSize: 13, lineHeight: 18 },
  taskList: { gap: 14, padding: 16, paddingBottom: 36 },
  emptyCard: {
    alignItems: "center",
    backgroundColor: "#FFFFFF",
    borderRadius: 20,
    marginTop: 50,
    padding: 30,
  },
  emptyIcon: {
    color: "#00A16C",
    fontSize: 36,
    fontWeight: "900",
  },
  emptyTitle: {
    color: "#211F28",
    fontSize: 20,
    fontWeight: "800",
    marginTop: 10,
  },
  emptyCopy: {
    color: "#777181",
    fontSize: 14,
    lineHeight: 20,
    marginTop: 6,
    textAlign: "center",
  },
  taskCard: {
    backgroundColor: "#FFFFFF",
    borderRadius: 20,
    padding: 17,
    shadowColor: "#271A44",
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0.08,
    shadowRadius: 12,
  },
  taskCardTop: {
    alignItems: "flex-start",
    flexDirection: "row",
    justifyContent: "space-between",
    marginBottom: 14,
  },
  orderNumber: { color: "#211F28", fontSize: 20, fontWeight: "800" },
  orderMeta: { color: "#777181", fontSize: 13, marginTop: 4 },
  statePill: {
    backgroundColor: "#EEE9FF",
    borderRadius: 99,
    paddingHorizontal: 10,
    paddingVertical: 6,
  },
  statePillText: {
    color: "#5134B6",
    fontSize: 11,
    fontWeight: "800",
    textTransform: "capitalize",
  },
  lineRow: {
    borderTopColor: "#ECE9F1",
    borderTopWidth: 1,
    flexDirection: "row",
    gap: 12,
    paddingVertical: 14,
  },
  quantityBox: {
    alignItems: "center",
    backgroundColor: "#F3F1F7",
    borderRadius: 12,
    height: 42,
    justifyContent: "center",
    width: 42,
  },
  quantityText: { color: "#5134B6", fontSize: 15, fontWeight: "800" },
  lineBody: { flex: 1 },
  lineName: { color: "#302B3B", fontSize: 15, fontWeight: "700" },
  linePrice: { color: "#777181", fontSize: 12, marginTop: 3 },
  lineState: {
    color: "#777181",
    fontSize: 12,
    fontWeight: "700",
    marginTop: 8,
    textTransform: "capitalize",
  },
  lineActions: { flexDirection: "row", gap: 8, marginTop: 10 },
  smallAction: {
    borderRadius: 10,
    borderWidth: 1,
    paddingHorizontal: 11,
    paddingVertical: 8,
  },
  smallActionPositive: { backgroundColor: "#E0FAEF", borderColor: "#00A16C" },
  smallActionNegative: { backgroundColor: "#FFECEF", borderColor: "#FA3C5A" },
  smallActionPositiveText: {
    color: "#087A55",
    fontSize: 12,
    fontWeight: "800",
  },
  smallActionNegativeText: {
    color: "#B1263C",
    fontSize: 12,
    fontWeight: "800",
  },
  busyOverlay: {
    alignItems: "center",
    alignSelf: "center",
    backgroundColor: "#21163D",
    borderRadius: 99,
    bottom: 18,
    flexDirection: "row",
    gap: 9,
    paddingHorizontal: 16,
    paddingVertical: 12,
    position: "absolute",
  },
  busyText: { color: "#FFFFFF", fontSize: 13, fontWeight: "700" },
});
