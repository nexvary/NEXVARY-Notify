import {createRoot} from "react-dom/client"
import {Center} from "./Center"
export function mount(host:HTMLElement,deviceToken:string) {
 const root=createRoot(host)
 root.render(<Center token={deviceToken}/>)
 return ()=>root.unmount()
}
