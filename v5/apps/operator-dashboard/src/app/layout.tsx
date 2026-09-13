import type { Metadata } from "next";
import Providers from "./providers";
import { OperatorNavigation } from "../components/operator-navigation";
import "./globals.css";
import "./catalog-setup.css";

export const metadata: Metadata = {
  title: "Imports | Zapna Operator",
  description: "Prepare and publish your supermarket catalog"
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body><a className="skip-link" href="#main-content">Skip to workspace</a><div className="app-shell"><OperatorNavigation /><Providers><main id="main-content" className="app-main">{children}</main></Providers></div></body></html>;
}
