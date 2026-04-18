"use client";

import { Avatar, Dropdown, Space, Typography } from "antd";
import type { MenuProps } from "antd";
import { ChevronDown, LogOut, User } from "lucide-react";
import { useTranslations } from "next-intl";

import { Link } from "@shared/i18n/navigation";

export function UserInfoDropdown() {
  const t = useTranslations("common");

  const items: MenuProps["items"] = [
    {
      key: "logout",
      label: <Link href="/logout">{t("logout")}</Link>,
      icon: <LogOut size={16} />,
      danger: true,
    },
  ];

  return (
    <Dropdown menu={{ items }} trigger={["click"]} placement="bottomRight">
      <Space className="cursor-pointer select-none">
        <Avatar>
          <User size={16} />
        </Avatar>

        <div className="flex flex-col leading-tight">
          <Typography.Text strong style={{ color: "#fff" }}>
            {t("userName")}
          </Typography.Text>
        </div>

        <ChevronDown size={16} className="text-white" />
      </Space>
    </Dropdown>
  );
}
