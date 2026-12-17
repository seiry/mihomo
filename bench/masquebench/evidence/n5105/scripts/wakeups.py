import re, sys, collections
path, mb = sys.argv[1], float(sys.argv[2])
hdr = re.compile(r'^M=(-?\d+) P=(-?\d+) G=(-?\d+) (\w+) ')
wakers = collections.Counter()
woken_on = {}
cross = same = 0
proc_start = 0
parks = 0
pending = None
skip = ('runtime.', 'sync.', 'internal/sync', 'internal/runtime')
def flush(ev):
    global pending
    if ev is None:
        return
    goid, waker_p, frames = ev
    fn = next((f for f in frames if not f.startswith(skip)), frames[0] if frames else '?')
    wakers[fn] += 1
    woken_on[goid] = waker_p
mode = None
cur = None
with open(path) as f:
    for line in f:
        m = hdr.match(line)
        if m:
            if cur is not None:
                flush(cur)
                cur = None
            mode = None
            p, kind = int(m.group(2)), m.group(4)
            if kind != 'StateTransition':
                continue
            if 'ProcID=' in line and 'Idle->Running' in line:
                proc_start += 1
            g = re.search(r'GoID=(\d+) (\S+)->(\S+)', line)
            if not g:
                continue
            goid, a, b = int(g.group(1)), g.group(2), g.group(3)
            if a == 'Waiting' and b == 'Runnable':
                cur = (goid, p, [])
                mode = 'stack'
            elif a == 'Running' and b == 'Waiting':
                parks += 1
            elif a == 'Runnable' and b == 'Running' and goid in woken_on:
                wp = woken_on.pop(goid)
                if wp >= 0 and p >= 0:
                    if wp == p:
                        same += 1
                    else:
                        cross += 1
            continue
        if cur is not None and mode == 'stack':
            s = line.strip()
            if s.startswith('TransitionStack='):
                mode = None
            elif s and not s.startswith('/') and not s.startswith('Stack='):
                cur[2].append(s.split(' @')[0])
    flush(cur)
total = sum(wakers.values())
print(f"wakeups/MB={total/mb:.0f} parks/MB={parks/mb:.0f} P_idle->running/MB={proc_start/mb:.0f} woken_on_other_P={cross/max(cross+same,1):.0%}")
for fn, n in wakers.most_common(12):
    print(f"  {n/mb:7.0f}/MB  {fn}")
