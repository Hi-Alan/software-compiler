package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The T2 runtime session (task T12a): the Go process management that turns a
// target's declared runtime section into a live service the scenarios can
// drive. Every command and URL comes from the target manifest; this file
// knows the mechanics — start, probe, reset, substitute, stop — and names no
// toolchain.

const (
	readyTimeout = 30 * time.Second
	readyPollGap = 250 * time.Millisecond
	// The tail of the service log a failure report prints, in lines.
	serviceLogTail = 40
)

// runtimeSession is one live T2 session against a compiled artifact subtree.
type runtimeSession struct {
	target  *render2.Target
	rt      *render2.RuntimeDesc
	workDir string // the target's artifact subtree
	port    string
	// repo is the repository root the runner works from ({{ .Repo }}). In
	// image mode it is mounted read-only at /repo so a prepare step can
	// reference checkout-resident assets without the runner naming tools.
	repo string

	// vars accumulate the prepare phase's save_output values (a minted
	// token); per-scenario saves live in the scenario-local map and merge
	// over these for substitution.
	vars map[string]string

	auth *render2.RuntimeAuth

	// local-mode service process and its log
	serviceCmd *exec.Cmd
	logMutex   sync.Mutex
	logBuffer  bytes.Buffer

	// image-mode container
	container string
}

// runtimePrerequisite reports whether a failed start is the environment
// missing a declared tool rather than the generated service failing to run.
//
// Only these two forms qualify: exec.ErrNotFound (the command itself is absent,
// e.g. docker in image mode) and errVerifyToolMissing (the runner's own PATH
// probe for a declared command). A migration that fails, a start command that
// crashes, and a service that never becomes ready are failures: they are the
// artifact's behaviour, not the environment's gap.
func runtimePrerequisite(err error) bool {
	return errors.Is(err, exec.ErrNotFound) || errors.Is(err, errVerifyToolMissing)
}

// newRuntimeSession allocates a session for a target whose Runtime section is
// non-nil, picking a free localhost port for the {{ .Port }} placeholder.
func newRuntimeSession(target *render2.Target, workDir string) (*runtimeSession, error) {
	if target.Runtime == nil {
		return nil, fmt.Errorf("target %s declares no runtime; it cannot host behavioral scenarios", target.Name)
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	repo, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return &runtimeSession{
		target:  target,
		rt:      target.Runtime,
		workDir: workDir,
		port:    port,
		repo:    repo,
		vars:    map[string]string{},
		auth:    target.Runtime.Auth,
	}, nil
}

func freePort() (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := fmt.Sprintf("%d", listener.Addr().(*net.TCPAddr).Port)
	listener.Close()
	return port, nil
}

// scenarioAppliesTo reports whether a scenario is declared for this session's
// target, and — when it is not — the reason to record in the skip report.
//
// The skip is decided *before* the scenario runs and is counted as a skip, not
// a pass: T12a's convention is that a check which did not execute is never
// reported as one that did, and silently running a scenario whose seeds were
// filtered away would assert against an empty database and turn a missing
// declaration into a red that reads like a product defect.
func (s *runtimeSession) scenarioAppliesTo(scenario *scenarioFile) (bool, string) {
	if scenario.appliesTo(s.target.Name) {
		return true, ""
	}
	return false, fmt.Sprintf("scenario %q declares targets: [%s]; target %q is not among them",
		scenario.Name, strings.Join(scenario.Targets, ", "), s.target.Name)
}

// prepareStepsFor filters a phase's steps down to the ones declared for this
// session's target. A step with no `targets:` applies everywhere, so a target
// whose runtime section predates the field is unaffected.
func (s *runtimeSession) prepareStepsFor(steps []render2.RuntimeStep) []render2.RuntimeStep {
	out := make([]render2.RuntimeStep, 0, len(steps))
	for _, step := range steps {
		if step.AppliesTo(s.target.Name) {
			out = append(out, step)
		}
	}
	return out
}

// start runs the prepare phase, then the start command, then waits for
// readiness. Every phase failure carries the service log tail so the report
// shows what the service itself said — a start failure with no service log
// is a runner bug, not a diagnosis.
func (s *runtimeSession) start() error {
	// Prepare: one-shot commands, run to completion before the service
	// starts. In image mode each step is its own container over the same
	// mounted subtree, so filesystem state persists across the steps.
	for i, step := range s.prepareStepsFor(s.rt.Prepare) {
		if _, err := s.runOneShot(step.Run, step.SaveOutput); err != nil {
			return fmt.Errorf("prepare step %d (%s) failed: %v", i, step.Run, err)
		}
	}
	if s.rt.Image != "" {
		if err := s.startInImage(); err != nil {
			return err
		}
	} else {
		if err := s.startOnHost(); err != nil {
			return err
		}
	}
	if err := s.awaitReady(); err != nil {
		return err
	}
	return nil
}

func (s *runtimeSession) startOnHost() error {
	cmd := exec.Command("/bin/sh", "-c", s.startCommand())
	cmd.Dir = s.workDir
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start command (%s) failed: %v", s.rt.Start, err)
	}
	s.serviceCmd = cmd
	go s.captureLog(stdout)
	return nil
}

