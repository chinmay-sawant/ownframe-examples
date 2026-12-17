package ui

import (
	"context"
	"sync"
	"time"

	"github.com/chinmay-sawant/ownframe-examples/git-client/gitcli"
)

const (
	// logPageSize is the first page and every page after it. The next page
	// starts loading once the view passes pageLoadAtPercent of what is loaded.
	logPageSize       = 100
	pageLoadAtPercent = 50
	uiQueueCap        = 32
)

// jobKind is one worker request.
type jobKind uint8

const (
	jobLoad jobKind = iota
	jobFetch
	jobPoll
	jobPage
	jobDetail
	jobWTDetail
	jobStage
	jobUnstage
	jobStageAll
	jobUnstageAll
	jobDiscard
	jobDiscardAll
	jobStageHunk
	jobUnstageHunk
	jobDiscardHunk
	jobCommit
	jobScope
	jobStashList
	jobStashApply
	jobStashPop
	jobStashDrop
	jobBlame
	jobCompare
	jobCherryPick
	jobRevert
	jobTagCreate
	jobTagDelete
	jobPatchCopy
	jobPatchSave
)

// job is one request for the git worker.
type job struct {
	kind      jobKind
	gen       uint64
	rev       string
	skip      int
	path      string
	patch     string
	message   string
	staged    bool
	untracked bool
	amend     bool
	// base, merge, and upstream are jobScope. rev is that job's head.
	base     string
	merge    bool
	upstream string
	// histPath and pickaxe limit history reloads. name is a tag name.
	// left and right are the refs for a branch compare.
	histPath string
	pickaxe  string
	name     string
	left     string
	right    string
}

// result is one answer from the git worker.
type result struct {
	kind      jobKind
	gen       uint64
	hash      string
	cmd       string
	ms        int64
	status    gitcli.Status
	commits   []gitcli.Commit
	branches  []gitcli.Branch
	detail    gitcli.Detail
	diffs     []gitcli.FileDiff
	staged    bool
	committed bool
	scope     gitcli.ScopeStats
	stashes   []gitcli.Stash
	stashOK   bool
	blame     []gitcli.BlameLine
	file      string
	compare   gitcli.Compare
	patch     string
	saved     string
	left      string
	right     string
	err       error
}

// worker runs git calls off the UI loop. One job runs at a time and answers
// arrive on out for the page loop to apply.
type worker struct {
	repo *gitcli.Repo

	mu           sync.Mutex
	queue        []job
	busy         bool
	closed       bool
	cancelDetail context.CancelFunc
	detailRev    string

	wake chan struct{}
	stop chan struct{}
	done chan struct{}
	out  chan result
}

func newWorker(ctx context.Context, repo *gitcli.Repo) *worker {
	w := &worker{
		repo: repo,
		wake: make(chan struct{}, 1),
		stop: make(chan struct{}),
		done: make(chan struct{}),
		out:  make(chan result, uiQueueCap),
	}

	go w.run(ctx)

	return w
}

// post queues a job and drops superseded queued work. It never blocks.
func (w *worker) post(j job) bool {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()

		return false
	}

	switch j.kind {
	case jobDetail:
		if w.cancelDetail != nil {
			if w.detailRev == j.rev {
				w.mu.Unlock()

				return true
			}

			w.cancelDetail()
		}

		sameQueued := false
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != jobDetail {
				kept = append(kept, q)

				continue
			}

			if q.rev == j.rev {
				sameQueued = true
			}
		}

		if !sameQueued {
			kept = append(kept, j)
		}

		w.queue = kept
	case jobPoll:
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != jobPoll {
				kept = append(kept, q)
			}
		}

		kept = append(kept, j)
		w.queue = kept
	case jobWTDetail:
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != jobWTDetail {
				kept = append(kept, q)
			}
		}

		kept = append(kept, j)
		w.queue = kept
	case jobScope:
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != jobScope {
				kept = append(kept, q)
			}
		}

		kept = append(kept, j)
		w.queue = kept
	case jobStashList, jobBlame, jobCompare, jobPatchCopy, jobPatchSave:
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != j.kind {
				kept = append(kept, q)
			}
		}

		kept = append(kept, j)
		w.queue = kept
	case jobLoad, jobFetch:
		kept := make([]job, 0, len(w.queue)+1)
		for _, q := range w.queue {
			if q.kind != jobLoad && q.kind != jobFetch && q.kind != jobPoll && q.kind != jobPage {
				kept = append(kept, q)
			}
		}

		kept = append(kept, j)
		w.queue = kept
	default:
		w.queue = append(w.queue, j)
	}

	w.mu.Unlock()

	select {
	case w.wake <- struct{}{}:
	default:
	}

	return true
}

