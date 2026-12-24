import "./globals.css";
export const metadata = {
  title: "Portfolio admin | Nikoo Asadnejad",
  robots: { index: false, follow: false },
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
