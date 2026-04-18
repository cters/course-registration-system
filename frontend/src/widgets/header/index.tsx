import { Suspense } from "react";

import Image from "next/image";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { LogOut } from "lucide-react";

import { Button } from "@shared/ui/button";
import { paths } from "@shared/config/paths";

import { LogsDialog } from "@features/registration/view-registration-logs";

import { UserInfo } from "./ui/user-info";
import { UserInfoDropdown } from "./ui/user-menu";
import styles from "./header.module.css";

export function Header({ locale }: { locale: string }) {
  const t = useTranslations();
  return (
    <nav className={styles.nav}>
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

      <div className={styles.group}>
        <Suspense>
          {/* <HistoryButton /> */}
          <LogsDialog />

          <UserInfoDropdown />
        </Suspense>

        {/* <UserInfo />

        <Button
          as={Link}
          href="/logout"
          hover={"darker"}
          leadingIcon={<LogOut strokeWidth={3} />}
        >
          Đăng xuất
        </Button> */}
      </div>
    </nav>
  );
}
