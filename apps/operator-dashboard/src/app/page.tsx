import { redirect } from "next/navigation";

export default function Home() {
  redirect(process.env.ZAPNA_OPERATOR_AUTH_MODE === "cookie"
    ? "/operator/sign-in"
    : "/operator/imports");
}
