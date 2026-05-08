import { Suspense } from "react";
import Image from "next/image";
import { useTranslations } from "next-intl";

import { paths } from "@shared/config/paths";
import { Link } from "@shared/i18n/navigation";

import { HeaderActions } from "./ui/header-actions";
import styles from "./header.module.css";

export function Header({ locale }: { locale: string }) {
  const t = useTranslations();

  return (
    <nav className={styles.nav}>
      <Suspense>
        <Link
          href={paths.home}
          locale={locale}
          className={`${styles.group} ${styles["group--left"]}`}
        >
          <Image
            src="/hcmut.png"
            alt={t("title")}
            width={500}
            height={500}
            className={styles.logo}
          />
          <span className={styles.title}>{t("title")}</span>
        </Link>
      </Suspense>

      <div className={styles.group}>
        <HeaderActions />
      </div>
    </nav>
  );
}
