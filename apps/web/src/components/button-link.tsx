import Link from "next/link";
import { isExternal } from "../content/site";
import { outboundHref } from "../lib/outbound";

type Variant = "primary" | "secondary" | "outline" | "invert-outline";
type Size = "lg" | "md" | "sm";

type ButtonLinkProps = {
  href: string;
  children: React.ReactNode;
  variant?: Variant;
  size?: Size;
  className?: string;
  id?: string;
  tabIndex?: number;
};

export function ButtonLink({
  href,
  children,
  variant = "primary",
  size = "lg",
  className,
  id,
  tabIndex,
}: ButtonLinkProps) {
  const classes = ["btn", `btn-${variant}`, size === "lg" ? "" : `btn-${size}`, className ?? ""]
    .join(" ")
    .trim();
  return (
    <SmartLink href={href} className={classes} id={id} tabIndex={tabIndex}>
      {children}
    </SmartLink>
  );
}

type SmartLinkProps = {
  href: string;
  children: React.ReactNode;
  className?: string;
  id?: string;
  tabIndex?: number;
  onClick?: () => void;
  "aria-label"?: string;
};

export function SmartLink({ href, children, ...rest }: SmartLinkProps) {
  if (isExternal(href)) {
    return (
      <a href={outboundHref(href)} {...rest}>
        {children}
      </a>
    );
  }
  if (href.startsWith("#")) {
    return (
      <a href={href} {...rest}>
        {children}
      </a>
    );
  }
  return (
    <Link href={href} {...rest}>
      {children}
    </Link>
  );
}
