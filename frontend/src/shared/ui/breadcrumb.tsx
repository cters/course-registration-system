// app/components/Breadcrumb.tsx
// import Link from "next/link";

import { Link } from "@shared/i18n/navigation";

interface Crumb {
  label: string;
  href?: string;
}

export default function Breadcrumb({
  items,
  locale,
}: {
  items: Crumb[];
  locale?: string;
}) {
  return (
    <nav
      aria-label="Breadcrumb"
      className="flex items-center flex-wrap space-x-2 text-[15px] font-medium"
    >
      {items.map((item, i) => (
        <span key={i} className="flex items-center space-x-2">
          {i > 0 && <span className="text-gray-400">›</span>}
          {item.href ? (
            <Link
              href={item.href}
              locale={locale}
              className="text-primary hover:underline hover:text-blue-800 transition-colors"
            >
              {item.label}
            </Link>
          ) : (
            <span className="text-gray-600">{item.label}</span>
          )}
        </span>
      ))}
    </nav>
  );
}