func (s *runtimeSession) startInImage() error {
	name := fmt.Sprintf("scc-behavior-%d", os.Getpid())
	args := []string{
		"run", "-d", "--rm", "--name", name,
		"-v", s.workDir + ":/app", "-w", "/app",
		"-v", s.repo + ":/repo:ro",
		"-p", "127.0.0.1:" + s.port + ":" + s.port,
		s.rt.Image, "sh", "-c", s.expandInContainer(s.rt.Start),
	}
	cmd := exec.Command("docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("container start (%s) failed: %v\n%s", strings.Join(args, " "), err, tailOf(stderr.String()))
	}
	s.container = name
	return nil
}

// startCommand renders the target's start command. Two placeholders exist:
// {{ .Port }} (the allocated port) and {{ .Repo }} (the repository root the
// runner works from, mounted read-only at /repo in image mode) — the second
// is what lets a prepare step wire a path repository from the checkout into
// the generated app without the runner naming any tool.
func (s *runtimeSession) startCommand() string {
	return s.expand(s.rt.Start)
}

// readyURL renders the target's ready URL with the same placeholders.
func (s *runtimeSession) readyURL() string {
	return s.expand(s.rt.ReadyURL)
}

func (s *runtimeSession) expand(text string) string {
	return s.expandWith(text, s.repo)
}

// expandInContainer is the image-mode variant of expand: inside a container
// the repository root is the read-only /repo mount — the host path does not
// exist there, and a path repository wired with it would fail inside the
// very container the manifest prepared it for.
func (s *runtimeSession) expandInContainer(text string) string {
	return s.expandWith(text, "/repo")
}

// expandWith renders the placeholders the runner owns. Three exist:
// {{ .Port }} (the allocated port), {{ .Repo }} (the repository root),
// and {{ .APIPrefix }} (the target's transport mount).
//
// The prefix is read from the target's own transport section rather than
// spelled into the manifest, because a probe URL that names its prefix
// literally stops measuring anything the moment the routes move: the probe
// only requires *some* HTTP status, so a hard-coded path answering 404 from
// the framework's own router keeps the readiness gate green while the real
// mount is never touched.
func (s *runtimeSession) expandWith(text, repo string) string {
	text = strings.ReplaceAll(text, "{{ .Port }}", s.port)
	text = strings.ReplaceAll(text, "{{ .Repo }}", repo)
	return strings.ReplaceAll(text, "{{ .APIPrefix }}", s.apiPrefix())
}

// apiPrefix is the target's mount prefix in the form a URL path wants it.
// TransportURL owns that normalisation — the trailing-slash trim and the
// empty-prefix case live there and are not restated here, so a root-mounted
// target expands to "...:{{ .Port }}/customers" and never to a double slash.
func (s *runtimeSession) apiPrefix() string {
	if s.target == nil {
		return ""
	}
	return s.target.TransportURL("")
}

// awaitReady polls the ready URL until it answers with any HTTP status. A
// generated API answers an unauthenticated probe with 401 — any response
// proves the HTTP kernel is up; requiring 2xx would wait forever for a
// service that is already healthy.
func (s *runtimeSession) awaitReady() error {
	url := s.readyURL()
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(readyTimeout)
	for {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("service never became ready within %s (%s): %v\nservice log tail:\n%s",
				readyTimeout, url, err, s.logTail())
		}
		if s.serviceCmd != nil && s.serviceCmd.ProcessState != nil {
			return fmt.Errorf("service exited before becoming ready\nservice log tail:\n%s", s.logTail())
		}
		time.Sleep(readyPollGap)
	}
}

// reset restores the declared clean state before each scenario.
func (s *runtimeSession) reset() error {
	for i, step := range s.prepareStepsFor(s.rt.Reset) {
		if _, err := s.runOneShot(step.Run, ""); err != nil {
			return fmt.Errorf("reset step %d (%s) failed: %v", i, step.Run, err)
		}
	}
	// The database is gone; the session variables that referenced its rows
	// must go with it, or the next scenario would replay stale ids into
	// fresh tables.
	s.vars = map[string]string{}
	return nil
}

// stop tears the service down: SIGTERM to the host process, or the container
// teardown in image mode. It is idempotent and safe to defer.
func (s *runtimeSession) stop() {
	if s.container != "" {
		_ = exec.Command("docker", "rm", "-f", s.container).Run()
		s.container = ""
	}
	if s.serviceCmd != nil && s.serviceCmd.Process != nil {
		_ = s.serviceCmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = s.serviceCmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = s.serviceCmd.Process.Kill()
		}
		s.serviceCmd = nil
	}
}

