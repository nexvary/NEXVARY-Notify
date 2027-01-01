import {recording} from "../integrations/recorder-studio/recorder.js"
import {notify} from "../sdk/typescript/server.js"
import assert from "node:assert/strict"
const sender=notify(process.env)
for(const state of ["started","upload.completed","upload.completed","stopped"])assert(await recording(sender,true,"alice","s1",state,"test-"+state))
assert(!await recording(sender,false,"alice","s2","started","private"))
assert(!await recording(sender,true,"alice","s2","segment.saved","segment"))
