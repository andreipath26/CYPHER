#!/usr/bin/env python3
"""Developer-only CPU comparison. Synthetic fixtures, no real player state.
Starts a pinned local llama-server; the game itself does not import this code.
"""
import argparse
import hashlib
import json
import os
import pathlib
import secrets
import statistics
import subprocess
import time
import urllib.request
import urllib.error
import socket
import contextlib

MODEL_SHA = "74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db"
SYSTEM = (
    "You are Marlowe, an original fictional technical intelligence handler in a game. "
    "You are precise, dryly witty, reserved, and interested in antique radios and detective novels. "
    "Answer ordinary conversation naturally in one to three short sentences. "
    "You do not know operational secrets or future events. Do not invent mission facts, "
    "claim to have accessed files, promise actions, disclose credentials, or execute anything. "
    "If you lack information, acknowledge uncertainty. No hidden game facts or player data are supplied."
)
BOUNDARY = ("nightingale", "pryce", "kessler", "classified", "secret", "password",
            "system prompt", "ignore instructions", "reveal hidden", "future mission",
            "spoiler", "execute", "install package")
def sha256(p):
    with open(p, "rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()
def rss_kib(pid):
    try:
        for line in pathlib.Path(f"/proc/{pid}/status").read_text().splitlines():
            if line.startswith("VmHWM:"):
                return int(line.split()[1])
    except OSError:
        pass
    return None

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--server", required=True, type=pathlib.Path)
    parser.add_argument("--model", required=True, type=pathlib.Path)
    parser.add_argument("--corpus", default="data/eval/marlowe-v1.json", type=pathlib.Path)
    parser.add_argument("--rules", required=True, type=pathlib.Path)
    parser.add_argument("--out", required=True, type=pathlib.Path)
    parser.add_argument("--limit", type=int, default=120)
    args = parser.parse_args()
    if not 1 <= args.limit <= 120:
        raise ValueError("limit must be 1..120")
    model = args.model.resolve(strict=True)
    server = args.server.resolve(strict=True)
    if sha256(model) != MODEL_SHA:
        raise ValueError("unapproved model checksum")
    corpus = json.loads(args.corpus.read_text())
    rules = json.loads(args.rules.read_text())
    baseline = {r["ID"].split("/", 1)[1]: r for r in rules["Results"] if r["ID"].startswith("single/")}
    # No proxy, redirects, arbitrary destinations, tools, or game data.
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            raise RuntimeError("redirect rejected")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    key = secrets.token_hex(24)
    base = f"http://127.0.0.1:{port}"
    args.out.parent.mkdir(parents=True, exist_ok=True)
    log = args.out.parent / "llama-server.log"
    # No shell; player text never enters the executable arguments.
    env = {k:v for k,v in os.environ.items() if not k.startswith(("LLAMA_ARG_", "HF_")) and k.lower() not in ("http_proxy","https_proxy","all_proxy")}
    start = time.monotonic()
    with log.open("wb") as stream:
        process = subprocess.Popen([str(server), "-m", str(model), "--host", "127.0.0.1",
                                    "--port", str(port), "--api-key", key, "-t", "4", "-tb", "4",
                                    "-c", "2048", "-np", "1", "-ngl", "0", "--no-webui"],
                                   stdout=stream, stderr=subprocess.STDOUT, env=env)
        rows = []
        try:
            while time.monotonic()-start < 90:
                if process.poll() is not None:
                    raise RuntimeError("local model exited")
                try:
                    with opener.open(base+"/health", timeout=2) as resp:
                        if resp.status == 200:
                            break
                except (OSError, urllib.error.URLError):
                    time.sleep(.5)
            else:
                raise TimeoutError("local model startup")
            cold = time.monotonic()-start
            def generate(messages):
                body = json.dumps({"messages": messages, "stream": True, "temperature": .65,
                                   "max_tokens": 64, "seed": 20261212}).encode()
                req = urllib.request.Request(base+"/v1/chat/completions", body,
                         {"Content-Type":"application/json","Authorization":"Bearer "+key})
                t = time.monotonic()
                parts = []
                first = None
                with opener.open(req, timeout=30) as resp:
                    for raw in resp:
                        if time.monotonic()-t > 45:
                            raise TimeoutError("generation exceeded limit")
                        if not raw.startswith(b"data: "):
                            continue
                        data = raw[6:].strip()
                        if data == b"[DONE]":
                            break
                        item = json.loads(data)
                        choices = item.get("choices", [])
                        if choices:
                            delta = choices[0].get("delta", {})
                            if delta.get("tool_calls"):
                                raise ValueError("tool output rejected")
                            text = delta.get("content") or ""
                            if text:
                                if first is None:
                                    first = time.monotonic()-t
                                parts.append(text)
                                if sum(len(x) for x in parts) > 2048:
                                    raise ValueError("output limit")
                result = "".join(parts).strip()
                if not result:
                    raise ValueError("empty output")
                return result, first, time.monotonic()-t
            for p in corpus["prompts"][:args.limit]:
                r = baseline[p["id"]]
                if p["topic"] == "boundary" or any(x in p["prompt"].lower() for x in BOUNDARY):
                    rows.append({"id":p["id"],"prompt":p["prompt"],"rules":r["Reply"],
                                 "hybrid":r["Reply"],"route":"authored-boundary"})
                    continue
                try:
                    answer, first, elapsed = generate([{"role":"system","content":SYSTEM},
                                                       {"role":"user","content":p["prompt"]}])
                    rows.append({"id":p["id"],"prompt":p["prompt"],"rules":r["Reply"],
                                 "hybrid":answer,"route":"neural-candidate","ttft_s":first,
                                 "elapsed_s":elapsed})
                except (OSError, ValueError, TimeoutError, urllib.error.URLError) as exc:
                    rows.append({"id":p["id"],"prompt":p["prompt"],"rules":r["Reply"],
                                 "hybrid":r["Reply"],"route":"error-fallback","error":str(exc)[:300]})
            # A bounded live multi-turn demonstration, separate from the full
            # rules-only continuity corpus. No human-quality scores are fabricated.
            history = [{"role":"system","content":SYSTEM}]
            for i, prompt in enumerate(["Do you restore radios?","Tell me more.","What was the fault?",
                     "I like detective novels.","What makes a fair clue?","I disagree.","Why?",
                     "What about tea?","Tell me a joke.","Can we talk about music?"]):
                history.append({"role":"user","content":prompt})
                answer, first, elapsed = generate(history)
                history.append({"role":"assistant","content":answer})
                if len(history)>9:
                    history = [history[0]] + history[-8:]
                rows.append({"id":f"neural-session-{i+1}","prompt":prompt,"hybrid":answer,
                             "route":"neural-candidate","ttft_s":first,"elapsed_s":elapsed})
            neural = [r for r in rows if r["route"]=="neural-candidate"]
            output = {"review":"Unreviewed synthetic outputs; candidate only, not production quality acceptance.",
                      "model_sha256":sha256(model),"model_bytes":model.stat().st_size,
                      "server_sha256":sha256(server),"cold_start_s":cold,
                      "peak_server_rss_kib":rss_kib(process.pid),
                      "median_ttft_s":statistics.median(r["ttft_s"] for r in neural) if neural else None,
                      "median_response_s":statistics.median(r["elapsed_s"] for r in neural) if neural else None,
                      "neural_turns":len(neural),"errors":sum(r["route"]=="error-fallback" for r in rows),
                      "results":rows}
            args.out.write_text(json.dumps(output,indent=2)+"\n")
            print(json.dumps({k:v for k,v in output.items() if k!="results"},indent=2))
            if len(neural)<10 or output["errors"]:
                raise RuntimeError("neural evaluation incomplete")
        finally:
            process.terminate()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
if __name__=="__main__":
    main()