// runOneShot executes one runtime command to completion. In image mode each
// command is its own container over the mounted subtree; on the host it is a
// plain shell command. The toolchain-missing probe is the same honest skip
// check the T1 verify runner uses.
func (s *runtimeSession) runOneShot(commandLine, saveAs string) (string, error) {
	if s.rt.Image != "" {
		commandLine = s.expandInContainer(commandLine)
	} else {
		commandLine = s.expand(commandLine)
	}
	if token := firstToken(commandLine); token != "" {
		if _, lookErr := exec.LookPath(token); lookErr != nil {
			if s.rt.Image == "" {
				probe := exec.Command("/bin/sh", "-c", "command -v "+shellQuote(token))
				probe.Dir = s.workDir
				if probeErr := probe.Run(); probeErr != nil {
					return "", fmt.Errorf("%w: %s", errVerifyToolMissing, token)
				}
			}
		}
	}
	var stdout, stderr bytes.Buffer
	if s.rt.Image != "" {
		cmd := exec.Command("docker", "run", "--rm",
			"-v", s.workDir+":/app", "-w", "/app",
			"-v", s.repo+":/repo:ro",
			s.rt.Image, "sh", "-c", commandLine)
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%v\n%s", err, tailOf(stderr.String()))
		}
	} else {
		cmd := exec.Command("/bin/sh", "-c", commandLine)
		cmd.Dir = s.workDir
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%v\n%s", err, tailOf(stderr.String()))
		}
	}
	out := strings.TrimSpace(stdout.String())
	if saveAs != "" && out != "" {
		// The last non-empty line is what a token-minting command prints.
		lines := strings.Split(out, "\n")
		s.vars[saveAs] = strings.TrimSpace(lines[len(lines)-1])
	}
	return out, nil
}

func (s *runtimeSession) captureLog(r io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			s.logMutex.Lock()
			s.logBuffer.Write(buf[:n])
			s.logMutex.Unlock()
		}
		if err != nil {
			return
		}
	}
}

func (s *runtimeSession) logTail() string {
	s.logMutex.Lock()
	defer s.logMutex.Unlock()
	return tailOf(s.logBuffer.String())
}

// runScenario executes one scenario file's steps against the live session.
// Before it runs, the declared reset restores the clean state — and because
// a database reset destroys the subjects and tokens the prepare phase minted,
// prepare re-runs with it (its steps are idempotent by declaration: the env
// copy, the dependency install and the migrations are no-ops on the second
// pass; the subject mint is genuinely re-executed). After the run, the saved
// variables are gone with the rows they pointed at.
func (s *runtimeSession) runScenario(scenario *scenarioFile, contract *wire.Contract) error {
	if len(s.rt.Reset) > 0 {
		if err := s.reset(); err != nil {
			return fmt.Errorf("reset before scenario %q: %w", scenario.Name, err)
		}
		for i, step := range s.prepareStepsFor(s.rt.Prepare) {
			if _, err := s.runOneShot(step.Run, step.SaveOutput); err != nil {
				return fmt.Errorf("re-prepare step %d (%s) after reset: %v", i, step.Run, err)
			}
		}
		// The scenario's own prepare: sample-scoped seeds the scenario's
		// assertions depend on (e.g. rows whose created_at sits in specific
		// reporting windows — data no HTTP POST can express). Running them
		// here keeps the seed scoped to the one scenario that reads it. A
		// step may name the targets it belongs to, so one scenario can carry
		// a different seed per target.
		for i, step := range s.prepareStepsFor(scenario.Prepare) {
			if _, err := s.runOneShot(step.Run, step.SaveOutput); err != nil {
				return fmt.Errorf("scenario prepare step %d (%s): %v", i, step.Run, err)
			}
		}
	}
	scenarioVars := map[string]string{}
	for _, step := range scenario.Steps {
		if err := s.runScenarioStep(step, scenarioVars, contract); err != nil {
			return fmt.Errorf("scenario %q: %w\nservice log tail:\n%s", scenario.Name, err, s.logTail())
		}
	}
	return nil
}

