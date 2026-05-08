// @ts-nocheck
import { NextResponse } from "next/server";

const mockData = {
  "1": [
    {
      id: 1,
      code: "CO3027",
      name: "Thương mại điện tử",
      credits: 3,
      instructor: "Chưa rõ",
    },
    {
      id: 2,
      code: "CO3049",
      name: "Lập trình web",
      credits: 3,
      instructor: "Chưa rõ",
    },
    {
      id: 3,
      code: "CH4079",
      name: "Hóa học xanh",
      credits: 3,
      instructor: "Chưa rõ",
    },
    {
      id: 4,
      code: "CO4029",
      name: "Đồ án chuyên ngành",
      credits: 2,
      instructor: "Chưa rõ",
    },
    {
      id: 5,
      code: "CO3021",
      name: "Hệ quản trị cơ sở dữ liệu",
      credits: 3,
      instructor: "Chưa rõ",
    },
    {
      id: 6,
      code: "CO4031",
      name: "Kho dữ liệu & hệ hỗ trợ quyết định",
      credits: 3,
      instructor: "Chưa rõ",
    },
  ],
  // Add more dotId if needed
};

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const dotId = searchParams.get("dotId");
  console.log("Received request for dotId:", dotId);

  if (!dotId || !mockData[dotId]) {
    return NextResponse.json({ error: "Not found" }, { status: 404 });
  }

  console.log("Fetching data for dotId:", dotId);
  return NextResponse.json(mockData[dotId]);
}
