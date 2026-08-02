"use client";

import Link from "next/link";

const links = [
  { href: "/operator/imports", label: "Imports", marker: "01" },
  { href: "/operator/catalog", label: "Catalog", marker: "02" },
  { href: "/operator/orders", label: "Orders", marker: "03" },
  { href: "/operator/audit", label: "Audit", marker: "04" }
] as const;

export function OperatorNavigation() {
  return <nav className="operator-nav" aria-label="Operator workspace">
    <div className="operator-mark" aria-label="Zapna operator workspace"><span aria-hidden="true">Z/</span><span>operator</span></div>
    <div className="nav-section-label">Workspace</div>
    <ul className="nav-links">
      {links.map((link) => <li key={link.href}><Link href={link.href} aria-current={link.href === "/operator/imports" ? "page" : undefined}><span className="nav-marker">{link.marker}</span><span>{link.label}</span></Link></li>)}
    </ul>
    <div className="nav-footer"><span className="status-dot" aria-hidden="true" />Protected operator session</div>
  </nav>;
}
