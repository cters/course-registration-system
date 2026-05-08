import { Chip } from "./chip";

export function CreditChip({ credits }: { credits: number }) {
  return (
    <Chip variant="credit" size="xl">
      {credits.toFixed(1)}
    </Chip>
  );
}
