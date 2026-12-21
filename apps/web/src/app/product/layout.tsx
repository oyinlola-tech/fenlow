import { SitePage } from "../../components/site-page";

export default function ProductLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <SitePage>{children}</SitePage>;
}
