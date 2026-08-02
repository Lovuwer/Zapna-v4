"use client";

export default function GlobalError({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <section className="boundary-message" role="alert"><p className="eyebrow">Operator workspace unavailable</p><h1>We could not load this workspace.</h1><p>Retry the protected session. No import state was changed.</p><button type="button" onClick={reset}>Retry session</button></section>;
}
