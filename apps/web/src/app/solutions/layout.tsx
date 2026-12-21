import { SitePage } from "../../components/site-page";

export default function SolutionsLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <SitePage>{children}</SitePage>;
}
