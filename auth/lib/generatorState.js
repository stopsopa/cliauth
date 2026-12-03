/**
 * =================
 * Generated from generatorState.ts (node: stripTypeScriptTypes), edit the .ts file
 * =================
 */
import createQueryParams from "./queryparams/core/queryParams.js";
const text = (value)=>({
        default: value,
        encode: (v)=>v,
        decode: (v)=>v
    });
const bool = (value)=>({
        default: value,
        encode: (v)=>v ? "true" : "false",
        decode: (v)=>v === "true" ? true : v === "false" ? false : value
    });
const generatorState = createQueryParams({
    project: text(""),
    script: text(""),
    mode: {
        default: "map",
        encode: (v)=>v,
        decode: (v)=>v === "json" ? "json" : "map"
    },
    username: bool(true),
    password: bool(true),
    usernameEnv: text("USERNAME"),
    passwordEnv: text("PASSWORD"),
    fields: {
        default: [],
        encode: (v)=>v.map((field)=>`${field.name}:${field.env}`).join(","),
        decode: (v)=>v === "" ? [] : v.split(",").map((pair)=>{
                const [name, ...env] = pair.split(":");
                return {
                    name,
                    env: env.join(":")
                };
            })
    }
});
export default generatorState;
export function generatorLink(search, names) {
    const call = new URLSearchParams(search);
    const updates = {
        project: call.get("p") ?? "",
        script: call.get("s") ?? "",
        username: names.includes("username"),
        password: names.includes("password"),
        fields: names.filter((name)=>name !== "username" && name !== "password").map((name)=>({
                name,
                env: name.toUpperCase()
            }))
    };
    return generatorState.apply("", updates);
}
