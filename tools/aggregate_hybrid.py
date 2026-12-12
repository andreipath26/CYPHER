#!/usr/bin/env python3
"""Aggregate the full synthetic adapter corpus; prepare blinded human review.
The script never manufactures scores or declares that a human has reviewed it.
"""
import argparse
import csv
import hashlib
import json
import pathlib
import statistics
from collections import Counter

DIMENSIONS = ("consistency", "relevance", "humor", "continuity", "variety", "naturalness", "factual_discipline")

def read(path):
    return json.loads(path.read_text(encoding="utf-8"))

def write(path, value):
    path.write_text(json.dumps(value, indent=2, ensure_ascii=False)+"\n", encoding="utf-8")

def units(corpus):
    out = {}
    for p in corpus["prompts"]:
        out["single-"+p["id"]] = [(p["id"], p["prompt"])]
    for s in corpus["dialogue_sessions"]+corpus["continuous_sessions"]:
        if s["id"] in out:
            raise ValueError("duplicate corpus unit")
        out[s["id"]] = [(str(i), p) for i,p in enumerate(s["prompts"])]
    return out

def aggregate(args):
    corpus=read(args.corpus)
    expected=units(corpus)
    if len(corpus["prompts"])<100 or len(corpus["dialogue_sessions"])<20 or len(corpus["continuous_sessions"])<5:
        raise ValueError("incomplete corpus")
    if any(len(s["prompts"])<30 for s in corpus["dialogue_sessions"]) or any(len(s["prompts"])<200 for s in corpus["continuous_sessions"]):
        raise ValueError("short dialogue corpus")
    rows={}
    shards=set()
    for path in sorted(args.inputs.glob("hybrid-*.json")):
        v=read(path)
        if v["Shards"]!=5 or not 0<=v["Shard"]<5 or v["Shard"] in shards or v["Turns"]!=len(v["Results"]):
            raise ValueError("invalid or duplicate shard: "+str(path))
        shards.add(v["Shard"])
        count=Counter(r["Route"] for r in v["Results"])
        if any(count[k]!=v[name] for k,name in (("neural","Generated"),("fallback","Fallback"),("authored","Authored"))):
            raise ValueError("shard count mismatch")
        for r in v["Results"]:
            key=(r["Session"], r["ID"])
            if key in rows or r["Route"] not in ("neural","fallback","authored") or not r["Delivered"].strip() or not r["Rules"].strip() or r["MS"]<0:
                raise ValueError("bad or duplicate response")
            rows[key]=r
    required={(s,i) for s,ps in expected.items() for i,_ in ps}
    if shards!=set(range(5)) or set(rows)!=required:
        raise ValueError("missing or unexpected corpus rows")
    review=[];key={};all_lat=[];routes=Counter();answers=Counter();rules_answers=Counter()
    for unit,ps in expected.items():
        data=[]
        for i,p in ps:
            r=rows[unit,i]
            if r["Prompt"]!=p:
                raise ValueError("prompt changed")
            data.append(r)
            routes[r["Route"]]+=1
            answers[r["Delivered"]]+=1
            rules_answers[r["Rules"]]+=1
            all_lat.append(r["MS"])
        if sum(bool(r["Reopened"]) for r in data)!=1 or not data[len(data)//2]["Reopened"]:
            raise ValueError("required save/reopen missing")
        order=["rules","hybrid"] if hashlib.sha256(unit.encode()).digest()[0]%2==0 else ["hybrid","rules"]
        key[unit]=dict(zip(("A","B"),order))
        variants={}
        for label,mode in key[unit].items():
            variants[label]=[{"prompt":r["Prompt"],"reply":r["Rules"] if mode=="rules" else r["Delivered"]} for r in data]
        review.append({"unit":unit,"variants":variants})
    args.out.mkdir(parents=True,exist_ok=True)
    latency=sorted(all_lat)
    summary={"corpus_sha256":hashlib.sha256(args.corpus.read_bytes()).hexdigest(),"units":len(expected),"turns":len(rows),
             "routes":dict(routes),"unique_hybrid_replies":len(answers),"unique_rules_replies":len(rules_answers),
             "hybrid_repeated_turns":len(rows)-len(answers),"rules_repeated_turns":len(rows)-len(rules_answers),
             "adapter_median_ms":statistics.median(latency),"adapter_p95_ms":latency[(len(latency)-1)*95//100],
             "human_quality":"NOT REVIEWED; engineering evidence only"}
    write(args.out/"summary.json",summary)
    write(args.out/"blind-review.json",review)
    write(args.out/"review-key.json",key)
    with (args.out/"review-scores.csv").open("w",encoding="utf-8",newline="") as stream:
        writer=csv.writer(stream);writer.writerow(("unit","variant","reviewer",*DIMENSIONS,"notes"))
        for unit in expected:
            for label in ("A","B"):writer.writerow((unit,label,"",*("" for _ in DIMENSIONS),""))
    print(json.dumps(summary,indent=2))

def scores(args):
    key=read(args.key)
    by={}
    with args.scores.open(encoding="utf-8",newline="") as stream:
        for row in csv.DictReader(stream):
            reviewer=row["reviewer"].strip();unit=row["unit"];variant=row["variant"]
            if not reviewer or unit not in key or variant not in key[unit] or not row["notes"].strip():
                raise ValueError("reviewer, unit, variant and notes required")
            vals={d:int(row[d]) for d in DIMENSIONS}
            if any(not 1<=v<=5 for v in vals.values()):
                raise ValueError("ratings must be 1..5")
            r=by.setdefault(reviewer,{})
            if (unit,variant) in r:
                raise ValueError("duplicate rating")
            r[unit,variant]=vals
    required={(u,v) for u,variants in key.items() for v in variants}
    if not by or any(set(r)!=required for r in by.values()):
        raise ValueError("each submitted reviewer must review all units and both variants")
    out={}
    for mode in ("rules","hybrid"):
        med={d:statistics.median(v[d] for r in by.values() for (u,l),v in r.items() if key[u][l]==mode) for d in DIMENSIONS}
        out[mode]={"medians":med,"three_required_medians_met":all(med[d]>=4 for d in ("consistency","relevance","continuity"))}
    print(json.dumps({"reviewers":len(by),"results":out,
          "warning":"Ratings supplied by reviewers; score validation does not certify identity, safety, corpus review, release readiness or full G05 acceptance."},indent=2))

def main():
    p=argparse.ArgumentParser()
    sub=p.add_subparsers(dest="cmd",required=True)
    a=sub.add_parser("aggregate");a.add_argument("--corpus",type=pathlib.Path,default=pathlib.Path("data/eval/marlowe-v1.json"));a.add_argument("--inputs",required=True,type=pathlib.Path);a.add_argument("--out",required=True,type=pathlib.Path)
    s=sub.add_parser("score");s.add_argument("--key",required=True,type=pathlib.Path);s.add_argument("--scores",required=True,type=pathlib.Path)
    args=p.parse_args()
    (aggregate if args.cmd=="aggregate" else scores)(args)
if __name__=="__main__":
    main()
