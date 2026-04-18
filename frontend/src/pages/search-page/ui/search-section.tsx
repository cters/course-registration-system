"use client";

import { useState } from "react";
import { Card } from "@shared/ui/card";
import { Button } from "@shared/ui/button";
import { SubjectResults } from "@features/registration/register-class";
import { useTranslations } from "next-intl";

type SearchSectionProps = {
  dotId?: string;
};

export function SearchSection({ dotId }: SearchSectionProps) {
  const [input, setInput] = useState("");
  const [keyword, setKeyword] = useState("");

  const t = useTranslations("RegistrationPage.search-section");

  const onSearch = () => {
    setKeyword(input.trim());
  };

  return (
    <Card
      header={{
        title: (
          <form
            className="flex flex-wrap items-center gap-y-2 gap-x-6 max-md:gap-x-3"
            onSubmit={(e) => {
              e.preventDefault();
              onSearch();
            }}
          >
            <span>
              <strong>{t("title")}</strong>
            </span>

            <input
              type="search"
              aria-label={t("search")}
              placeholder={t("search-placeholder")}
              //   placeholder="Mã môn học/Tên môn học (Để trống => toàn bộ lớp môn học - RẤT CHẬM!!!)"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              className="
                flex-1 h-10 px-3
                rounded-lg
                border border-[#E5E9F0] bg-white
                text-[14px] text-slate-700
                placeholder:text-slate-400
                outline-none
                focus:border-[#7aa7f7]
                focus:ring-4 focus:ring-[#7aa7f7]/20
                min-w-56
              "
            />

            <Button size="md" type="submit">
              {t("search")}
            </Button>
          </form>
        ),
        divider: true,
      }}
      body={{
        padded: false,
        className: "px-2 py-4 flex flex-col gap-4 h-[450px] overflow-y-auto",
      }}
    >
      <SubjectResults keyword={keyword} />
    </Card>
  );
}
