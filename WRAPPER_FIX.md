# Claude Systemd Wrapper Fix

## Problem Summary
The wrapper was causing sessions to abort due to memory issues:
1. Sessions hitting resource limits and getting OOM killed
2. Other tmux sessions unable to fork due to resource exhaustion
3. Outdated hardcoded Claude version path

## Root Causes

### 1. Missing Hard Memory Limit
- **Before**: Only `MemoryHigh=12G` (soft limit)
- **Issue**: Without `MemoryMax`, sessions could consume all 21GB RAM, triggering system OOM killer

### 2. Limits Too High
- **Before**: `MemoryHigh=12G` on a 21GB system
- **Issue**: 2 sessions = 24GB demand, instant resource exhaustion

### 3. Broken Version Detection
- **Before**: Hardcoded path to `/home/marty/.local/share/claude/versions/2.1.6`
- **Issue**: Path doesn't exist, fallback logic fails because versions directory doesn't exist
- **Actual location**: `/opt/node22/lib/node_modules/@anthropic-ai/claude-code/cli.js`

## The Fix

### New Memory Limits (for 21GB system)
```bash
--property=MemoryHigh=6G   # Throttle at 6GB (slow down, don't kill)
--property=MemoryMax=10G    # Hard limit at 10GB (emergency brake)
```

This provides:
- **Throttling starts**: 6GB per session (3 sessions = 18GB comfortable)
- **Hard stop**: 10GB per session (prevents system lockup)
- **Headroom**: ~1GB for system processes

### Behavior
- **0-6GB**: Normal speed
- **6-10GB**: Progressively throttled (swapping, slower but alive)
- **10GB+**: Hard stop (OOM kill, but only as last resort)

### Fixed Claude Path
```bash
CLAUDE_REAL="/opt/node22/lib/node_modules/@anthropic-ai/claude-code/cli.js"
```

With dynamic fallback that actually works:
```bash
if [[ ! -f "$CLAUDE_REAL" ]]; then
    CLAUDE_BIN=$(which claude 2>/dev/null)
    if [[ -L "$CLAUDE_BIN" ]]; then
        CLAUDE_REAL=$(readlink -f "$CLAUDE_BIN")
    fi
fi
```

## Deployment

```bash
# Copy the fixed wrapper to your bin directory
sudo cp claude-systemd-wrapper /home/marty/.local/bin/claude-systemd-wrapper
sudo chmod +x /home/marty/.local/bin/claude-systemd-wrapper

# Make sure it's in your PATH before the real claude binary
# Add to ~/.bashrc or ~/.zshrc if needed:
export PATH="/home/marty/.local/bin:$PATH"

# Test it
claude --version
```

## Adjusting Limits

If you need different limits based on workload:

### Conservative (more sessions, slower individual performance)
```bash
--property=MemoryHigh=4G
--property=MemoryMax=8G
# Allows 5+ sessions comfortably
```

### Aggressive (fewer sessions, better individual performance)
```bash
--property=MemoryHigh=8G
--property=MemoryMax=14G
# Allows 2-3 sessions with high performance
```

### Current (balanced)
```bash
--property=MemoryHigh=6G
--property=MemoryMax=10G
# Allows 3-4 sessions with good performance
```

## Monitoring

Check current cgroup resource usage:
```bash
# View all claude sessions
systemctl --user list-units 'claude-parent-*'

# Check specific session resources
systemctl --user status claude-parent-<SESSION_ID>

# Monitor slice overall
systemd-cgtop --user
```

## Why This Works

1. **MemoryHigh** = Soft limit (throttling threshold)
   - Kernel starts aggressive reclaim
   - Swapping increases
   - Process slows but survives

2. **MemoryMax** = Hard limit (safety net)
   - Last resort boundary
   - Only triggers if throttling fails
   - Protects system from complete lockup

3. **Gap between limits** (6G → 10G)
   - Gives 4GB of "struggling but alive" space
   - Allows temporary spikes without kills
   - Process can finish current work and clean up

## Alternative: Pure Throttling (No Kills)

If you want zero OOM kills, remove `MemoryMax` entirely:
```bash
--property=MemoryHigh=8G
# No MemoryMax = will never kill, just throttle infinitely
```

**Warning**: This could lead to completely frozen sessions if memory pressure is extreme.
