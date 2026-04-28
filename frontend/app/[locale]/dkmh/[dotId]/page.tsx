import { Locale } from "@shared/i18n/routing";
import RegistrationResultPage from "@pages/registration-result-page";

export default async function Page({
  params,
}: {
  params: Promise<{ dotId: string; locale: string }>;
}) {
  const { dotId, locale } = await params;

  // try {
  //   subjects = await fetchRegisteredSubjects(dotId);
  // } catch (error) {
  //   // nếu không tìm thấy hoặc có lỗi
  //   return notFound();
  // }

  return <RegistrationResultPage dotId={dotId} locale={locale as Locale} />;
}
