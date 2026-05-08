"use client";

import { Avatar, Dropdown, Space, Typography, Divider } from "antd";
import type { MenuProps } from "antd";
import { ChevronDown, LogOut, User, UserRound } from "lucide-react";
import { useTranslations } from "next-intl";
// import { Link } from "@shared/i18n/navigation";
import { getUserInfoClient } from "@shared/lib/auth/get-user-id";
import { useLogout } from "@features/auth/logout";
import { useRouter } from "next/navigation";

export function UserInfoDropdown() {
  const t = useTranslations("common");
  const userInfo = getUserInfoClient();
  const router = useRouter();
  const logoutMutation = useLogout({
    onSettled: () => {
      router.replace("/dkmh");
      router.refresh();
    },
  });

  const items: MenuProps["items"] = [
    {
      key: "user-info",
      label: (
        <div className="px-2 py-1">
          <div className="font-semibold text-sm">{userInfo?.name}</div>
          <div className="text-xs opacity-60">MSSV: {userInfo?.id}</div>
        </div>
      ),
      disabled: true, // Để không bị hover làm đổi màu
    },
    { type: "divider" }, // Dòng kẻ ngăn cách
    // {
    //   key: "logout",
    //   label: <Link href="/logout">{t("logout")}</Link>,
    //   icon: <LogOut size={16} />,
    //   danger: true,
    // },
    {
      key: "logout",
      label: logoutMutation.isPending ? "Đang đăng xuất..." : t("logout"),
      icon: <LogOut size={16} />,
      danger: true,
      disabled: logoutMutation.isPending,
      onClick: () => logoutMutation.mutate(),
    },
  ];

  return (
    <Dropdown
      menu={{ items }}
      trigger={["click"]}
      placement="bottomRight"
      classNames={{ root: "min-w-[200px]" }}
      destroyOnHidden={true}
    >
      <button type="button" className="border-0 bg-transparent p-0">
        <Space className="cursor-pointer select-none">
          <Avatar icon={<User size={16} />} />

          <div className="flex flex-col leading-tight">
            <Typography.Text strong style={{ color: "#fff" }}>
              {userInfo?.name ?? "Người dùng"}
            </Typography.Text>
          </div>

          <ChevronDown size={16} className="text-white" />
        </Space>
      </button>
    </Dropdown>
  );
}
