// Reads the header and first data row from the start of a CSV file, for previewing a column mapping.
export async function readPreview(file: File): Promise<{ header: string[]; sample: string[] }> {
    const text = (await file.slice(0, 256 * 1024).text()).replace(/^﻿/, '');
    const [header = [], sample = []] = parseRows(text, 2);

    return { header, sample };
}

function parseRows(text: string, limit: number): string[][] {
    const rows: string[][] = [];
    let row: string[] = [];
    let cell = '';
    let quoted = false;

    for (let i = 0; i < text.length && rows.length < limit; i++) {
        const char = text[i];

        if (quoted) {
            if (char === '"' && text[i + 1] === '"') {
                cell += '"';
                i++;
            } else if (char === '"') {
                quoted = false;
            } else {
                cell += char;
            }
        } else if (char === '"') {
            quoted = true;
        } else if (char === ',') {
            row.push(cell);
            cell = '';
        } else if (char === '\n' || char === '\r') {
            if (char === '\r' && text[i + 1] === '\n') {
                i++;
            }
            row.push(cell);
            cell = '';
            if (row.some((value) => value !== '')) {
                rows.push(row);
            }
            row = [];
        } else {
            cell += char;
        }
    }

    if (rows.length < limit && (cell !== '' || row.length)) {
        row.push(cell);
        rows.push(row);
    }

    return rows;
}

const emailPattern = /[^\s,;:"'<>()[\]]+@[^\s,;:"'<>()[\]]+\.[^\s,;:"'<>()[\]]+/g;

// Finds every email address in a file, whatever its columns, without duplicates.
export async function readEmails(file: File): Promise<string[]> {
    const found = (await file.text()).match(emailPattern) ?? [];

    return [...new Map(found.map((email) => [email.toLowerCase(), email])).values()];
}
