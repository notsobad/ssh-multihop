# Documentation Standards

## File Naming Conventions

### Root Directory (`/`)
User-facing documentation:
- `README.md` - Project overview and quick start
- `ARCHITECTURE.md` - System architecture (not SIMPLIFIED_ARCHITECTURE.md)
- `SETUID_SUPPORT.md` - Special topic documentation (ALL_CAPS for specific features)
- `CLAUDE.md` - Claude Code project instructions (required file)

### `docs/` Directory
Developer documentation:
- `index.md` - Documentation index (lowercase)
- `api/REFERENCE.md` - API documentation (not NEW-API-REFERENCE.md)
- `guides/<topic>.md` - How-to guides
- `scripts/README.md` - Test scripts documentation

### `docs/archive/` Directory
Historical/temporary documentation:
- `refactor-summary-<date>.md` - Refactor summaries
- `implementation-<feature>-<date>.md` - Implementation summaries
- Naming pattern: `<type>-<description>-YYYY-MM-DD.md`

## Writing Style Guidelines

### Language
- **主要语言：** 文档使用中文编写
- **例外保持英文：** 技术术语、命令、代码、API端点等保持英文
  - 术语示例：SSH, HTTP, REST API, Forward, Context
  - 命令示例：`git commit`, `go build`, `./ssh-multihop daemon`
  - 代码示例：所有代码块中的内容
- **代码注释：** 英文编写（遵循Go惯例）

### Markdown Format

#### Headings
```markdown
# Title (1-3 words)
## Section Name
### Subsection Name
```

#### Code Blocks
```markdown
**Usage:**
\`\`\`bash
command_here
\`\`\`

**Example:**
\`\`\`go
func Example() {
    // code
}
\`\`\`
```

#### Lists
```markdown
- Use dashes for unordered lists
- Second level item
  - Third level item

1. Use numbers for ordered steps
2. Second step
   - Detail for step 2
```

### Document Structure Template
```markdown
# [Feature/Topic Name]

## Overview
[2-3 sentences describing what this is]

## Purpose
[Why this exists, 1-2 sentences]

## Usage/Details
[Main content with examples]

## See Also
- [Related link 1]
- [Related link 2]
```

## Length Guidelines

- **README.md:** 50-100 lines (concise overview)
- **ARCHITECTURE.md:** 100-200 lines (system design)
- **API docs:** As needed (comprehensive)
- **Guides:** 50-150 lines (focused)
- **Archive docs:** Keep as-is (historical record)

## Code Comment Standards

### Philosophy: Documentation Through Comments

Code comments are **documentation**, not redundancy. Focus on accuracy and completeness rather than minimalism.

**Core Principles:**
1. **Accuracy First:** Comments must match code behavior. If they differ, fix the comment.
2. **Explain Why:** Comment on non-obvious decisions, algorithms, and trade-offs.
3. **Document Side Effects:** Mention goroutines, database updates, context usage.
4. **Preserve Value:** Keep comments that aid understanding, even if slightly redundant.

### Package Comments

Every package must have a comment explaining its purpose:

```go
// Package forwarding provides port forwarding implementations.
//
// The package supports four forward types:
//   - LocalListenToRemote: SSH -L (local listen to remote service)
//   - RemoteListenToLocal: SSH -R (remote listen to local service)
//   - RemoteListenToRemote: Remote-to-remote bridging
//   - InlineForwardOrchestrator: Composed forwarding using UDS bridge
//
// Architecture:
// All forwards follow the simplified architecture:
//   - Fail fast on errors (no internal retry logic)
//   - Update database status on errors
//   - ForwardService handles rebuild and recovery
//
// Thread Safety:
// Forward instances are not thread-safe. Use external synchronization
// if calling Start/Stop from multiple goroutines.
package forwarding
```

**Required elements:**
- Package purpose (1-2 sentences)
- Main exported types/functions
- Architecture/pattern notes
- Thread-safety considerations
- Usage examples for complex packages

### Function Comments

Exported functions must have comments:

```go
// Start begins the port forwarding.
//
// This method blocks until the forward is stopped or an error occurs.
// On error, the database status is set to "error" and resources are cleaned up.
//
// Parameters:
//   - ctx: Context for cancellation. Canceling triggers graceful shutdown.
//
// Returns:
//   - error: Non-nil if startup fails or forward encounters error
//
// Side effects:
//   - Opens SSH connections to target hosts
//   - Creates listener (local or remote depending on type)
//   - Launches health monitoring goroutine (15s interval)
//   - Updates database status on errors
//
// The forward runs independently until stopped or error occurs.
func (f *Forward) Start(ctx context.Context) error {
```

**Required elements:**
- What the function does
- Blocking behavior (blocks until X)
- Parameters (especially context usage)
- Return values (especially error conditions)
- Side effects (goroutines, database updates, state changes)

### Type Comments

Structs and interfaces must document purpose and usage:

```go
// ForwardService manages the lifecycle of all port forwards.
//
// The service runs a sync loop every 5 seconds to:
//   - Start new forwards from database
//   - Stop deleted forwards
//   - Rebuild forwards in error state
//
// Thread Safety:
// All methods are thread-safe and can be called concurrently.
//
// Lifecycle:
//   - Created with New()
//   - Started with Start()
//   - Stopped with Stop() or StopWithContext()
type ForwardService struct {
    // Database for persisting forward configurations
    db *db.Database

    // Active forwards indexed by forward ID
    // Protected by forwardsMu
    forwards map[string]*ForwardWrapper
    forwardsMu sync.RWMutex

    // Context for canceling all operations
    ctx    context.Context
    cancel context.CancelFunc

    // Notification channels
    syncDone   chan struct{} // Closed when syncLoop exits
    shutdownCh chan struct{} // Closed when Stop() is called
}
```

**Required elements:**
- Purpose and responsibilities
- Key operations
- Thread-safety guarantees
- Lifecycle management
- Important field comments

### Comment Quality Checklist

When reviewing comments, verify:

✅ **Accuracy:** Comment matches actual code behavior
✅ **Completeness:** Explains parameters, returns, side effects
✅ **Context:** Explains why, not just what
✅ **Non-obvious:** Comments add value beyond reading code

❌ **Avoid:** Comments that just repeat the code
❌ **Avoid:** Outdated comments that don't match implementation
❌ **Avoid:** Vague comments like "do the needful"

### Comment Maintenance Workflow

1. **Code Change First:** When modifying code, update comments immediately
2. **Verification:** After changing code, re-read comments to ensure they still match
3. **Peer Review:** Review comments alongside code in PRs
4. **Periodic Audit:** Quarterly review of comment accuracy

## Review Checklist

Before committing documentation:
- [ ] File name follows naming conventions
- [ ] Language is English (except technical terms)
- [ ] Markdown format follows template
- [ ] Code examples are tested
- [ ] Links are valid
- [ ] Spelling is correct
