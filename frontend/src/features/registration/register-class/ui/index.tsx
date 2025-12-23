import { Button } from "@shared/ui/button";
import { useRegisterClass } from "../model/use-register-class";
export function RegisterCourseButton() {
  const registerClassMutation = useRegisterClass();

  return <Button>Chọn</Button>;
}
