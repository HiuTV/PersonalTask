import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { decodeTask, label } from "./client.js";

const [original, changed] = JSON.parse(readFileSync(0, "utf8"));
assert.equal(label(decodeTask(original)), "#1 · Check WAN");
console.log("PASS original HTTP 200:", label(original));
assert.equal(changed.task_id, 1);
assert.equal(label(changed), "#undefined · Check WAN");
console.log("Unchecked HTTP 200:", label(changed));
assert.throws(() => decodeTask(changed), /required property 'id'/);
assert.throws(() => decodeTask({...original, id: "1"}), /integer/);
assert.throws(() => decodeTask({...original, status: "closed"}), /allowed values/);
assert.throws(() => decodeTask({...original, due_at: "tomorrow"}), /date-time/);
assert.equal(decodeTask({...original, extra: true}).id, 1);
console.log("PASS runtime rejects missing id, string id, invalid status and date; accepts extra field");