// idle reports that no job is queued or running.
func (w *worker) idle() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return len(w.queue) == 0 && !w.busy
}

// close stops the worker and reports whether it joined within budget.
func (w *worker) close(budget time.Duration) bool {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()

		return true
	}

	w.closed = true
	w.mu.Unlock()
	close(w.stop)

	select {
	case <-w.done:
		return true
	case <-time.After(budget):
		return false
	}
}

// run executes queued jobs one at a time.
func (w *worker) run(ctx context.Context) {
	defer close(w.done)

	for {
		select {
		case <-w.stop:
			return
		case <-w.wake:
		}

		for {
			j, ok := w.pop()
			if !ok {
				break
			}

			jobCtx := ctx
			var cancel context.CancelFunc
			if j.kind == jobDetail {
				jobCtx, cancel = context.WithCancel(ctx)
				w.mu.Lock()
				w.cancelDetail = cancel
				w.detailRev = j.rev
				w.mu.Unlock()
			}

			w.emit(w.exec(jobCtx, j))

			if cancel != nil {
				cancel()
				w.mu.Lock()
				w.cancelDetail = nil
				w.detailRev = ""
				w.mu.Unlock()
			}

			w.mu.Lock()
			w.busy = false
			w.mu.Unlock()
		}
	}
}

// pop takes the next job and marks the worker busy.
func (w *worker) pop() (job, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.queue) == 0 {
		return job{}, false
	}

	j := w.queue[0]
	w.queue = w.queue[1:]
	w.busy = true

	return j, true
}

// emit sends one answer unless the worker is stopping.
func (w *worker) emit(r result) {
	select {
	case w.out <- r:
	case <-w.stop:
	}
}

// exec performs one worker request with ctx.
func (w *worker) exec(ctx context.Context, j job) result {
	switch j.kind {
	case jobLoad, jobFetch:
		return w.load(ctx, j)
	case jobPoll:
		return w.poll(ctx, j)
	case jobPage:
		return w.page(ctx, j)
	case jobDetail:
		return w.show(ctx, j)
	case jobWTDetail:
		return w.wtDetail(ctx, j)
	case jobScope:
		return w.scope(ctx, j)
	case jobStashList:
		return w.stashList(ctx, j)
	case jobBlame:
		return w.blame(ctx, j)
	case jobCompare:
		return w.compareJob(ctx, j)
	case jobPatchCopy, jobPatchSave:
		return w.patch(ctx, j)
	case jobStage, jobUnstage, jobStageAll, jobUnstageAll, jobDiscard, jobDiscardAll,
		jobStageHunk, jobUnstageHunk, jobDiscardHunk, jobCommit,
		jobStashApply, jobStashPop, jobStashDrop, jobCherryPick, jobRevert,
		jobTagCreate, jobTagDelete:
		return w.mutate(ctx, j)
	default:
		return result{kind: j.kind}
	}
}

// poll reads only the working tree status. The UI compares it with the loaded
// status and starts a full reload only when it changed.
func (w *worker) poll(ctx context.Context, j job) result {
	start := time.Now()

	st, err := w.repo.Status(ctx)

	return result{
		kind:   jobPoll,
		gen:    j.gen,
		cmd:    "git status",
		ms:     millisSince(start),
		status: st,
		err:    err,
	}
}

// load reads status, the first history page, and branches.
func (w *worker) load(ctx context.Context, j job) result {
	start := time.Now()

	if j.kind == jobFetch {
		if err := w.repo.Fetch(ctx); err != nil {
			return result{kind: j.kind, gen: j.gen, cmd: "git fetch", ms: millisSince(start), err: err}
		}
	}

	cmd := "refresh"
	if j.kind == jobFetch {
		cmd = "git fetch"
	}

	return w.snapshot(ctx, j, cmd, start)
}

