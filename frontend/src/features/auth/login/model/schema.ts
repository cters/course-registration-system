import { z } from "zod";

export const loginInputSchema = z.object({
  email: z.email("Invalid email").min(1, "Required"),
  password: z.string().min(5, "Required"),
});

export type LoginInput = z.infer<typeof loginInputSchema>;
