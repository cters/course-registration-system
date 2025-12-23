import RegistrationResultPage from "@pages/registration-result-page";

export default async function Page({
  params,
}: {
  params: Promise<{ dotId: string }>;
}) {
  const { dotId } = await params;

  // try {
  //   subjects = await fetchRegisteredSubjects(dotId);
  // } catch (error) {
  //   // nếu không tìm thấy hoặc có lỗi
  //   return notFound();
  // }

  return <RegistrationResultPage dotId={dotId} />;
}
