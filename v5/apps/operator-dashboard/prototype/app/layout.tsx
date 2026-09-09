import "./style.css";
export const metadata = {
  title: "Zapna · Operator prototype",
  description:
    "Throwaway interactive V5-003 prototype. All state is simulated locally.",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
