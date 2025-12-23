import React from "react";
import SearchPage from "@pages/search-page";

interface DangKyPageProps {
  params: {
    dotId: string;
  };
}

const DangKyPage: React.FC<DangKyPageProps> = async ({ params }) => {
  const { dotId } = await params;

  return <SearchPage dotId={dotId} />;
};

export default DangKyPage;
