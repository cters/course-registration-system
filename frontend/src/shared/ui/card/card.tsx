import * as React from "react";
import s from "./card.module.css";
import { cn } from "@shared/lib/cn";

/** Polymorphic helpers */
type As<C extends React.ElementType> = {
  as?: C;
  ref?: React.ComponentPropsWithRef<C>["ref"];
};

/** Slots  */
type HeaderSlot<C extends React.ElementType = "div"> = As<C> & {
  className?: string;
  hidden?: boolean;
  padded?: boolean; // default: true
  divider?: boolean; // border dưới header
  title?: React.ReactNode; // nếu thiếu, có thể truyền header: ReactNode ở ngoài
};

type BodySlot<C extends React.ElementType = "div"> = As<C> & {
  className?: string;
  padded?: boolean; // default: true
  children?: React.ReactNode;
};

type FooterSlot<C extends React.ElementType = "div"> = As<C> & {
  className?: string;
  padded?: boolean; // default: true
  divider?: boolean; // border trên footer
  children?: React.ReactNode;
};

type CardProps<C extends React.ElementType = "div"> = As<C> & {
  /** Fixed styles */
  className?: string;

  /** Header: có thể là ReactNode (coi như title) hoặc object */
  header?: React.ReactNode | HeaderSlot<any>;
  body?: React.ReactNode | BodySlot<any>;
  footer?: React.ReactNode | FooterSlot<any>;

  /** Fallback cho content */
  children?: React.ReactNode;
} & Omit<
    React.ComponentPropsWithoutRef<C>,
    "as" | "ref" | "children" | "className"
  >;

/** helpers */
const isPlain = (x: unknown): x is Record<string, unknown> =>
  x != null && typeof x === "object" && !React.isValidElement(x);

const isHeaderSlot = (x: unknown): x is HeaderSlot =>
  isPlain(x) &&
  ("title" in x ||
    "divider" in x ||
    "padded" in x ||
    "hidden" in x ||
    "className" in x);

const isBodySlot = (x: unknown): x is BodySlot =>
  isPlain(x) && ("padded" in x || "className" in x || "children" in x);

const isFooterSlot = (x: unknown): x is FooterSlot =>
  isPlain(x) &&
  ("divider" in x || "padded" in x || "className" in x || "children" in x);

export function Card<C extends React.ElementType = "div">(props: CardProps<C>) {
  const {
    as,
    ref,
    className,

    header,
    body,
    footer,
    children,

    ...rest
  } = props as CardProps<any>;

  const Comp = (as ?? "div") as React.ElementType;

  // --- header (title-only, fixed style) ---
  const headerSlot: HeaderSlot | undefined = isHeaderSlot(header)
    ? header
    : header != null
      ? { title: header as React.ReactNode }
      : undefined;

  const HeaderComp = (headerSlot?.as ?? "div") as React.ElementType;
  const headerPadded = headerSlot?.padded ?? true;
  const headerDivider = headerSlot?.divider ?? false;
  const showHeader =
    !!headerSlot && !headerSlot.hidden && headerSlot.title != null;

  // --- body ---
  const bodyObj = isBodySlot(body) ? (body as BodySlot) : undefined;
  const BodyComp = (bodyObj?.as ?? "div") as React.ElementType;
  const bodyPad = bodyObj?.padded ?? true;
  const bodyClass = bodyObj?.className;
  const bodyChild =
    bodyObj?.children ??
    (isBodySlot(body) ? undefined : (body as React.ReactNode)) ??
    children;

  // --- footer ---
  const footerObj: FooterSlot | undefined = isFooterSlot(footer)
    ? (footer as FooterSlot)
    : footer != null
      ? { children: footer as React.ReactNode }
      : undefined;

  const FooterComp = (footerObj?.as ?? "div") as React.ElementType;
  const footerPadded = footerObj?.padded ?? true;
  const footerDivider = footerObj?.divider ?? false;

  return (
    <Comp ref={ref} className={cn(s.card, className)} {...rest}>
      {showHeader && (
        <HeaderComp
          ref={headerSlot?.ref}
          className={cn(
            s.card_header,
            headerPadded ? s.padding : "",
            headerDivider && s.divider,
            headerSlot?.className,
          )}
        >
          <div className={s.title}>{headerSlot.title}</div>
        </HeaderComp>
      )}

      <BodyComp
        ref={bodyObj?.ref}
        className={cn(s.card_content, bodyPad ? s.padding : "", bodyClass)}
      >
        {bodyChild}
      </BodyComp>

      {footerObj && (
        <FooterComp
          ref={footerObj.ref}
          className={cn(
            s.card_footer,
            footerPadded ? s.padding : "",
            footerDivider && s.divider,
            footerObj.className,
          )}
        >
          {footerObj.children}
        </FooterComp>
      )}
    </Comp>
  );
}
