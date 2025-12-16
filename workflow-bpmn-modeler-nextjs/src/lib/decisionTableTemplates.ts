/**
 * Decision Table Templates with realistic business logic
 * Used to generate DMN files with actual decision tables instead of empty placeholders
 */

export interface DecisionTableConfig {
  id: string;
  name: string;
  inputs: Array<{
    id: string;
    name: string;
    typeRef: string;
    variableName?: string;  // ✅ Added: Technical variable name
  }>;
  outputs: Array<{
    id: string;
    name: string;
    typeRef: string;
    variableName?: string;  // ✅ Added: Technical variable name
  }>;
  rules: Array<{
    id: string;
    inputEntries: string[];
    outputEntries: string[];
    description?: string;
  }>;
  hitPolicy?: string;
  aggregation?: string;
}

/**
 * Course Registration Decision Service Templates
 * Based on Vietnamese academic standards
 */
export const DECISION_SERVICE_TEMPLATES = {
  // Main decision table - Check registration eligibility
  xetKetQuaDangKy: (): DecisionTableConfig => ({
    id: "sid-2D5AC4FE-FE28-4C74-90CF-7AB875CE853C",
    name: "XetKetQuaDangKy",
    inputs: [
      {
        id: "input_1",
        name: "thoa_dieu_kien_tien_quyet",
        typeRef: "boolean",
      },
      {
        id: "input_2",
        name: "thoa_dieu_kien_tin_chi",
        typeRef: "boolean",
      },
      {
        id: "input_3",
        name: "thoa_dieu_kien_hoc_phan_tot_nghiep",
        typeRef: "boolean",
      },
      {
        id: "input_4",
        name: "thoa_dieu_kien_chuan_sinh_vien",
        typeRef: "boolean",
      },
    ],
    outputs: [
      {
        id: "output_1",
        name: "ket_qua_dang_ky",
        typeRef: "string",
      },
      {
        id: "output_2",
        name: "ghi_chu",
        typeRef: "string",
      },
    ],
    rules: [
      {
        id: "rule_1",
        inputEntries: ["true", "true", "true", "true"],
        outputEntries: ["Chấp nhận", "Sinh viên đủ điều kiện đăng ký"],
        description: "All conditions met",
      },
      {
        id: "rule_2",
        inputEntries: ["false", "-", "-", "-"],
        outputEntries: ["Từ chối", "Không thỏa điều kiện tiên quyết"],
        description: "Missing prerequisites",
      },
      {
        id: "rule_3",
        inputEntries: ["-", "false", "-", "-"],
        outputEntries: ["Từ chối", "Vượt quá số tín chỉ tối đa"],
        description: "Credit limit exceeded",
      },
      {
        id: "rule_4",
        inputEntries: ["-", "-", "false", "-"],
        outputEntries: ["Từ chối", "Chưa đủ điều kiện học phần tốt nghiệp"],
        description: "Graduation requirements not met",
      },
      {
        id: "rule_5",
        inputEntries: ["-", "-", "-", "false"],
        outputEntries: ["Từ chối", "Không đạt tiêu chuẩn sinh viên"],
        description: "Student standards not met",
      },
      {
        id: "rule_6",
        inputEntries: ["true", "true", "true", "false"],
        outputEntries: ["Cảnh báo", "Cần xem xét lại tiêu chuẩn sinh viên"],
        description: "Conditional approval",
      },
    ],
    hitPolicy: "FIRST",
  }),

  // Check prerequisite conditions
  kiemTraDieuKienTienQuyet: (): DecisionTableConfig => ({
    id: "sid-97C381D7-9BB8-4DD1-BAC1-84DE4AF1440A",
    name: "KiemTraDieuKienTienQuyet",
    inputs: [
      {
        id: "input_1",
        name: "completed_prerequisites",
        typeRef: "string",
      },
      {
        id: "input_2",
        name: "min_gpa",
        typeRef: "number",
      },
    ],
    outputs: [
      {
        id: "output_1",
        name: "result",
        typeRef: "boolean",
      },
    ],
    rules: [
      {
        id: "rule_1",
        inputEntries: ["true", ">= 2.0"],
        outputEntries: ["true"],
        description: "Prerequisites completed with GPA >= 2.0",
      },
      {
        id: "rule_2",
        inputEntries: ["false", "-"],
        outputEntries: ["false"],
        description: "Prerequisites not completed",
      },
      {
        id: "rule_3",
        inputEntries: ["true", "< 2.0"],
        outputEntries: ["false"],
        description: "Prerequisites completed but GPA too low",
      },
    ],
    hitPolicy: "FIRST",
  }),

  // Check credit conditions
  kiemTraDieuKienTinChi: (): DecisionTableConfig => ({
    id: "sid-374C85EB-FF62-499E-81CA-22C2274D7F80",
    name: "KiemTraDieuKienTinChi",
    inputs: [
      {
        id: "input_1",
        name: "total_registered_credits",
        typeRef: "number",
      },
      {
        id: "input_2",
        name: "max_allowed_credits",
        typeRef: "number",
      },
    ],
    outputs: [
      {
        id: "output_1",
        name: "can_register",
        typeRef: "boolean",
      },
      {
        id: "output_2",
        name: "message",
        typeRef: "string",
      },
    ],
    rules: [
      {
        id: "rule_1",
        inputEntries: ["< max_allowed_credits", "-"],
        outputEntries: ["true", "Có thể đăng ký"],
        description: "Below credit limit",
      },
      {
        id: "rule_2",
        inputEntries: [">= max_allowed_credits", "-"],
        outputEntries: ["false", "Vượt quá số tín chỉ tối đa"],
        description: "At or above credit limit",
      },
    ],
    hitPolicy: "FIRST",
  }),

  // Check graduation requirements
  kiemTraDieuKienHocPhanTotNghiep: (): DecisionTableConfig => ({
    id: "sid-878B8041-9CEB-4EF1-B8AE-57F799F73818",
    name: "KiemTraDieuKienHocPhanTotNghiep",
    inputs: [
      {
        id: "input_1",
        name: "required_courses_completed",
        typeRef: "boolean",
      },
      {
        id: "input_2",
        name: "thesis_passed",
        typeRef: "boolean",
      },
      {
        id: "input_3",
        name: "min_total_gpa",
        typeRef: "number",
      },
    ],
    outputs: [
      {
        id: "output_1",
        name: "eligible_for_graduation",
        typeRef: "boolean",
      },
    ],
    rules: [
      {
        id: "rule_1",
        inputEntries: ["true", "true", ">= 2.0"],
        outputEntries: ["true"],
        description: "All graduation requirements met",
      },
      {
        id: "rule_2",
        inputEntries: ["false", "-", "-"],
        outputEntries: ["false"],
        description: "Required courses not completed",
      },
      {
        id: "rule_3",
        inputEntries: ["-", "false", "-"],
        outputEntries: ["false"],
        description: "Thesis not passed",
      },
      {
        id: "rule_4",
        inputEntries: ["-", "-", "< 2.0"],
        outputEntries: ["false"],
        description: "GPA below minimum",
      },
    ],
    hitPolicy: "FIRST",
  }),

  // Check student standards
  kiemTraChuanSinhVien: (): DecisionTableConfig => ({
    id: "sid-BBD3F601-8259-4757-B45A-C1F734742A63",
    name: "KiemTraChuanSinhVien",
    inputs: [
      {
        id: "input_1",
        name: "min_gpa_per_semester",
        typeRef: "number",
      },
      {
        id: "input_2",
        name: "current_academic_year",
        typeRef: "number",
      },
      {
        id: "input_3",
        name: "student_type",
        typeRef: "string",
      },
    ],
    outputs: [
      {
        id: "output_1",
        name: "meets_standards",
        typeRef: "boolean",
      },
      {
        id: "output_2",
        name: "status",
        typeRef: "string",
      },
    ],
    rules: [
      {
        id: "rule_1",
        inputEntries: [">= 2.0", "-", "regular"],
        outputEntries: ["true", "Đạt tiêu chuẩn sinh viên"],
        description: "Regular student meeting GPA standard",
      },
      {
        id: "rule_2",
        inputEntries: ["< 2.0", "-", "regular"],
        outputEntries: ["false", "Cảnh báo học tập"],
        description: "Regular student below GPA standard",
      },
      {
        id: "rule_3",
        inputEntries: [">= 1.5", "-", "scholarship"],
        outputEntries: ["true", "Đạt tiêu chuẩn sinh viên"],
        description: "Scholarship student with 1.5+ GPA",
      },
      {
        id: "rule_4",
        inputEntries: ["< 1.5", "-", "scholarship"],
        outputEntries: ["false", "Mất học bổng"],
        description: "Scholarship student below minimum GPA",
      },
      {
        id: "rule_5",
        inputEntries: ["-", ">= 3", "-"],
        outputEntries: ["true", "Sinh viên năm thứ 3+"],
        description: "Senior student (year 3+)",
      },
    ],
    hitPolicy: "FIRST",
  }),
};

