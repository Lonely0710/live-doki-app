package updater

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"livedoki/internal/atomicfile"
	"livedoki/internal/buildinfo"
)

// Phase describes the current screen of the update window.
type Phase uint8

const (
	PhaseChecking Phase = iota
	PhaseUpToDate
	PhaseAvailable
	PhaseDownloading
	PhaseInstalling
	PhaseReady
	PhaseUnavailable
	PhaseError
)

// ErrorKind distinguishes check vs install failures for localized copy.
type ErrorKind uint8

const (
	ErrorNone ErrorKind = iota
	ErrorCheck
	ErrorInstall
)

// Action represents a user decision from the update window.
type Action string

const (
	ActionOK       Action = "ok"
	ActionCancel   Action = "cancel"
	ActionSkip     Action = "skip"
	ActionLater    Action = "later"
	ActionInstall  Action = "install"
	ActionRelaunch Action = "relaunch"
	ActionRetry    Action = "retry"
	ActionClose    Action = "close"
)

// Release describes a newer signed version returned by a check.
type Release struct {
	Version string
	Notes   string
	Date    time.Time
	Install func(ctx context.Context, progress func(downloaded, total int64)) error
}

// State is an immutable snapshot of an update session rendered by the UI.
type State struct {
	Prompt             int
	Phase              Phase
	CurrentVersion     string
	NewVersion         string
	ReleaseDate        time.Time
	Notes              []Block
	Downloaded         int64
	Total              int64
	AutomaticDownloads bool
	ErrorKind          ErrorKind
	ErrorDetail        string
	DevBuild           bool
	CanRetry           bool
}

// ValidActions returns the actions currently accepted for s.
func (s State) ValidActions() []Action {
	switch s.Phase {
	case PhaseChecking:
		return []Action{ActionCancel}
	case PhaseUpToDate, PhaseUnavailable:
		return []Action{ActionOK}
	case PhaseAvailable:
		return []Action{ActionSkip, ActionLater, ActionInstall}
	case PhaseDownloading:
		return []Action{ActionCancel}
	case PhaseInstalling:
		return nil
	case PhaseReady:
		return []Action{ActionLater, ActionRelaunch}
	case PhaseError:
		if s.CanRetry {
			return []Action{ActionRetry, ActionOK}
		}
		return []Action{ActionOK}
	default:
		return nil
	}
}

type response struct {
	action             Action
	automaticDownloads bool
}

// Session tracks one interactive or background update check lifecycle.
type Session struct {
	m         *Manager
	ctx       context.Context
	cancel    context.CancelFunc
	responses chan response
	onAction  func(s *Session, a Action, autoDownloads bool)

	showMu sync.Mutex

	mu             sync.Mutex
	user           bool
	shown          bool
	ended          bool
	answeredPrompt int
	state          State
	changed        chan struct{}
}

func newSession(m *Manager, user bool) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	return &Session{
		m:         m,
		ctx:       ctx,
		cancel:    cancel,
		responses: make(chan response, 1),
		user:      user,
		changed:   make(chan struct{}),
	}
}

// NewStaticSession creates a standalone session driven directly by tests or
// preview capture tools without starting a Manager or network check.
func NewStaticSession(st State, onAction func(s *Session, a Action, autoDownloads bool)) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	if st.Prompt <= 0 {
		st.Prompt = 1
	}
	return &Session{
		ctx:       ctx,
		cancel:    cancel,
		responses: make(chan response, 1),
		user:      true,
		shown:     true,
		state:     st,
		changed:   make(chan struct{}),
		onAction:  onAction,
	}
}

// Current returns the latest state snapshot and a channel closed on the next update.
func (s *Session) Current() (State, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state, s.changed
}

// Done is closed when the session ends or is canceled.
func (s *Session) Done() <-chan struct{} { return s.ctx.Done() }

// User reports whether the user explicitly requested this check.
func (s *Session) User() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user
}

func (s *Session) isShown() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shown
}

