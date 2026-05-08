"use client";
import { useRouter } from "@shared/i18n/navigation";
import { type Locale } from "@shared/i18n/routing";
import { PropsWithChildren, KeyboardEvent } from "react";

export default function RowLink({
  href,
  locale,
  children,
  className,
  status,
}: PropsWithChildren<{
  href: string;
  locale: Locale;
  className?: string;
  status: "open" | "pending" | "closed";
}>) {
  const router = useRouter();
  const onKeyDown = (e: KeyboardEvent<HTMLTableRowElement>) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      router.push(href, { locale });
    }
  };
  return (
    <tr
      tabIndex={0}
      role="link"
      className={`cursor-pointer ${className ?? ""}`}
      onClick={() => router.push(href, { locale })}
      onKeyDown={onKeyDown}
      data-status={status}
    >
      {children}
    </tr>
  );
}