/**
 * Template aliases - maps alternative decision names to canonical template names
 */
export const TEMPLATE_ALIASES: Record<string, string> = {
  // Aliases for xetKetQuaDangKy (main decision aggregator)
  "ketQuaDangKyMon": "xetKetQuaDangKy",
  "ketquadangkymon": "xetKetQuaDangKy",
  "tonghopdangkymon": "xetKetQuaDangKy",
  
  // Aliases for kiemTraChuanSinhVien
  "kiemTraTieuChuanSinhVien": "kiemTraChuanSinhVien",
  "kiemTraDieuKienChuanSinhVienNamHoc": "kiemTraChuanSinhVien",
  "kiemtratieuchuansinvien": "kiemTraChuanSinhVien",
  "kiemtradieukienchuansinviennamhoc": "kiemTraChuanSinhVien",
  
  // Aliases for kiemTraDieuKienTienQuyet
  "kiemtratienkien": "kiemTraDieuKienTienQuyet",
  "tienquyet": "kiemTraDieuKienTienQuyet",
  
  // Aliases for kiemTraDieuKienTinChi
  "creditload": "kiemTraDieuKienTinChi",
  "taihocdaptap": "kiemTraDieuKienTinChi",
  
  // Aliases for kiemTraDieuKienHocPhanTotNghiep
  "totniep": "kiemTraDieuKienHocPhanTotNghiep",
  "hopmonhotnghiep": "kiemTraDieuKienHocPhanTotNghiep",
};

