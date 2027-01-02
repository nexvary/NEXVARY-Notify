import {inbox} from "./components/user.js";
const q=s=>document.querySelector(s);
q("form").onsubmit=async e=>{
 e.preventDefault()
 if(!["localhost","127.0.0.1"].includes(location.hostname))return
 try{q("pre").textContent=JSON.stringify(await inbox(q("input").value)(q("select").value),null,2)}
 catch{q("pre").textContent="Request denied"}
}