// SetState publishes a new immutable state snapshot to listeners.
func (s *Session) SetState(st State) {
	s.mu.Lock()
	prevPhase := s.state.Phase
	prevRetry := s.state.CanRetry
	st.Prompt = s.state.Prompt
	if prevPhase != st.Phase || prevRetry != st.CanRetry || st.Prompt == 0 {
		st.Prompt++
	}
	s.state = st
	close(s.changed)
	s.changed = make(chan struct{})
	s.mu.Unlock()
}

// Respond submits a user action for the given prompt generation. Only the first
// valid action for a prompt takes effect.
func (s *Session) Respond(prompt int, a Action, automaticDownloads bool) {
	s.mu.Lock()
	valid := prompt == s.state.Prompt && prompt != s.answeredPrompt && slices.Contains(s.state.ValidActions(), a)
	onAction := s.onAction
	if valid {
		s.answeredPrompt = prompt
	}
	s.mu.Unlock()
	if !valid {
		return
	}
	if onAction != nil {
		onAction(s, a, automaticDownloads)
		return
	}
	if a == ActionCancel {
		s.cancel()
		return
	}
	select {
	case s.responses <- response{action: a, automaticDownloads: automaticDownloads}:
	default:
	}
}

// Close cancels and ends the session.
func (s *Session) Close() {
	s.cancel()
	s.mu.Lock()
	s.ended = true
	s.mu.Unlock()
}

func (s *Session) show() {
	s.showMu.Lock()
	defer s.showMu.Unlock()
	s.mu.Lock()
	ended, shown, user := s.ended, s.shown, s.user
	if !ended {
		s.shown = true
	}
	s.mu.Unlock()
	if ended || s.m == nil {
		return
	}
	if !shown {
		if s.m.opts.OpenWindow != nil {
			s.m.opts.OpenWindow(s)
		}
		return
	}
	if user && s.m.opts.FocusWindow != nil {
		s.m.opts.FocusWindow(s)
	}
}

func (s *Session) promote() {
	s.mu.Lock()
	s.user = true
	s.mu.Unlock()
	s.show()
}

func (s *Session) wait() response {
	select {
	case r := <-s.responses:
		return r
	case <-s.ctx.Done():
		return response{action: ActionClose}
	}
}

const stateFileName = "updater.json"

type persistedState struct {
	AutomaticChecks    *bool     `json:"automaticChecks,omitempty"`
	AutomaticDownloads bool      `json:"automaticDownloads,omitzero"`
	SkippedVersion     string    `json:"skippedVersion,omitzero"`
	LastCheck          time.Time `json:"lastCheck,omitzero"`
}

// Options configures a Manager; zero values wire directly to mygo.Updater.
type Options struct {
	Interval           time.Duration
	FirstCheckWait     time.Duration
	DisablePowerResume bool
	Enabled            func() bool
	Check              func(ctx context.Context) (*Release, error)
	Relaunch           func()
	AppVersion         func() string
	IsDev              func() bool
	Now                func() time.Time
	StateDir           func() (string, error)
	OpenWindow         func(*Session)
	FocusWindow        func(*Session)
}

// Manager coordinates scheduled and user-triggered update checks.
type Manager struct {
	opts Options

	loadOnce sync.Once
	mu       sync.Mutex
	file     string
	state    persistedState
	running  bool
	timer    *time.Timer
	failed   time.Time
	launched bool
	session  *Session
	ready    *Release
}

