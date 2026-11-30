'use strict';
// Reference for number serialization (K2): reads IEEE 754 binary64 values, little-endian, from stdin and prints
// String(value) for each, one per line. String(number) is Number::toString with radix 10 (ECMA-262), the form
// RFC 8785 requires. Run as a black box by tools/compare; no packages, no file access.
let rest = Buffer.alloc(0);
process.stdin.on('data', (chunk) => {
  const buf = rest.length ? Buffer.concat([rest, chunk]) : chunk;
  const count = buf.length >> 3;
  const lines = new Array(count);
  for (let i = 0; i < count; i++) lines[i] = String(buf.readDoubleLE(i * 8));
  rest = buf.subarray(count * 8);
  if (count && !process.stdout.write(lines.join('\n') + '\n')) {
    process.stdin.pause();
    process.stdout.once('drain', () => process.stdin.resume());
  }
});
process.stdin.on('end', () => {
  if (rest.length) {
    console.error('reference.js: input length is not a multiple of 8');
    process.exitCode = 2;
  }
});
