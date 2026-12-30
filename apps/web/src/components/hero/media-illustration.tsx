import Image from "next/image";
import { DEMO_MEDIA } from "../../content/demo-media";

export function MediaIllustration({ variant }: { variant: number }) {
  const media = DEMO_MEDIA[variant % DEMO_MEDIA.length];
  return (
    <Image
      className="demo-media-image"
      src={media.image}
      alt={media.alt}
      width={600}
      height={400}
      sizes="(max-width: 640px) 45vw, 300px"
    />
  );
}
