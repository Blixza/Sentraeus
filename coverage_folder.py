import argparse
import json
import re
from pathlib import Path
from typing import List

def compile_regex_list(lst: List[str]):
    out = []
    for pat in lst:
        if not pat:
            continue
        try:
            out.append(re.compile(pat))
        except re.error as e:
            raise SystemExit(f"Bad regex {pat!r}: {e}")
    return out

def parse_args():
    p = argparse.ArgumentParser(description="Filter go coverprofile: remove lines by regex/substring (mocks, *.pb.go, etc.)")
    p.add_argument("infile", type=Path, help="input coverprofile (coverage.out)")
    p.add_argument("outfile", type=Path, help="output filtered coverprofile")
    p.add_argument("--config", type=Path, help="optional JSON config with exclude_regex and/or exclude_substr")
    p.add_argument("--exclude-regex", action="append", default=[], help="regex to exclude (can repeat)")
    p.add_argument("--exclude-substr", action="append", default=[], help="substring to exclude (can repeat)")
    p.add_argument("--verbose", "-v", action="store_true", help="verbose output")
    return p.parse_args()

def load_config(path: Path):
    if not path:
        return {"exclude_regex": [], "exclude_substr": []}
    if not path.exists():
        raise SystemExit(f"Config {path} not found")
    try:
        cfg = json.loads(path.read_text(encoding="utf-8"))
    except Exception as e:
        raise SystemExit(f"Failed to read config {path}: {e}")
    return {
        "exclude_regex": cfg.get("exclude_regex", []),
        "exclude_substr": cfg.get("exclude_substr", []),
    }

# find the colon that separates path and position: it's the first colon that is followed by a digit
# (this avoids splitting on Windows drive letter "C:")
_SPLIT_RE = re.compile(r"^(?P<path>.*?):(?=\d)")

def extract_path_from_cover_line(line: str) -> str:
    # normalize backslash to forward slash for matching
    line = line.rstrip("\n")
    m = _SPLIT_RE.match(line)
    if not m:
        return ""  # malformed line; return empty path so it won't match excludes normally
    path = m.group("path")
    # normalize slashes for consistent regex/substr checks
    return path.replace("\\", "/")

def main():
    args = parse_args()
    if not args.infile.exists():
        raise SystemExit(f"Input file {args.infile} not found")

    cfg = load_config(args.config) if args.config else {"exclude_regex": [], "exclude_substr": []}
    # defaults
    default_substr = ["/mocks/", "/gateway/"]
    default_regex = [r"\.pb\.go$"]

    substrs = default_substr + cfg.get("exclude_substr", []) + args.exclude_substr
    regex_list = default_regex + cfg.get("exclude_regex", []) + args.exclude_regex
    compiled = compile_regex_list(regex_list)

    total = 0
    kept = 0
    removed = 0
    removed_examples = set()

    with args.infile.open(encoding="utf-8") as fin, args.outfile.open("w", encoding="utf-8") as fout:
        for raw in fin:
            total += 1
            if raw.strip() == "":
                continue

            if raw.startswith("mode:"):
                fout.write(raw)
                kept += 1
                continue

            path = extract_path_from_cover_line(raw)
            if not path:
                # malformed, keep to be safe
                fout.write(raw)
                kept += 1
                continue

            # check substrings first (fast)
            skip = False
            for s in substrs:
                if s and s in path:
                    skip = True
                    removed_examples.add(path)
                    break

            # then regexes
            if not skip:
                for rx in compiled:
                    if rx.search(path):
                        skip = True
                        removed_examples.add(path)
                        break

            if skip:
                removed += 1
                continue
            fout.write(raw)
            kept += 1

    print(f"Processed {total} lines — kept {kept}, removed {removed}")
    if args.verbose:
        print("Example removed paths (up to 20):")
        for p in list(removed_examples)[:20]:
            print("  ", p)

if __name__ == "__main__":
    main()