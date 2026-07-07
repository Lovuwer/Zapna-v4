import type { ZapnaApiProblem } from "./client.js";

const stableAuthProblemCode: ZapnaApiProblem["code"] = "auth.step_up_required";
void stableAuthProblemCode;

type UnregisteredAuthProblemCode = `auth.${"not_registered"}`;
const unregisteredAuthProblemCode = null as unknown as UnregisteredAuthProblemCode;

// @ts-expect-error ZapnaApiProblem must not widen V2-026 auth problem codes to arbitrary strings.
const rejectedAuthProblemCode: ZapnaApiProblem["code"] = unregisteredAuthProblemCode;
void rejectedAuthProblemCode;
