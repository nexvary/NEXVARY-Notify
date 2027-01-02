import {notify} from "../sdk/typescript/server.js"
if(!await notify(process.env).send({type:"mail.received",userId:"alice",resourceId:"r-ts",id:"ts-demo"}))process.exit(1)
