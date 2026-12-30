import { createRoot } from "react-dom/client";
import "@fenlow/design-system/tokens.css";
import "@fenlow/design-system/fonts.css";
import "./styles.css";
import { AdminApp } from "./app/admin-app";

createRoot(document.getElementById("root")!).render(<AdminApp />);