// logOpts is the history query for one load or page job.
func logOpts(j job) gitcli.LogOptions {
	return gitcli.LogOptions{
		Max:     logPageSize,
		Skip:    j.skip,
		Path:    j.histPath,
		Pickaxe: j.pickaxe,
	}
}

// snapshot reads status, the first history page, and branches.
func (w *worker) snapshot(ctx context.Context, j job, cmd string, start time.Time) result {
	st, err := w.repo.Status(ctx)
	if err != nil {
		return result{kind: j.kind, gen: j.gen, cmd: "git status", ms: millisSince(start), err: err}
	}

	commits, err := w.repo.Log(ctx, logOpts(j))
	if err != nil {
		return result{kind: j.kind, gen: j.gen, cmd: "git log", ms: millisSince(start), err: err}
	}

	branches, err := w.repo.Branches(ctx)
	if err != nil {
		return result{kind: j.kind, gen: j.gen, cmd: "git for-each-ref", ms: millisSince(start), err: err}
	}

	return result{
		kind:     j.kind,
		gen:      j.gen,
		cmd:      cmd,
		ms:       millisSince(start),
		status:   st,
		commits:  commits,
		branches: branches,
	}
}

// mutate runs one working tree or history write and reloads the snapshot.
func (w *worker) mutate(ctx context.Context, j job) result {
	start := time.Now()

	var (
		cmd string
		err error
	)

	switch j.kind {
	case jobStage:
		cmd = "git add"
		err = w.repo.Stage(ctx, j.path)
	case jobUnstage:
		cmd = "git reset"
		err = w.repo.Unstage(ctx, j.path)
	case jobStageAll:
		cmd = "git add"
		err = w.repo.Stage(ctx, ".")
	case jobUnstageAll:
		cmd = "git reset"
		err = w.repo.Unstage(ctx, ".")
	case jobDiscard:
		cmd = "git discard"
		err = w.repo.Discard(ctx, j.path, j.untracked)
	case jobDiscardAll:
		cmd = "git restore"
		err = w.repo.DiscardAll(ctx)
	case jobStageHunk:
		cmd = "git apply"
		err = w.repo.ApplyPatch(ctx, j.patch, false)
	case jobUnstageHunk:
		cmd = "git apply"
		err = w.repo.ApplyPatch(ctx, j.patch, true)
	case jobDiscardHunk:
		cmd = "git apply"
		err = w.repo.DiscardHunk(ctx, j.patch)
	case jobCommit:
		cmd = "git commit"
		err = w.repo.Commit(ctx, j.message, j.amend)
	case jobStashApply:
		cmd = "git stash apply"
		err = w.repo.StashApply(ctx, j.rev)
	case jobStashPop:
		cmd = "git stash pop"
		err = w.repo.StashPop(ctx, j.rev)
	case jobStashDrop:
		cmd = "git stash drop"
		err = w.repo.StashDrop(ctx, j.rev)
	case jobCherryPick:
		cmd = "git cherry-pick"
		err = w.repo.CherryPick(ctx, j.rev)
	case jobRevert:
		cmd = "git revert"
		err = w.repo.Revert(ctx, j.rev)
	case jobTagCreate:
		cmd = "git tag"
		err = w.repo.CreateTag(ctx, j.name, j.rev)
	case jobTagDelete:
		cmd = "git tag"
		err = w.repo.DeleteTag(ctx, j.name)
	}

	if err != nil {
		return result{kind: j.kind, gen: j.gen, cmd: cmd, ms: millisSince(start), err: err}
	}

	res := w.snapshot(ctx, j, cmd, start)
	if res.err != nil {
		return res
	}

	if j.kind == jobCommit {
		res.committed = true
	}

	if j.kind == jobStashApply || j.kind == jobStashPop || j.kind == jobStashDrop {
		stashes, err := w.repo.Stashes(ctx)
		if err != nil {
			return result{kind: j.kind, gen: j.gen, cmd: cmd, ms: millisSince(start), err: err}
		}

		res.stashes = stashes
		res.stashOK = true
	}

	return res
}

