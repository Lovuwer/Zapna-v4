"use client";

export default function ImportError({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <section className="boundary-message" role="alert"><p className="eyebrow">Protected import state</p><h1>The import service did not respond.</h1><p>Retry is safe. The server remains the authority for every transition.</p><button type="button" onClick={reset}>Retry</button></section>;
}
