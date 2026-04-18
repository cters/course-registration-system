import { api } from "@shared/api/api-client";
import type { Period, PeriodDTO } from "../model/types";
import { isOk, type PagedDTO, type APIResponse } from "@shared/api/types";
import { env, isDev } from "@shared/config/env";
import { MOCK_PERIODS_RAW } from "../mocks";

const USE_MOCK = isDev && env.useMockPeriods;

const toISOish = (s: string) => (s.includes("T") ? s : s.replace(" ", "T"));
const normalize = (s: string) =>
  /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(toISOish(s))
    ? `${toISOish(s)}:00`
    : toISOish(s);
const parseDate = (s: string) => {
  const d = new Date(normalize(s));
  if (Number.isNaN(d.getTime())) throw new Error(`Invalid date: ${s}`);
  return d;
};

export const getPeriods = async (): Promise<APIResponse<Period[]>> => {
  const res = await api.get<PagedDTO<PeriodDTO>>(
    `${env.apiUrl}/v1/api/period`,
    {
      next: { revalidate: 300, tags: ["periods"] },
    },
  );

  if (!isOk(res)) {
    // res: Err → wrap lại đúng shape của APIResponse<Period[]>
    return res;
  }

  try {
    const data: Period[] =
      res.data?.data?.map((r) => ({
        ...r,
        start_date: parseDate(r.start_date),
        end_date: parseDate(r.end_date),
      })) ?? (USE_MOCK ? MOCK_PERIODS_RAW : []);
    return { ...res, data };
  } catch (e: any) {
    // Nếu parse lỗi, trả về Err
    return {
      success: false,
      error: {
        code: "CLIENT_PARSE_ERROR",
        message: e?.message ?? "Invalid date format",
        details: e,
        request_id: res.metadata?.request_id,
      },
      metadata: res.metadata,
    };
  }
};

export const getPeriodById = async (
  id: string,
): Promise<APIResponse<Period | null>> => {
  const res = await api.get<PeriodDTO>(`${env.apiUrl}/v1/api/period/${id}`, {
    next: { revalidate: 300, tags: ["periods", `period:${id}`] },
  });

  if (!isOk(res)) return res;

  try {
    const raw = res.data;

    // fallback mock nếu API trả rỗng
    const mockOne = USE_MOCK
      ? MOCK_PERIODS_RAW.find((p: any) => String(p.id) === String(id))
      : undefined;

    const target = raw ?? mockOne;

    if (!target) {
      return {
        success: true,
        data: null,
        error: null,
        metadata: res.metadata,
      };
    }

    const data: Period = {
      ...target,
      start_date: parseDate(target.start_date),
      end_date: parseDate(target.end_date),
    };

    return { ...res, data };
  } catch (e: any) {
    return {
      success: false,
      error: {
        code: "CLIENT_PARSE_ERROR",
        message: e?.message ?? "Invalid date format",
        details: e,
        request_id: res.metadata?.request_id,
      },
      metadata: res.metadata,
    };
  }
};
