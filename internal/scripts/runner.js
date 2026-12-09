// The connection and approvals only arrive over stdin. Keep the bootstrap
// separate from the user script so neither can shadow the other's bindings.
(async () => {
  if (config.get('disableLogging') !== true) {
    throw Error('BSON Desk requires mongosh 2.4 or later with logging disabled');
  }
  const proc = require('node:process');
  const input = proc.stdin[Symbol.asyncIterator]();
  let buffer = Buffer.alloc(0);
  let offset = 0;
  const read = async () => {
    while (offset === buffer.length) {
      const chunk = await input.next();
      if (chunk.done) throw Error('BSON Desk input closed');
      buffer = chunk.value;
      offset = 0;
    }
    return buffer[offset++];
  };
  globalThis.__BSON_DESK_GATE__ = async (step, done) => {
    await new Promise(resolve => proc.stdout.write('\n\x1e__BSON_DESK_GATE__:' + step + '\n', resolve));
    if (step >= 0 && !done && await read() !== 1) throw Error('BSON Desk step not approved');
  };
  await globalThis.__BSON_DESK_GATE__(-1);
  const data = [];
  for (let b = await read(); b !== 10; b = await read()) data.push(b);
  const target = JSON.parse(Buffer.from(data).toString('utf8'));
  db = await connect(target.URI);
  if (target.Database) db = await db.getSiblingDB(target.Database);
  await load('snapshot.js');
})();
