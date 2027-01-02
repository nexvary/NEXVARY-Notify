import {useRef,useEffect} from "react"
import {inbox} from "../sdk/typescript/user.js"
import {center} from "../dashboard/components/center.js"
export function Center({token}:{token:string}){
 const host=useRef<HTMLDivElement>(null)
 useEffect(()=>{const element=document.createElement("section");host.current?.replaceChildren(element);center(element,inbox(token),true);return ()=>element.remove()},[token])
 return <div ref={host}/>
}
