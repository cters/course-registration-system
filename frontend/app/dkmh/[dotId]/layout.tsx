import { RegisteredClassProvider } from "@features/registration/view-registration-classes";

export default function DkmhLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <RegisteredClassProvider>{children}</RegisteredClassProvider>;
}