/**
 * Normalize Vietnamese text for template matching
 * Removes diacritics and converts to standard Latin characters
 */
function normalizeVietnameseText(text: string): string {
  // Vietnamese diacritical marks mapping to ASCII equivalents
  const vietnamtoDiacriticsMap: { [key: string]: string } = {
    'à': 'a', 'á': 'a', 'ả': 'a', 'ã': 'a', 'ạ': 'a',
    'ă': 'a', 'ằ': 'a', 'ắ': 'a', 'ẳ': 'a', 'ẵ': 'a', 'ặ': 'a',
    'â': 'a', 'ầ': 'a', 'ấ': 'a', 'ẩ': 'a', 'ẫ': 'a', 'ậ': 'a',
    'đ': 'd',
    'è': 'e', 'é': 'e', 'ẻ': 'e', 'ẽ': 'e', 'ẹ': 'e',
    'ê': 'e', 'ề': 'e', 'ế': 'e', 'ể': 'e', 'ễ': 'e', 'ệ': 'e',
    'ì': 'i', 'í': 'i', 'ỉ': 'i', 'ĩ': 'i', 'ị': 'i',
    'ò': 'o', 'ó': 'o', 'ỏ': 'o', 'õ': 'o', 'ọ': 'o',
    'ô': 'o', 'ồ': 'o', 'ố': 'o', 'ổ': 'o', 'ỗ': 'o', 'ộ': 'o',
    'ơ': 'o', 'ờ': 'o', 'ớ': 'o', 'ở': 'o', 'ỡ': 'o', 'ợ': 'o',
    'ù': 'u', 'ú': 'u', 'ủ': 'u', 'ũ': 'u', 'ụ': 'u',
    'ư': 'u', 'ừ': 'u', 'ứ': 'u', 'ử': 'u', 'ữ': 'u', 'ự': 'u',
    'ỳ': 'y', 'ý': 'y', 'ỷ': 'y', 'ỹ': 'y', 'ỵ': 'y',
  };

  return text
    .toLowerCase()
    .split('')
    .map(char => vietnamtoDiacriticsMap[char] || char)
    .join('')
    .replace(/\s+/g, '') // Remove all spaces
    .replace(/[^a-z0-9]/g, ''); // Remove special characters
}

/**
 * Get template by name with Vietnamese diacritical support
 * Tries exact match first, then normalized matching, then aliases
 */
export function getDecisionTableTemplate(
  templateName: string
): DecisionTableConfig | null {
  const templates: Record<string, () => DecisionTableConfig> = DECISION_SERVICE_TEMPLATES as any;
  
  // Try exact match first
  if (templates[templateName]) {
    return templates[templateName]();
  }
  
  // Try alias mapping
  const normalizedAlias = normalizeVietnameseText(templateName);
  for (const [alias, canonical] of Object.entries(TEMPLATE_ALIASES)) {
    const normalizedAlias = normalizeVietnameseText(alias);
    if (normalizedAlias === normalizeVietnameseText(templateName)) {
      const canonicalTemplate = templates[canonical];
      if (canonicalTemplate) {
        return canonicalTemplate();
      }
    }
  }
  
  // Try normalized matching for Vietnamese text
  const normalizedInput = normalizeVietnameseText(templateName);
  for (const [key, factory] of Object.entries(templates)) {
    const normalizedKey = normalizeVietnameseText(key);
    if (normalizedKey === normalizedInput) {
      return factory();
    }
  }
  
  // If still no match, try partial matching (first part of the name)
  for (const [key, factory] of Object.entries(templates)) {
    const normalizedKey = normalizeVietnameseText(key);
    if (normalizedKey.includes(normalizedInput) || normalizedInput.includes(normalizedKey)) {
      return factory();
    }
  }
  
  return null;
}

/**
 * List all available templates
 */
export function listAvailableTemplates(): string[] {
  return Object.keys(DECISION_SERVICE_TEMPLATES);
}
