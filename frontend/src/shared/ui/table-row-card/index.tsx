import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import s from "./style.module.css";
import { cn } from "@shared/lib/cn";

type Elem = React.ElementType;

type Slot<C extends Elem = Elem, Extra extends object = {}> = {
  as?: C;
  props?: React.ComponentPropsWithoutRef<C> & Extra;
};

type WrapperSlot<C extends Elem = "tbody"> = Slot<C>;
type HeaderSlot<C extends Elem = "tr"> = Slot<
  C,
  { children?: React.ReactNode }
>;
type BodySlot<C extends Elem = "tr"> = Slot<C>;

const rowStroke = cva("", {
  variants: {
    stroke: {
      inner: s.inner_stroke,
      outer: s.outer_stroke,
      none: "",
    },
  },
  defaultVariants: { stroke: "inner" },
});
type StrokeVariant = NonNullable<VariantProps<typeof rowStroke>["stroke"]>;

type TableRowCardProps<H extends Elem = "tr", B extends Elem = "tr"> = {
  children: React.ReactNode;
  wrapper?: Elem | WrapperSlot;

  header?: React.ReactNode | HeaderSlot;
  body?: React.ReactNode | BodySlot;

  stroke?: StrokeVariant;
  divider?: boolean;
};

export default function TableRowCard<
  H extends Elem = "tr",
  B extends Elem = "tr",
>({
  children,
  wrapper,
  header,
  body,
  stroke = "outer",
  divider = false,
}: TableRowCardProps<H, B>) {
  const isSlot = (
    x: unknown,
  ): x is { as?: Elem; props?: Record<string, any> } =>
    !!x &&
    typeof x === "object" &&
    !React.isValidElement(x) &&
    ("as" in (x as any) || "props" in (x as any));

  // --- normalize HEADER ---
  let HeaderTag: Elem = "tr";
  let headerProps: Record<string, any> = {};
  let headerChildren: React.ReactNode = null;
  let showHeader = false;

  if (header != null) {
    if (isSlot(header)) {
      HeaderTag = (header.as ?? "tr") as Elem;
      headerProps = { ...(header.props || {}) };
      headerChildren = (header.props as any)?.children ?? null;
      showHeader = headerChildren != null;
    } else {
      HeaderTag = "tr";
      headerChildren = header as React.ReactNode;
      showHeader = true;
    }
  }

  // --- normalize BODY ---
  let BodyTag: Elem = "tr";
  let bodyProps: Record<string, any> = {};
  let bodyChildren: React.ReactNode = null;

  if (body != null) {
    if (isSlot(body)) {
      BodyTag = (body.as ?? "tr") as Elem;
      bodyProps = { ...(body.props || {}) };
      bodyChildren = (body.props as any)?.children ?? null;
    } else {
      BodyTag = "tr";
      bodyChildren = body as React.ReactNode;
    }
  }
  // fallback to children
  if (bodyChildren == null) bodyChildren = children;

  const strokeClass = rowStroke({ stroke });
  headerProps.className = cn(
    s.card_header,
    strokeClass,
    divider && s.divider,
    headerProps.className,
  );
  bodyProps.className = cn(
    s.card_body,
    strokeClass,
    divider && s.divider,
    bodyProps.className,
  );

  const Content = (
    <>
      {showHeader && <HeaderTag {...headerProps}>{headerChildren}</HeaderTag>}
      <BodyTag {...bodyProps}>{bodyChildren}</BodyTag>
    </>
  );

  // --- wrapper ---
  if (!wrapper) return Content as React.JSX.Element;

  if (isSlot(wrapper)) {
    const Tag = (wrapper.as ?? React.Fragment) as Elem;
    if (Tag === React.Fragment) return Content as React.JSX.Element;
    return <Tag {...(wrapper.props as any)}>{Content}</Tag>;
  }

  const Tag = wrapper as Elem;
  return <Tag>{Content}</Tag>;
}
