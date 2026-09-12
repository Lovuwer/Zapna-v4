"use client";

import React from "react";
import { usePathname } from "next/navigation";

const links = [
  { href: "/operator/imports", label: "Imports", marker: "01" },
  { href: "/operator/catalog", label: "Catalogue", marker: "02" },
  { href: "/operator/orders", label: "Orders", marker: "03" },
  { href: "/operator/settings", label: "Settings", marker: "04" }
] as const;

export function OperatorNavigation() {
  const pathname = usePathname();
  if (pathname === "/operator/imports" || pathname.startsWith("/operator/imports/")) {
    return <header className="operator-setup-header">
      <div className="operator-mark" aria-label="Zapna catalog setup"><span aria-hidden="true">Z/</span><span>operator</span></div>
      <div className="setup-shell-state"><span className="status-dot" aria-hidden="true" />Setup in progress</div>
    </header>;
  }
  return <nav className="operator-nav" aria-label="Operator workspace">
    <div className="operator-mark" aria-label="Zapna operator workspace"><span aria-hidden="true">Z/</span><span>operator</span></div>
    <div className="nav-section-label">Workspace</div>
    <ul className="nav-links">
      {links.map((link) => <li key={link.href}><a href={link.href} aria-current={pathname === link.href || pathname.startsWith(`${link.href}/`) ? "page" : undefined}><span className="nav-marker">{link.marker}</span><span>{link.label}</span></a></li>)}
    </ul>
    <div className="nav-footer"><span className="status-dot" aria-hidden="true" />Protected operator session</div>
  </nav>;
}