// wtDetail reads the diff of one working tree file.
func (w *worker) wtDetail(ctx context.Context, j job) result {
	start := time.Now()

	var (
		files []gitcli.FileDiff
		err   error
	)

	if !j.staged && j.untracked {
		files, err = w.repo.DiffUntracked(ctx, j.path)
	} else {
		files, err = w.repo.Diff(ctx, gitcli.DiffOptions{Staged: j.staged, Path: j.path})
	}

	return result{
		kind:   j.kind,
		hash:   j.path,
		staged: j.staged,
		cmd:    "git diff",
		ms:     millisSince(start),
		diffs:  files,
		err:    err,
	}
}

// page reads the next history page.
func (w *worker) page(ctx context.Context, j job) result {
	start := time.Now()

	commits, err := w.repo.Log(ctx, logOpts(j))

	return result{
		kind:    j.kind,
		gen:     j.gen,
		cmd:     "git log",
		ms:      millisSince(start),
		commits: commits,
		err:     err,
	}
}

// show reads one commit's full detail and changed files.
func (w *worker) show(ctx context.Context, j job) result {
	start := time.Now()

	detail, err := w.repo.Show(ctx, j.rev)
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}

		return result{kind: j.kind, hash: j.rev, cmd: "git show", ms: millisSince(start), err: err}
	}

	diffs, err := w.repo.Diff(ctx, gitcli.DiffOptions{Commit: j.rev})
	if err != nil && ctx.Err() != nil {
		err = ctx.Err()
	}

	return result{
		kind:   j.kind,
		hash:   j.rev,
		cmd:    "git show",
		ms:     millisSince(start),
		detail: detail,
		diffs:  diffs,
		err:    err,
	}
}

func millisSince(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}

// stashList reads the stash reflog.
func (w *worker) stashList(ctx context.Context, j job) result {
	start := time.Now()
	list, err := w.repo.Stashes(ctx)

	return result{
		kind:    jobStashList,
		cmd:     "git stash list",
		ms:      millisSince(start),
		stashes: list,
		stashOK: err == nil,
		err:     err,
	}
}

// blame reads line authors for one file.
func (w *worker) blame(ctx context.Context, j job) result {
	start := time.Now()
	lines, err := w.repo.Blame(ctx, j.rev, j.path)

	return result{
		kind:  jobBlame,
		hash:  j.rev,
		file:  j.path,
		cmd:   "git blame",
		ms:    millisSince(start),
		blame: lines,
		err:   err,
	}
}

// compareJob reads one symmetric branch range.
func (w *worker) compareJob(ctx context.Context, j job) result {
	start := time.Now()
	cmp, err := w.repo.Compare(ctx, j.left, j.right)

	return result{
		kind:    jobCompare,
		cmd:     "git diff",
		ms:      millisSince(start),
		compare: cmp,
		left:    j.left,
		right:   j.right,
		err:     err,
	}
}

// patch copies or saves one commit as a mailbox patch.
func (w *worker) patch(ctx context.Context, j job) result {
	start := time.Now()
	if j.kind == jobPatchSave {
		path, err := w.repo.SavePatch(ctx, j.rev)

		return result{
			kind:  j.kind,
			hash:  j.rev,
			cmd:   "git format-patch",
			ms:    millisSince(start),
			saved: path,
			err:   err,
		}
	}

	text, err := w.repo.FormatPatch(ctx, j.rev)

	return result{
		kind:  j.kind,
		hash:  j.rev,
		cmd:   "git format-patch",
		ms:    millisSince(start),
		patch: text,
		err:   err,
	}
}

// scope reads one branch or merge comparison. It stays off the mutate path.
func (w *worker) scope(ctx context.Context, j job) result {
	start := time.Now()
	stats, err := w.repo.Scope(ctx, gitcli.ScopeRequest{
		Base:     j.base,
		Head:     j.rev,
		Merge:    j.merge,
		Upstream: j.upstream,
	})

	return result{
		kind:  jobScope,
		gen:   j.gen,
		cmd:   "git log",
		ms:    millisSince(start),
		scope: stats,
		err:   err,
	}
}
