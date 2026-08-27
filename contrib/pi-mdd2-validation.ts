// @ts-nocheck -- Pi supplies these runtime modules
// Pi extension running mdd2 when writing/editing markdown files, can e.g. be
// installed as project based extension at .pi/extensions/mdd2-validation.ts
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { extname, resolve } from "node:path";
import { truncateTail } from "@earendil-works/pi-coding-agent";

const MAX_OUTPUT_BYTES = 50_000;
const MAX_OUTPUT_LINES = 2_000;

export default function (pi: ExtensionAPI) {
    pi.on("tool_result", async (event, ctx) => {
        if (event.isError || !["edit", "write"].includes(event.toolName)) return;

        const path = (event.input as { path?: unknown }).path;
        if (typeof path !== "string") return;

        const file = resolve(ctx.cwd, path.replace(/^@/, ""));
        if (extname(file).toLowerCase() !== ".md") return;

        const result = await pi.exec("mdd2", [file], { signal: ctx.signal });
        if (result.code === 0) return;

        const output = [result.stdout, result.stderr]
            .filter(Boolean)
            .join("\n")
            .trim();
        const truncated = truncateTail(output || "mdd2 produced no output.", {
            maxBytes: MAX_OUTPUT_BYTES,
            maxLines: MAX_OUTPUT_LINES,
        });
        const suffix = truncated.truncated
            ? "\n\n[mdd2 output was truncated.]"
            : "";
        const message = `mdd2 validation failed for ${file} (exit ${result.code}):\n${truncated.content}${suffix}`;

        return {
            content: [...event.content, { type: "text", text: message }],
            isError: true,
        };
    });
}
