#!/usr/bin/env bash
# Rule Management UI - Implementation Checklist
# Run this to verify all files are in place

echo "🔍 Verifying Rule Management UI Implementation..."
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Counter
total=0
found=0

check_file() {
  local file="$1"
  local desc="$2"
  
  ((total++))
  
  if [ -f "$file" ]; then
    echo -e "${GREEN}✓${NC} $desc"
    ((found++))
  else
    echo -e "${RED}✗${NC} $desc ($file)"
  fi
}

echo "📁 Page Components:"
check_file "/root/course-registration-system/rule-management-ui/app/rules/\[id\]/edit/page.tsx" "Rule Editor Page"

echo ""
echo "📁 Container & Layout Components:"
check_file "/root/course-registration-system/rule-management-ui/components/rules/RuleEditorContainer.tsx" "RuleEditorContainer"
check_file "/root/course-registration-system/rule-management-ui/components/rules/RuleEditorPanel.tsx" "RuleEditorPanel"
check_file "/root/course-registration-system/rule-management-ui/components/rules/RuleMetadataForm.tsx" "RuleMetadataForm"

echo ""
echo "📁 Editor Components:"
check_file "/root/course-registration-system/rule-management-ui/components/editor/EditorToolbar.tsx" "EditorToolbar"
check_file "/root/course-registration-system/rule-management-ui/components/editor/JdmEditorWrapper.tsx" "JdmEditorWrapper"
check_file "/root/course-registration-system/rule-management-ui/components/editor/ValidationSidebar.tsx" "ValidationSidebar"

echo ""
echo "📁 Modal & Toast Components:"
check_file "/root/course-registration-system/rule-management-ui/components/modals/PublishConfirmModal.tsx" "PublishConfirmModal"
check_file "/root/course-registration-system/rule-management-ui/components/modals/ErrorModal.tsx" "ErrorModal"
check_file "/root/course-registration-system/rule-management-ui/components/modals/SuccessToast.tsx" "SuccessToast"

echo ""
echo "📁 State Management:"
check_file "/root/course-registration-system/rule-management-ui/lib/store/ruleStore.ts" "Zustand Store"

echo ""
echo "📁 API Client:"
check_file "/root/course-registration-system/rule-management-ui/lib/api/ruleApiClient.ts" "API Client"

echo ""
echo "📁 Utilities:"
check_file "/root/course-registration-system/rule-management-ui/lib/utils/debounce.ts" "Debounce Utility"

echo ""
echo "📁 Type Definitions:"
check_file "/root/course-registration-system/rule-management-ui/lib/types/jdm-editor.interface.ts" "Type Definitions"

echo ""
echo "📁 Documentation:"
check_file "/root/course-registration-system/rule-management-ui/IMPLEMENTATION_COMPLETE.md" "Implementation Guide"

echo ""
echo "═══════════════════════════════════════════════════════"
echo -e "${GREEN}✓ Status: $found/$total files present${NC}"
echo "═══════════════════════════════════════════════════════"

if [ $found -eq $total ]; then
  echo ""
  echo "🎉 All components are in place!"
  echo ""
  echo "📝 Next steps:"
  echo "  1. Install dependencies: pnpm install"
  echo "  2. Build project: pnpm build"
  echo "  3. Start dev server: pnpm dev"
  echo "  4. Implement backend /api/rules endpoints"
  echo "  5. Add unit tests"
  echo ""
  exit 0
else
  echo ""
  echo "⚠️  Some files are missing. Please create them."
  exit 1
fi
