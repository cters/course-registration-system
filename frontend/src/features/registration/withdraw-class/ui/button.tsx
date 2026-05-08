import { Trash2 } from "lucide-react";
import { Tooltip } from "@shared/ui/tooltip";
import { useWithdrawClass } from "../model/use-withdraw-class";

export function WithdrawClassButton({ classID }: { classID: string }) {
  const deleteMutattion = useWithdrawClass(classID);
  return (
    <button onClick={() => deleteMutattion.mutate({ classID })}>
      <Tooltip
        trigger={<Trash2 className="text-red-600 cursor-pointer" size={22} />}
        content="Hủy đăng ký lớp"
      />
    </button>
  );
}
