export type Box = { x: number; y: number; w: number; h: number };

// Boxes are centred on x, with the flow's spine at x = 0.
export function place(box: Box) {
    return { left: `${box.x - box.w / 2}px`, top: `${box.y}px`, width: `${box.w}px`, height: `${box.h}px` };
}