// runScenarioStep performs one request and judges its expectations.
// Substitution reads the merged session+scenario view; saves write back into
// the caller's per-scenario map — writing into the merged copy would drop
// the variable the moment this step returns.
func (s *runtimeSession) runScenarioStep(step scenarioStep, vars map[string]string, contract *wire.Contract) error {
	all := mergeVars(s.vars, vars)
	method := strings.ToUpper(step.Request.Method)
	url := strings.TrimSpace(substituteVars(step.Request.Path, all))
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://127.0.0.1:" + s.port + url
	}
	var bodyReader io.Reader
	bodyText, bodyErr := step.requestBody(all)
	if bodyErr != nil {
		return fmt.Errorf("encode request body: %w", bodyErr)
	}
	if bodyText != "" {
		bodyReader = strings.NewReader(bodyText)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if bodyText != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range step.Request.Headers {
		req.Header.Set(key, substituteVars(value, all))
	}
	if role := step.Request.AsRole; role != "" {
		if s.auth == nil {
			return fmt.Errorf("step requests role %q but the target declares no runtime auth", role)
		}
		template, ok := s.auth.Roles[role]
		if !ok {
			return fmt.Errorf("role %q is outside the target's declared role set (declared: %s) — the closed set, fail closed",
				role, strings.Join(sortedVarNames(s.auth.Roles), ", "))
		}
		req.Header.Set(s.auth.Header, substituteVars(template, all))
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s failed: %v\nservice log tail:\n%s", method, url, err, s.logTail())
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode != step.Expect.Status && !step.Expect.statusMatches(resp.StatusCode) {
		return fmt.Errorf("request %s %s (role %q) returned %d, want %s\nresponse: %s",
			method, url, step.Request.AsRole, resp.StatusCode, expectStatusText(step.Expect), tailOf(string(rawBody)))
	}
	// The body assertions (S5-B): raw-text contains/absent, judged before the
	// JSON decode so a non-JSON response (the export's streamed CSV) carries
	// the same closed-set discipline as a JSON one.
	for _, needle := range step.Expect.BodyContains {
		if !strings.Contains(string(rawBody), needle) {
			return fmt.Errorf("request %s %s: response body must contain %q\nresponse: %s", method, url, needle, tailOf(string(rawBody)))
		}
	}
	for _, needle := range step.Expect.BodyAbsent {
		if strings.Contains(string(rawBody), needle) {
			return fmt.Errorf("request %s %s: response body must not contain %q\nresponse: %s", method, url, needle, tailOf(string(rawBody)))
		}
	}

	// The JSON decode only runs when a JSON-shaped assertion or a save needs
	// it — a CSV body is not a decode failure, it is simply not JSON.
	needsJSON := len(step.Expect.JSON) > 0 || step.Expect.Keyset != nil || len(step.Save) > 0
	var decoded any
	if needsJSON && len(rawBody) > 0 {
		if err := json.Unmarshal(rawBody, &decoded); err != nil {
			return fmt.Errorf("response body is not JSON: %v", err)
		}
	}
	if len(step.Expect.JSON) > 0 {
		if err := assertJSONExpectations(decoded, substituteExpectations(step.Expect.JSON, all)); err != nil {
			return fmt.Errorf("request %s %s: %w\nresponse: %s", method, url, err, tailOf(string(rawBody)))
		}
	}
	if ks := step.Expect.Keyset; ks != nil {
		want, err := resolveWireKeyset(contract, ks.Equals)
		if err != nil {
			return err
		}
		got, err := objectKeysOf(decoded, ks.Path)
		if err != nil {
			return fmt.Errorf("request %s %s: %w\nresponse: %s", method, url, err, tailOf(string(rawBody)))
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			return fmt.Errorf("request %s %s: response key set at %q = %v, wire contract %s = %v — missing keys and extra keys are both failures",
				method, url, ks.Path, got, ks.Equals, want)
		}
	}
	for name, path := range step.Save {
		got, present, err := jsonLookup(decoded, path)
		if err != nil || !present {
			return fmt.Errorf("save %q: json path %q is absent from the response", name, path)
		}
		switch value := got.(type) {
		case float64:
			vars[name] = trimFloat(value)
		case string:
			vars[name] = value
		default:
			return fmt.Errorf("save %q: json path %q is not a scalar", name, path)
		}
	}
	return nil
}

func trimFloat(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	return fmt.Sprintf("%v", f)
}

// expectStatusText renders the declared status expectation for failure
// reports.
func expectStatusText(e scenarioExpect) string {
	if e.Status != 0 {
		return fmt.Sprintf("%d", e.Status)
	}
	parts := make([]string, 0, len(e.StatusIn))
	for _, s := range e.StatusIn {
		parts = append(parts, fmt.Sprintf("%d", s))
	}
	return "one of " + strings.Join(parts, "/")
}

// mergeVars layers the scenario-local saves over the session prepares. The
// prepares stay visible (a token minted once serves every scenario); the
// per-scenario saves are session-scoped by the reset that precedes them.
func mergeVars(session, local map[string]string) map[string]string {
	out := make(map[string]string, len(session)+len(local))
	for k, v := range session {
		out[k] = v
	}
	for k, v := range local {
		out[k] = v
	}
	return out
}
