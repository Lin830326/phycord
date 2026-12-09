package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/Lin830326/phycord/internal/engine"
	"github.com/Lin830326/phycord/internal/epistemic"
	"github.com/Lin830326/phycord/internal/mcpserver"
	"github.com/Lin830326/phycord/internal/sandbox"
	psignal "github.com/Lin830326/phycord/internal/signal"
	"github.com/Lin830326/phycord/internal/store"
	"github.com/Lin830326/phycord/internal/vow"
)

type stringListFlag []string

func (s *stringListFlag) String() string { return strings.Join(*s, ",") }
func (s *stringListFlag) Set(val string) error {
	for _, part := range strings.Split(val, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			*s = append(*s, part)
		}
	}
	return nil
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func die(msg string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", msg, err)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stderr, `phycord - 仿生地下空間導航與黏菌座標硬閘門引擎 v3.0（Stigmergy + BioNav + A-Lang Z3）

用法：
  phycord modules    [--workspace .]
  phycord init-run   [--workspace .] --module <name> [--run-id <id>] [--tenant <id>]
  phycord focus      [--workspace .] --module <name> [--run-id <id>]
  phycord sense      [--workspace .] --module <name> [--max-hops 3]
  phycord pending    [--workspace .] --module <name>
  phycord gate       [--workspace .] --run-id <id> --action <action> [flags...]
  phycord mark       [--workspace .] --module <name> [--from-target <src>] --target <target> [--channel safety|latency|integrity|throughput] --symbol <+|-|x|~|!> [--until YYYY-MM-DD] [--note "..."] [--actor "..."] [--human-verified] [--evidence-hash <sha256>] [--epistemic-tier <tier>]
  phycord navigate   [--workspace .] --op <align|advance|fork_branch|gopher_backtrack|landmark_fix|rotate_epoch|seismic_scan> [--module <name>] [--run-id <id>] [--target <t>] [--targets a,b] [flags...]
  phycord note       [--workspace .] --module <name> --content "..."
  phycord verify     [--workspace .] --kind <signal|note> --id <id> [--module <name>] [--approve=true|false] [--actor "..."] [--capability-token <phcap_v1_...>] [--require-signed-vow]
  phycord resolve    [--workspace .] --id <signal-id> --reason "..." [--actor "..."] [--human-verified] [--capability-token <phcap_v1_...>] [--require-signed-vow]
  phycord keygen     [--workspace .] --key-id <id> --role <agent|verifier|human> [--actor "..."]
  phycord sign-vow   [--workspace .] --priv-seed <hex> --key-id <id> [--role <role>] [--tenant <id>] --run-id <id> --module <name> --action <action> [--targets a,b] [--ttl-seconds 300] [--fencing-token 0]
  phycord revoke-vow [--workspace .] [--key-id <id>] [--token-id <num>] --reason "..." [--actor "..."]
  phycord cas-status [--workspace .] [--store-dir .alang-cas]
  phycord mcp        [--workspace .]
  phycord serve      [--workspace .] [--addr 127.0.0.1:8787]`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	subcmd := os.Args[1]
	args := os.Args[2:]

	switch subcmd {
	case "modules":
		fs := flag.NewFlagSet("modules", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		_ = fs.Parse(args)
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		mods, err := eng.ListModules()
		if err != nil {
			die("modules failed", err)
		}
		printJSON(mods)

	case "init-run":
		fs := flag.NewFlagSet("init-run", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		runID := fs.String("run-id", "", "optional run ID")
		tenant := fs.String("tenant", "", "optional tenant ID")
		_ = fs.Parse(args)
		if *module == "" {
			die("--module is required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		run, err := eng.InitRunWithTenant(*module, *runID, *tenant)
		if err != nil {
			die("init-run failed", err)
		}
		printJSON(run)

	case "focus":
		fs := flag.NewFlagSet("focus", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		runID := fs.String("run-id", "", "optional run ID")
		_ = fs.Parse(args)
		if *module == "" {
			die("--module is required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.Focus(*module, *runID)
		if err != nil {
			die("focus failed", err)
		}
		printJSON(res)

	case "sense":
		fs := flag.NewFlagSet("sense", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		maxHops := fs.Int("max-hops", epistemic.DefaultMaxHops, "maximum topology blast-radius hops")
		_ = fs.Parse(args)
		if *module == "" {
			die("--module is required", nil)
		}
		ws, err := sandbox.Open(*wsDir)
		if err != nil {
			die("open workspace failed", err)
		}
		defer ws.Close()
		res, err := psignal.SenseWithTopology(ws, *module, time.Now().UTC(), *maxHops)
		if err != nil {
			die("sense failed", err)
		}
		printJSON(res)

	case "pending":
		fs := flag.NewFlagSet("pending", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		_ = fs.Parse(args)
		if *module == "" {
			die("--module is required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.Pending(*module)
		if err != nil {
			die("pending failed", err)
		}
		printJSON(res)

	case "gate":
		fs := flag.NewFlagSet("gate", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		runID := fs.String("run-id", "", "run ID")
		action := fs.String("action", "", "transition action")
		testsPassed := fs.Bool("tests-passed", false, "tests passed")
		failedTests := fs.Int64("failed-tests", 0, "failed tests count")
		ciGreen := fs.Bool("ci-green", false, "CI green")
		headSHA := fs.Bool("head-sha-matched", false, "HEAD SHA matched")
		humanSignoff := fs.Bool("human-signoff", false, "human signoff")
		verifierAttested := fs.Bool("verifier-attested", false, "verifier attested")
		maintApproved := fs.Bool("maintenance-approved", false, "maintenance approved")
		trafficDrained := fs.Bool("traffic-drained", false, "traffic drained")
		backupVerified := fs.Bool("backup-verified", false, "backup verified")
		snapshotAvail := fs.Bool("snapshot-available", false, "snapshot available")
		deployFailed := fs.Bool("deploy-failed-or-aborted", false, "deploy failed or aborted")
		artifactsValid := fs.Bool("artifacts-valid", false, "generic artifacts valid")
		attempt := fs.Int64("attempt", 1, "attempt count")
		maxAttempts := fs.Int64("max-attempts", 3, "max attempts")
		reqSignoff := fs.Bool("requires-human-signoff", false, "generic requires human signoff")
		var capTokens stringListFlag
		fs.Var(&capTokens, "capability-token", "signed phcap_v1_... capability token (repeatable or comma-separated)")
		requireSignedVow := fs.Bool("require-signed-vow", false, "require signed capability token even without trust store")
		idemKey := fs.String("idempotency-key", "", "idempotency key to prevent duplicate execution")
		var targets stringListFlag
		fs.Var(&targets, "targets", "target names checked for blast-radius red shields (repeatable or comma-separated)")
		paramsJSONStr := fs.String("params-json", "", "JSON object of additional module rule inputs")
		tenant := fs.String("tenant", "", "optional tenant scope ID")
		_ = fs.Parse(args)
		if *runID == "" || *action == "" {
			die("--run-id and --action are required", nil)
		}

		var paramsMap map[string]any
		if strings.TrimSpace(*paramsJSONStr) != "" {
			if err := json.Unmarshal([]byte(*paramsJSONStr), &paramsMap); err != nil {
				die("invalid --params-json", err)
			}
		}

		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.Gate(*runID, *action, engine.GateParams{
			TestsPassed:           *testsPassed,
			FailedTests:           *failedTests,
			CIGreen:               *ciGreen,
			HeadSHAMatched:        *headSHA,
			HumanSignoff:          *humanSignoff,
			VerifierAttested:      *verifierAttested,
			MaintenanceApproved:   *maintApproved,
			TrafficDrained:        *trafficDrained,
			BackupVerified:        *backupVerified,
			SnapshotAvailable:     *snapshotAvail,
			DeployFailedOrAborted: *deployFailed,
			ArtifactsValid:        *artifactsValid,
			Attempt:               *attempt,
			MaxAttempts:           *maxAttempts,
			RequiresHumanSignoff:  *reqSignoff,
			CapabilityTokens:      capTokens,
			RequireSignedVow:      *requireSignedVow,
			IdempotencyKey:        *idemKey,
			Targets:               targets,
			ParamsJSON:            paramsMap,
			TenantID:              *tenant,
		})
		if err != nil {
			if res.Error != "" {
				printJSON(res)
				fmt.Fprintf(os.Stderr, "gate blocked: %v\n", err)
				os.Exit(2)
			}
			die("gate error", err)
		}
		printJSON(res)
		if !res.Ok {
			os.Exit(2)
		}

	case "mark":
		fs := flag.NewFlagSet("mark", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		fromTarget := fs.String("from-target", "", "optional source target for directed pheromone edge")
		target := fs.String("target", "", "target identifier")
		channel := fs.String("channel", "", "optional pheromone channel (safety|latency|integrity|throughput)")
		sym := fs.String("symbol", "", "signal symbol (+, -, x, ~, !)")
		until := fs.String("until", "", "cooldown until YYYY-MM-DD")
		note := fs.String("note", "", "short note")
		actor := fs.String("actor", "agent", "actor name")
		humanVerified := fs.Bool("human-verified", false, "human verified")
		evidenceHash := fs.String("evidence-hash", "", "optional lineage SHA-256 for echo-chamber deduplication")
		epistemicTier := fs.String("epistemic-tier", "", "optional epistemic tier (untrusted|claim|grounded|verified|axiom)")
		_ = fs.Parse(args)
		if *module == "" || *target == "" || *sym == "" {
			die("--module, --target, and --symbol are required", nil)
		}
		ws, err := sandbox.Open(*wsDir)
		if err != nil {
			die("open workspace failed", err)
		}
		defer ws.Close()
		entry, err := psignal.MarkWithOptions(ws, psignal.MarkOptions{
			Module:        *module,
			FromTarget:    *fromTarget,
			Target:        *target,
			Channel:       *channel,
			Symbol:        *sym,
			Until:         *until,
			Note:          *note,
			Actor:         *actor,
			HumanVerified: *humanVerified,
			EvidenceHash:  *evidenceHash,
			EpistemicTier: epistemic.EpistemicTier(strings.TrimSpace(*epistemicTier)),
		}, time.Now().UTC())
		if err != nil {
			die("mark failed", err)
		}
		printJSON(entry)

	case "navigate":
		fs := flag.NewFlagSet("navigate", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		op := fs.String("op", "", "navigate operation (align|advance|fork_branch|gopher_backtrack|landmark_fix|rotate_epoch|seismic_scan)")
		module := fs.String("module", "", "dimension module name")
		runID := fs.String("run-id", "", "run ID")
		target := fs.String("target", "", "primary target node")
		var targets stringListFlag
		fs.Var(&targets, "targets", "target names (repeatable or comma-separated)")
		intentAnchor := fs.String("intent-anchor", "", "intent anchor for deterministic geomagnetic axis")
		branchID := fs.String("branch-id", "", "foraging branch ID")
		orthoDetour := fs.Int64("orthogonal-detour-ppm", 0, "orthogonal detour fraction in [0, 1000000] PPM")
		reverseStep := fs.Bool("reverse-step", false, "reverse step direction along geomagnetic axis")
		stepNoise := fs.Int64("step-noise-ppm", 0, "dead-reckoning noise increment in PPM")
		allowDetour := fs.Bool("allow-detour", false, "allow Spalax obstacle detour")
		promoteBranch := fs.Bool("promote-branch", false, "promote foraging branch to trunk highway on landmark_fix")
		humanSignoff := fs.Bool("human-signoff", false, "human signoff for rotate_epoch")
		var clearGates stringListFlag
		fs.Var(&clearGates, "clear-gates", "gates to clear on rotate_epoch")
		var capTokens stringListFlag
		fs.Var(&capTokens, "capability-token", "signed phcap_v1_... capability token")
		requireSignedVow := fs.Bool("require-signed-vow", false, "require signed capability token")
		maxHops := fs.Int("max-hops", 0, "optional max hops override")
		_ = fs.Parse(args)
		if strings.TrimSpace(*op) == "" {
			die("--op is required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.Navigate(engine.NavigateRequest{
			Op:                  *op,
			Module:              *module,
			RunID:               *runID,
			Target:              *target,
			Targets:             targets,
			IntentAnchor:        *intentAnchor,
			BranchID:            *branchID,
			OrthogonalDetourPPM: *orthoDetour,
			ReverseStep:         *reverseStep,
			StepNoisePPM:        *stepNoise,
			AllowDetour:         *allowDetour,
			PromoteBranch:       *promoteBranch,
			HumanSignoff:        *humanSignoff,
			ClearGates:          clearGates,
			CapabilityTokens:    capTokens,
			RequireSignedVow:    *requireSignedVow,
			MaxHops:             *maxHops,
		})
		if err != nil {
			if res.Error != "" {
				printJSON(res)
				fmt.Fprintf(os.Stderr, "navigate blocked: %v\n", err)
				os.Exit(2)
			}
			die("navigate failed", err)
		}
		printJSON(res)

	case "note":
		fs := flag.NewFlagSet("note", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		module := fs.String("module", "", "dimension module name")
		content := fs.String("content", "", "lesson content")
		_ = fs.Parse(args)
		if *module == "" || strings.TrimSpace(*content) == "" {
			die("--module and --content are required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		n, err := eng.ProposeNote(*module, *content)
		if err != nil {
			die("note failed", err)
		}
		printJSON(n)

	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		kind := fs.String("kind", "signal", "signal or note")
		id := fs.String("id", "", "entry ID")
		module := fs.String("module", "", "module name (required for note)")
		approve := fs.Bool("approve", true, "approve or reject")
		actor := fs.String("actor", "human", "verifier name")
		var capTokens stringListFlag
		fs.Var(&capTokens, "capability-token", "signed capability token (repeatable or comma-separated)")
		requireSignedVow := fs.Bool("require-signed-vow", false, "require signed capability token")
		_ = fs.Parse(args)
		if *id == "" {
			die("--id is required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		switch *kind {
		case "signal":
			entry, err := eng.VerifySignal(*id, *approve, *actor, capTokens, *requireSignedVow)
			if err != nil {
				die("verify signal failed", err)
			}
			printJSON(entry)
		case "note":
			if *module == "" {
				die("--module is required when --kind=note", nil)
			}
			n, err := eng.VerifyNoteWithVow(*module, *id, *approve, *actor, capTokens, *requireSignedVow)
			if err != nil {
				die("verify note failed", err)
			}
			printJSON(n)
		default:
			die("unknown --kind (expected signal or note)", nil)
		}

	case "resolve":
		fs := flag.NewFlagSet("resolve", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		id := fs.String("id", "", "red signal ID to resolve")
		reason := fs.String("reason", "", "resolution explanation (>= 5 chars)")
		actor := fs.String("actor", "human", "resolver name")
		humanVerified := fs.Bool("human-verified", false, "explicit human confirmation")
		var capTokens stringListFlag
		fs.Var(&capTokens, "capability-token", "signed capability token (repeatable or comma-separated)")
		requireSignedVow := fs.Bool("require-signed-vow", false, "require signed capability token")
		_ = fs.Parse(args)
		if *id == "" || strings.TrimSpace(*reason) == "" {
			die("--id and --reason are required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		entry, err := eng.ResolveSignal(*id, *reason, *actor, *humanVerified, capTokens, *requireSignedVow)
		if err != nil {
			die("resolve signal failed", err)
		}
		printJSON(entry)

	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		keyID := fs.String("key-id", "", "unique key ID")
		role := fs.String("role", "", "principal role: agent, verifier, or human")
		actor := fs.String("actor", "", "actor/owner name")
		_ = fs.Parse(args)
		if *keyID == "" || *role == "" {
			die("--key-id and --role are required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		privHex, key, err := eng.VowKeygen(*keyID, vow.PrincipalRole(strings.TrimSpace(*role)), *actor)
		if err != nil {
			die("keygen failed", err)
		}
		printJSON(map[string]any{
			"private_seed_hex": privHex,
			"key":              key,
		})

	case "sign-vow":
		fs := flag.NewFlagSet("sign-vow", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		privSeed := fs.String("priv-seed", "", "Ed25519 private seed hex from keygen")
		keyID := fs.String("key-id", "", "registered key ID")
		role := fs.String("role", "", "principal role (optional; defaults to registered key role)")
		tenant := fs.String("tenant", "", "optional tenant ID")
		runID := fs.String("run-id", "", "run ID")
		module := fs.String("module", "", "dimension module name")
		action := fs.String("action", "", "action name")
		var targets stringListFlag
		fs.Var(&targets, "targets", "target names (repeatable or comma-separated)")
		ttlSec := fs.Int64("ttl-seconds", 300, "token TTL in seconds")
		fenceTok := fs.Uint64("fencing-token", 0, "optional explicit fencing token (0 auto-issues next)")
		_ = fs.Parse(args)
		if *privSeed == "" || *keyID == "" || *runID == "" || *module == "" || *action == "" {
			die("--priv-seed, --key-id, --run-id, --module, and --action are required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.VowSign(
			*privSeed, *keyID, vow.PrincipalRole(strings.TrimSpace(*role)),
			*tenant, *runID, *module, *action, targets, *ttlSec, *fenceTok,
		)
		if err != nil {
			die("sign-vow failed", err)
		}
		printJSON(res)

	case "revoke-vow":
		fs := flag.NewFlagSet("revoke-vow", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		keyID := fs.String("key-id", "", "key ID to revoke")
		tokenID := fs.Uint64("token-id", 0, "token ID to revoke")
		reason := fs.String("reason", "", "revocation reason")
		actor := fs.String("actor", "human", "actor performing revocation")
		_ = fs.Parse(args)
		if (*keyID == "" && *tokenID == 0) || strings.TrimSpace(*reason) == "" {
			die("(--key-id or --token-id) and --reason are required", nil)
		}
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		if err := eng.VowRevoke(*keyID, *tokenID, *reason, *actor); err != nil {
			die("revoke-vow failed", err)
		}
		printJSON(map[string]any{"ok": true, "key_id": *keyID, "token_id": *tokenID, "reason": *reason})

	case "cas-status":
		fs := flag.NewFlagSet("cas-status", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		storeDir := fs.String("store-dir", ".alang-cas", "CAS store relative path")
		_ = fs.Parse(args)
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		res, err := eng.CASStatus(*storeDir)
		if err != nil {
			die("cas-status failed", err)
		}
		printJSON(res)

	case "mcp":
		fs := flag.NewFlagSet("mcp", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		_ = fs.Parse(args)
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		srv := mcpserver.NewServer(engine.NewMultiWorkspaceMCPService(eng))
		if err := srv.ServeStdio(ctx, os.Stdin, os.Stdout); err != nil {
			die("mcp server error", err)
		}

	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		wsDir := fs.String("workspace", ".", "workspace root directory")
		addr := fs.String("addr", "127.0.0.1:8787", "HTTP listen address")
		_ = fs.Parse(args)
		ws, eng := openEngine(*wsDir)
		defer ws.Close()
		handler := mcpserver.NewHTTPHandler(engine.NewMCPService(eng))
		fmt.Fprintf(os.Stderr, "phycord HTTP gate server listening on %s\n", *addr)
		if err := http.ListenAndServe(*addr, handler); err != nil {
			die("http server error", err)
		}

	default:
		usage()
		os.Exit(1)
	}
}

func openEngine(wsDir string) (*sandbox.WorkspaceFS, *engine.Engine) {
	ws, err := sandbox.Open(wsDir)
	if err != nil {
		die("open workspace failed", err)
	}
	st := store.NewFileStore(ws)
	return ws, engine.New(ws, st)
}
