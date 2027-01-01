import {recording} from "../integrations/recorder-studio/recorder.js";
import {notify} from "../sdk/typescript/server.js";
import {readFileSync} from "node:fs";
import assert from "node:assert/strict";
const [session,...jobs] = readFileSync(process.argv[2],"utf8").trim().split("\n");
assert.equal(new Set(jobs).size,3);
const url=process.env.NEXVARY_NOTIFY_URL;
assert.equal(url,"http://127.0.0.1:8082");
const client=notify(process.env);
const send=(state,id,consent=true)=>recording(client,consent,"alice",session,state,id);
for(const job of jobs)assert.equal(await send("segment.saved",job),false);
assert.equal(await send("guardian.alert",session,false),false);
const states=["started","connection.lost","upload.failed","storage.low","battery.low",
              "connection.restored","upload.completed","guardian.alert","stopped","session.completed"];
for(const state of states){
 const id=(state.startsWith("upload")?jobs[0]:session)+":"+state;
 assert(await send(state,id));
 assert(await send(state,id));
}
const headers={Authorization:"Bearer "+process.env.LAB_DEVICE};
const read=()=>fetch(url+"/api/v1/notifications",{headers});
let rows=[];
for(let n=0;n<50;n++){
 rows=await (await read()).json();
 if(rows.length===states.length)break;
 await new Promise(r=>setTimeout(r,100));
}
assert.deepEqual(rows.map(r=>r.kind).sort(),states.map(s=>s==="guardian.alert"?s:"recording."+s).sort());
assert(rows.every(r=>r.resource===session));
assert.equal((await fetch(url+"/api/v1/devices/all",{headers,method:"DELETE"})).status,200);
assert.equal((await read()).status,401);
console.log("PASS JVM timeline input, 3 stable segment jobs, 10 unique inbox events after 20 posts, consent and logout");
