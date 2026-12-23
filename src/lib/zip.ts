// Un .zip sencillo y siempre igual: mismos archivos, mismos bytes.
import { crc32, deflateRawSync } from 'node:zlib';
export function zip(archivos: [string, Buffer][]): Buffer {
  const trozos: Buffer[] = [], indice: Buffer[] = []; let en = 0;
  for (const [nombre, datos] of archivos) {
    const n = Buffer.from(nombre, 'utf8'), z = deflateRawSync(datos, { level: 9 }), c = Buffer.alloc(26);
    // Versión 2.0, nombres en UTF-8, método deflate y fecha fija: 1 de enero de 2026
    c.writeUInt16LE(20, 0); c.writeUInt16LE(0x800, 2); c.writeUInt16LE(8, 4); c.writeUInt16LE(0, 6); c.writeUInt16LE((46 << 9) | (1 << 5) | 1, 8); c.writeUInt32LE(crc32(datos), 10); c.writeUInt32LE(z.length, 14); c.writeUInt32LE(datos.length, 18); c.writeUInt16LE(n.length, 22);
    const cab = Buffer.concat([Buffer.from('PK\x03\x04', 'latin1'), c, n]), fin = Buffer.alloc(14); fin.writeUInt32LE(en, 10);
    indice.push(Buffer.concat([Buffer.from('PK\x01\x02', 'latin1'), Buffer.from([20, 0]), c, fin.subarray(0, 14), n])); trozos.push(cab, z); en += cab.length + z.length;
  }
  const i = Buffer.concat(indice), f = Buffer.alloc(22); f.write('PK\x05\x06', 0, 'latin1'); f.writeUInt16LE(archivos.length, 8); f.writeUInt16LE(archivos.length, 10); f.writeUInt32LE(i.length, 12); f.writeUInt32LE(en, 16);
  return Buffer.concat([...trozos, i, f]);
}
