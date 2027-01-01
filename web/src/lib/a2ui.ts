import { z } from "zod";

/**
 * Strict declarative A2UI v1 catalog (11 approved component types).
 * Raw HTML, inline scripts, and arbitrary CSS strings are rejected at parse time.
 */
export const A2UIComponentTypeSchema = z.enum([
  "MetricCard",
  "Sparkline",
  "QuotaBar",
  "StatusTable",
  "ReasoningTrace",
  "DiffViewer",
  "ApprovalCard",
  "LineageGraph",
  "LogTail",
  "ActionBar",
  "Form",
]);

export const A2UINodeSchema = z
  .object({
    id: z.string().min(1).max(128),
    type: A2UIComponentTypeSchema,
    title: z.string().max(200).optional(),
    props: z.record(z.unknown()).default({}),
  })
  .strict();

export const A2UISurfaceSchema = z
  .object({
    protocol: z.literal("a2ui/v1"),
    nodes: z.array(A2UINodeSchema).max(64),
  })
  .strict();

export type A2UISurface = z.infer<typeof A2UISurfaceSchema>;
export type A2UINode = z.infer<typeof A2UINodeSchema>;

export function parseA2UISurface(raw: unknown): A2UISurface | null {
  const parsed = A2UISurfaceSchema.safeParse(raw);
  return parsed.success ? parsed.data : null;
}