// New constructs a Manager with LiveDoki defaults filled in.
func New(opts Options) *Manager {
	if opts.Interval <= 0 {
		opts.Interval = 24 * time.Hour
	}
	if opts.FirstCheckWait <= 0 {
		opts.FirstCheckWait = 10 * time.Second
	}
	if opts.Enabled == nil {
		opts.Enabled = mygo.Updater.Enabled
	}
	if opts.Check == nil {
		opts.Check = checkMyGo
	}
	if opts.Relaunch == nil {
		opts.Relaunch = mygo.App.Relaunch
	}
	if opts.AppVersion == nil {
		opts.AppVersion = func() string { return buildinfo.Version }
	}
	if opts.IsDev == nil {
		opts.IsDev = mygo.IsDev
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.StateDir == nil {
		opts.StateDir = func() (string, error) { return mygo.App.Path(mygo.PathUserData) }
	}
	return &Manager{opts: opts}
}

func checkMyGo(ctx context.Context) (*Release, error) {
	up, err := mygo.Updater.Check(ctx)
	if err != nil || up == nil {
		return nil, err
	}
	return &Release{
		Version: up.Version,
		Notes:   up.Notes,
		Date:    up.Date,
		Install: installWithFallback(up.Version, up.Install, checkMyGo),
	}, nil
}

// Start begins periodic background update checks when the build supports self-updates.
func (m *Manager) Start() {
	if !m.opts.Enabled() {
		return
	}
	m.load()
	m.mu.Lock()
	m.running = true
	m.mu.Unlock()
	if !m.opts.DisablePowerResume {
		mygo.Power.OnResume(func() { go m.schedule() })
	}
	m.schedule()
}

// Stop cancels any pending timer and active session.
func (m *Manager) Stop() {
	m.mu.Lock()
	m.running = false
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	s := m.session
	m.mu.Unlock()
	if s != nil {
		s.Close()
	}
}

// CheckForUpdates starts a user-initiated check, or brings the active update window forward.
func (m *Manager) CheckForUpdates() {
	go m.begin(true)
}

func (m *Manager) load() {
	m.loadOnce.Do(func() {
		dir, err := m.opts.StateDir()
		if err != nil || dir == "" {
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		m.file = filepath.Join(dir, stateFileName)
		if data, err := os.ReadFile(m.file); err == nil {
			_ = json.Unmarshal(data, &m.state)
		}
	})
}

func (m *Manager) updateState(fn func(*persistedState)) {
	m.load()
	m.mu.Lock()
	fn(&m.state)
	file := m.file
	var data []byte
	if file != "" {
		data, _ = json.MarshalIndent(m.state, "", "  ")
	}
	m.mu.Unlock()
	if file != "" && len(data) > 0 {
		_ = atomicfile.Write(file, append(data, '\n'), 0o644)
	}
}

func (m *Manager) automaticChecks() bool {
	if m.state.AutomaticChecks != nil {
		return *m.state.AutomaticChecks
	}
	return true
}

func (m *Manager) schedule() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	if !m.running || m.session != nil || m.ready != nil || !m.automaticChecks() {
		return
	}
	wait := m.opts.FirstCheckWait
	if m.launched {
		now := m.opts.Now()
		due := nextCheckTime(m.state.LastCheck, m.failed, m.opts.Interval, now)
		wait = max(due.Sub(now), m.opts.FirstCheckWait)
	}
	m.timer = time.AfterFunc(wait, func() { m.begin(false) })
}

func nextCheckTime(last, failed time.Time, interval time.Duration, now time.Time) time.Time {
	if last.After(now) {
		last = now
	}
	due := last.Add(interval)
	if !failed.IsZero() {
		if retry := failed.Add(min(interval, time.Hour)); retry.After(due) {
			due = retry
		}
	}
	return due
}

func (m *Manager) begin(user bool) {
	m.load()
	m.mu.Lock()
	if s := m.session; s != nil {
		m.mu.Unlock()
		if user {
			s.promote()
		}
		return
	}
	if !user && m.ready != nil {
		m.mu.Unlock()
		return
	}
	s := newSession(m, user)
	m.session = s
	m.launched = true
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.mu.Unlock()
	m.run(s)
}

func (m *Manager) end(s *Session) {
	m.mu.Lock()
	if m.session == s {
		m.session = nil
	}
	m.mu.Unlock()
	s.Close()
	m.schedule()
}

func (m *Manager) run(s *Session) {
	defer m.end(s)
	curVer := m.opts.AppVersion()

	if !m.opts.Enabled() {
		if s.User() {
			s.SetState(State{
				Phase:          PhaseUnavailable,
				CurrentVersion: curVer,
				DevBuild:       m.opts.IsDev(),
			})
			s.show()
			s.wait()
		}
		return
	}

	m.mu.Lock()
	ready := m.ready
	m.mu.Unlock()
	if ready != nil {
		m.offerRelaunch(s, ready)
		return
	}

	for {
		s.SetState(State{
			Phase:          PhaseChecking,
			CurrentVersion: curVer,
		})
		if s.User() {
			s.show()
		}
		r, err := m.opts.Check(s.ctx)
		if s.ctx.Err() != nil {
			return
		}
		if err != nil {
			m.mu.Lock()
			m.failed = m.opts.Now()
			m.mu.Unlock()
			if !s.User() {
				return
			}
			s.SetState(State{
				Phase:          PhaseError,
				CurrentVersion: curVer,
				ErrorKind:      ErrorCheck,
				ErrorDetail:    err.Error(),
				CanRetry:       true,
			})
			s.show()
			if s.wait().action == ActionRetry {
				continue
			}
			return
		}

		m.mu.Lock()
		m.failed = time.Time{}
		m.mu.Unlock()
		checkedAt := m.opts.Now()
		m.updateState(func(st *persistedState) {
			st.LastCheck = checkedAt
		})

		if r == nil {
			if s.User() {
				s.SetState(State{
					Phase:          PhaseUpToDate,
					CurrentVersion: curVer,
				})
				s.show()
				s.wait()
			}
			return
		}

		m.mu.Lock()
		skipped := m.state.SkippedVersion == r.Version
		autoDownload := m.state.AutomaticDownloads
		m.mu.Unlock()

		if !s.User() {
			if skipped {
				return
			}
			if autoDownload {
				m.install(s, r, false)
				return
			}
		}

		s.SetState(State{
			Phase:              PhaseAvailable,
			CurrentVersion:     curVer,
			NewVersion:         r.Version,
			ReleaseDate:        r.Date,
			Notes:              ParseMarkdown(r.Notes),
			AutomaticDownloads: autoDownload,
		})
		s.show()
		resp := s.wait()
		if resp.action == ActionClose {
			return
		}
		m.updateState(func(st *persistedState) {
			st.AutomaticDownloads = resp.automaticDownloads
			if resp.action == ActionSkip {
				st.SkippedVersion = r.Version
			}
		})
		if resp.action == ActionInstall {
			m.install(s, r, true)
		}
		return
	}
}

func (m *Manager) install(s *Session, r *Release, autoRelaunch bool) {
	curVer := m.opts.AppVersion()
	s.SetState(State{
		Phase:          PhaseDownloading,
		CurrentVersion: curVer,
		NewVersion:     r.Version,
	})
	err := r.Install(s.ctx, func(downloaded, total int64) {
		if s.ctx.Err() != nil {
			return
		}
		if total > 0 && downloaded >= total {
			s.SetState(State{
				Phase:          PhaseInstalling,
				CurrentVersion: curVer,
				NewVersion:     r.Version,
				Downloaded:     downloaded,
				Total:          total,
			})
			return
		}
		s.SetState(State{
			Phase:          PhaseDownloading,
			CurrentVersion: curVer,
			NewVersion:     r.Version,
			Downloaded:     downloaded,
			Total:          total,
		})
	})
	if s.ctx.Err() != nil {
		return
	}
	if err != nil {
		if s.User() || s.isShown() {
			s.SetState(State{
				Phase:          PhaseError,
				CurrentVersion: curVer,
				NewVersion:     r.Version,
				ErrorKind:      ErrorInstall,
				ErrorDetail:    err.Error(),
				CanRetry:       false,
			})
			s.show()
			s.wait()
		}
		return
	}
	m.mu.Lock()
	m.ready = r
	m.mu.Unlock()
	if autoRelaunch {
		m.opts.Relaunch()
		return
	}
	if s.User() || s.isShown() {
		m.offerRelaunch(s, r)
	}
}

func (m *Manager) offerRelaunch(s *Session, r *Release) {
	s.SetState(State{
		Phase:          PhaseReady,
		CurrentVersion: m.opts.AppVersion(),
		NewVersion:     r.Version,
	})
	s.show()
	if s.wait().action == ActionRelaunch {
		m.opts.Relaunch()
	}
}
