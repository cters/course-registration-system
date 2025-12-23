"use client";
import * as React from "react";
import styles from "./style.module.css";

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className={styles.page}>
      {/* Top bar */}
      <header className={styles.header}>
        <div className={styles.headerInner}>
          Trường Đại học Bách khoa – ĐHQG-HCM (HCMUT)
        </div>
      </header>

      {/* Main content */}
      <main className={styles.main}>
        <div className={styles.grid}>
          {/* Left: login panel */}
          <section className={styles.panel}>
            <div className={styles.panelInner}>{children}</div>
          </section>

          {/* Right: security info */}
          <aside className={styles.aside}>
            <section>
              <h3 className={styles.asideTitle}>Lưu ý</h3>
              <p className={styles.asideText}>
                Trang đăng nhập này cho phép đăng nhập một lần đến nhiều hệ
                thống web ở Trường Đại học Bách Khoa-ĐHQG-HCM. Điều này có nghĩa
                là bạn chỉ đăng nhập một lần cho những hệ thống web đã đăng ký
                với hệ thống xác thực quản lý truy cập tập trung.
              </p>
              <p className={styles.asideText}>
                Bạn cần dùng tài khoản HCMUT để đăng nhập. Tài khoản HCMUT cho
                phép truy cập đến nhiều tài nguyên bao gồm hệ thống thông tin,
                thư điện tử, ...
              </p>
              <p className={styles.asideText}>
                Vì lý do an ninh, bạn hãy Thoát khỏi trình duyệt Web khi bạn kết
                thúc việc truy cập các dịch vụ đòi hỏi xác thực!
              </p>
            </section>
          </aside>
        </div>

        <p className={styles.note}>
          Việc sử dụng hệ thống tuân theo các quy định của Trường Đại học Bách
          khoa – ĐHQG-HCM.
        </p>
      </main>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerInner}>
          <div className={styles.footerLinks}>
            <span className={styles.brand}>HCMUT</span>
            <a className={styles.link} href="#">
              Trang chủ
            </a>
            <a className={styles.link} href="#">
              Bản đồ &amp; chỉ đường
            </a>
            <a className={styles.link} href="#">
              Tra cứu
            </a>
            <a className={styles.link} href="#">
              Điều khoản
            </a>
            <a className={styles.link} href="#">
              Thông tin khẩn
            </a>
          </div>
          <div className={styles.copy}>
            © {new Date().getFullYear()} Trường Đại học Bách khoa – ĐHQG-HCM.
          </div>
        </div>
      </footer>
    </div>
  );
}
