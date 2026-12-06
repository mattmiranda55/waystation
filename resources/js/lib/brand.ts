export const shades = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950] as const;

// Lightness is fixed per shade so text on primary keeps its contrast whatever hue a company picks.
const lightness = [0.97, 0.94, 0.88, 0.8, 0.71, 0.62, 0.54, 0.47, 0.4, 0.34, 0.25];
const chromaScale = [0.12, 0.25, 0.5, 0.75, 0.95, 1, 1, 0.92, 0.82, 0.72, 0.6];

function linear(channel: number) {
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
}

function toOklch(hex: string) {
    const value = Number.parseInt(hex.slice(1), 16);
    const [r, g, b] = [(value >> 16) & 255, (value >> 8) & 255, value & 255].map((channel) => linear(channel / 255));

    const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
    const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
    const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);

    const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
    const bAxis = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;

    return { chroma: Math.hypot(a, bAxis), hue: (Math.atan2(bAxis, a) * 180) / Math.PI };
}

export function isHex(value: string) {
    return /^#[0-9a-f]{6}$/i.test(value);
}

export function brandPalette(hex: string) {
    const { chroma, hue } = toOklch(hex);

    return Object.fromEntries(
        shades.map((shade, index) => [
            shade,
            `oklch(${lightness[index]} ${(chroma * chromaScale[index]).toFixed(3)} ${hue.toFixed(1)})`,
        ]),
    ) as Record<(typeof shades)[number], string>;
}

export function brandVariables(hex: string, dark: boolean) {
    const palette = brandPalette(hex);
    const variables: Record<string, string> = {};
    for (const shade of shades) {
        variables[`--ui-color-primary-${shade}`] = palette[shade];
    }
    variables['--ui-primary'] = dark ? palette[400] : palette[700];

    return variables;
}

// Only the shades go on <html>: :root and .dark already pick --ui-primary from them there.
export function applyBrand(hex: string | null) {
    const style = document.documentElement.style;
    const palette = hex ? brandPalette(hex) : null;

    for (const shade of shades) {
        if (palette) {
            style.setProperty(`--ui-color-primary-${shade}`, palette[shade]);
        } else {
            style.removeProperty(`--ui-color-primary-${shade}`);
        }
    }
}
