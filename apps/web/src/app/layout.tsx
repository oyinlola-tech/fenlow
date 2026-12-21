import type { Metadata, Viewport } from "next";
import { Geist_Mono, Inter_Tight, Newsreader } from "next/font/google";
import "./globals.css";
import { ThemeProvider } from "../components/theme/theme-provider";
import { themeInitializer } from "../components/theme/theme-initializer";

const sans = Inter_Tight({ subsets: ["latin"], variable: "--font-sans-family", display: "swap" });
const serif = Newsreader({
  subsets: ["latin"],
  variable: "--font-serif-family",
  weight: ["300", "400", "500"],
  display: "swap",
});
const mono = Geist_Mono({ subsets: ["latin"], variable: "--font-mono-family", display: "swap" });

export const metadata: Metadata = {
  title: "Fenlow — original media, shared simply",
  description:
    "A media collaboration and delivery platform for creative teams to share original photos and videos with clients.",
};

export const viewport: Viewport = { themeColor: "#ffffff" };

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html
      suppressHydrationWarning
      lang="en"
      data-scroll-behavior="smooth"
      className={`${sans.variable} ${serif.variable} ${mono.variable}`}
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeInitializer }} />
      </head>
      <body>
        <ThemeProvider>{children}</ThemeProvider>
      </body>
    </html>
  );
}
