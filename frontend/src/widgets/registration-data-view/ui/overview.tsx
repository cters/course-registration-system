import { useTranslations } from "next-intl";

export function RegistrationOverview({
  totalCredits,
  totalSubjects,
}: {
  totalCredits: number;
  totalSubjects: number;
}) {
  const t = useTranslations("RegistrationPage.overview");
  return (
    <div className="flex flex-wrap flex-1 gap-x-4 gap-y-2 flex-row">
      <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
        <p className="font-open-sans font-bold text-xs">
          {t("total-credit")}: {totalCredits} (Dự thính: 0)
        </p>
      </div>
      <div className="px-2.5 py-1.5 rounded-full bg-[#F1F5F9] text-[#55657F] border-[#E5E9F0] border">
        <p className="font-open-sans font-bold text-xs">
          {t("total-courses")}: {totalSubjects}
        </p>
      </div>
    </div>
  );
}
