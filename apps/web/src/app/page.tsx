import { HeroSection } from "../components/hero/hero-section";
import { ProductsSection } from "../components/products/products-section";
import { CopyWall } from "../components/sections/copy-wall";
import { FeaturedDelivery } from "../components/sections/featured-delivery";
import { PlatformRings } from "../components/sections/platform-rings";
import { ProblemSolution } from "../components/sections/problem-solution";
import { TombstonesSection } from "../components/sections/tombstones-section";
import { SitePage } from "../components/site-page";
import { LandingGuide } from "../components/sections/landing-guide";

export default function HomePage() {
  return (
    <SitePage>
      <HeroSection />
      <CopyWall />
      <FeaturedDelivery />
      <ProblemSolution />
      <PlatformRings />
      <TombstonesSection />
      <ProductsSection />
      <LandingGuide />
    </SitePage>
  );
}
