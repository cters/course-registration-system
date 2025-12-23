"use client";
import { useRouter } from "next/navigation";
import { PropsWithChildren, KeyboardEvent } from "react";

export default function RowLink({
  href,
  children,
  className,
  status,
}: PropsWithChildren<{
  href: string;
  className?: string;
  status: "open" | "pending" | "closed";
}>) {
  const router = useRouter();
  const onKeyDown = (e: KeyboardEvent<HTMLTableRowElement>) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      router.push(href);
    }
  };
  return (
    <tr
      tabIndex={0}
      role="link"
      className={`cursor-pointer ${className ?? ""}`}
      onClick={() => router.push(href)}
      onKeyDown={onKeyDown}
      data-status={status}
    >
      {children}
    </tr>
  );
}
