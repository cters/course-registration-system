import Image from "next/image";
import { LogOut, UserRound, History } from "lucide-react";
import styles from "./header.module.css";
import Link from "next/link";
import { HistoryButton } from "@features/registration/view-registration-logs";
import { UserInfo } from "./ui/user-info";
import { Button } from "@shared/ui/button";

export function Header() {
  return (
    <nav className={styles.nav}>
      <Link
        href={"/dkmh"}
        className={`${styles.group} ${styles["group--left"]}`}
      >
        <Image
          src="/hcmut.png"
          alt="Logo"
          width={500}
          height={500}
          className={styles.logo}
        />
        <span className={styles.title}>Đăng ký môn học</span>
      </Link>

      <div className={styles.group}>
        <HistoryButton />

        {/* <div className={`${styles.interactive} ${styles.user}`}>
          <UserRound strokeWidth={3} className={`${styles.icon}`} />
          <span>nguyễn bảo trâm (MSSV)</span>
        </div> */}
        <UserInfo />

        <Button
          as={Link}
          href="/logout"
          hover={"darker"}
          leadingIcon={<LogOut strokeWidth={3} />}
        >
          Đăng xuất
        </Button>
      </div>
    </nav>
  );
}
