"use client";
import * as React from "react";
import { History } from "lucide-react";
import { usePathname } from "next/navigation";
import { Tooltip } from "@shared/ui/tooltip";
import { Button } from "@shared/ui/button";
import { useTranslations } from "next-intl";

type Props = React.ComponentPropsWithoutRef<"button">;

export const HistoryButton = React.forwardRef<HTMLButtonElement, Props>(
  ({ ...props }, ref) => {
    const pathname = usePathname();
    const isIndexPage = /^\/(?:(?:en|vi)\/)?dkmh\/[^/]+(?:\/.*)?$/.test(
      pathname ?? "",
    );

    const t = useTranslations("DotPage");

    if (!isIndexPage) return null;
    return (
      <Tooltip
        trigger={
          <Button
            leadingIcon={<History strokeWidth={3} />}
            hover={"darker"}
            ref={ref}
            type="button"
            {...props}
          >
            {t("history")}
          </Button>
        }
        content={t("history-hint")}
      />
    );
  },
);

HistoryButton.displayName = "HistoryButton";
