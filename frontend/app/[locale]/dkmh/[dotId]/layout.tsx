import { RegistrationProvider } from "@entities/registration";

export default function DkmhLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <RegistrationProvider>{children}</RegistrationProvider>;
}
