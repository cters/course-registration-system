import { Trash2 } from "lucide-react";
import { Tooltip } from "@shared/ui/tooltip";
import { UseWithdrawClass } from "../model/use-withdraw-class";

export function WithdrawClassButton({ classID }: { classID: string }) {
  const deleteMutattion = UseWithdrawClass(classID);
  return (
    <button onClick={() => deleteMutattion.mutate({ classID })}>
      <Tooltip
        trigger={<Trash2 className="text-red-600 cursor-pointer" size={22} />}
        content="Hủy đăng ký lớp"
      />
    </button>
  );
}
