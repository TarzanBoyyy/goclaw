export function computeBoardAutoScrollDelta(
  bounds: Pick<DOMRect, "left" | "right" | "width">,
  clientX: number,
): number {
  if (bounds.width <= 0) return 0;

  const edge = Math.min(96, Math.max(48, bounds.width * 0.18));
  const speed = 36;

  if (clientX >= bounds.right - edge) return speed;
  if (clientX <= bounds.left + edge) return -speed;
  return 0;
}
