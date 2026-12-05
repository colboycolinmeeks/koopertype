// A JavaScript sample
import { readFile } from 'node:fs/promises';

const re = /ab+c/gi;
let count = 0x1f;

/* block
   comment */
export async function load(name) {
	const text = await readFile(`${name}.txt`, "utf8");
	return text.split('\n').filter((l) => re.test(l) && l !== null).map(l => l.length + count);
}
