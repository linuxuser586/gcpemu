package cli

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"groundfog.dev/internal/ca"
	"groundfog.dev/internal/config"
	"groundfog.dev/internal/emu"
	"groundfog.dev/internal/frontend"
	"groundfog.dev/internal/instance"
	"groundfog.dev/internal/lanbind"
	"groundfog.dev/internal/link"
	"groundfog.dev/internal/loopback"
	"groundfog.dev/internal/netplane"
	"groundfog.dev/internal/registryrelay"
	emuruntime "groundfog.dev/internal/runtime"
	"groundfog.dev/internal/trust"
	"groundfog.dev/internal/vmrelay"
)

// doctorCmd implements FR-CORE-007: check the host and print fixes.
func (o *rootOpts) doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check container runtime, ports, CA trust, disk, arch and credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := o.load(cmd.Flags())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			problems := 0
			report := func(ok bool, what, fix string) {
				mark := "ok  "
				if !ok {
					mark = "FAIL"
					problems++
				}
				fmt.Fprintf(out, "[%s] %s\n", mark, what)
				if !ok && fix != "" {
					fmt.Fprintf(out, "       fix: %s\n", fix)
				}
			}

			checkPlatform(report, runtime.GOOS, runtime.GOARCH)
			inContainer := emuruntime.InContainer()
			cl, det, rtErr := emuruntime.Locate()
			checkRuntimeDetection(out, report, det, rtErr)
			hasRuntime := rtErr == nil
			facts := emuruntime.ContainerizedFacts{Setting: cfg.Containerized, Markers: inContainer, Runtime: hasRuntime}
			if hasRuntime {
				facts.Found, facts.Self = cl.SelfFound(), cl.Self()
			}
			ctr := checkContainerized(out, facts)
			// hostRuntime: a runtime whose host network is this host's,
			// for a relay container there.
			hostRuntime := false
			if hasRuntime {
				info, infoErr := cl.Info(cmd.Context())
				vm, known := checkVMRelay(cmd.Context(), out, cl, info)
				hostRuntime = known && !vm && cl.Self() == ""
				if cl.Self() != "" && infoErr != nil {
					fmt.Fprintf(out, "[--  ] VM runtime: undetermined (cannot read the runtime's info: %v)\n", infoErr)
				} else if cl.Self() != "" {
					checkVMRuntime(cmd.Context(), out, cl, cfg, info)
				}
				if infoErr == nil {
					checkRuntimeArch(out, runtime.GOOS, machineArch(), info.Arch)
					checkCPUSet(report, runtime.GOOS, info)
				}
				found, err := findAbandoned(cmd.Context(), cl)
				checkAbandoned(out, found, err)
				checkEviction(cmd.Context(), out, cl, cfg)
			}

			live := checkLive(cfg)
			running := live.state == stateLive
			if running {
				fmt.Fprintf(out, "[ok  ] instance %q is running; skipping port checks\n", cfg.Instance)
			} else {
				switch live.state {
				case stateUnconfirmed:
					fmt.Fprintf(out, "[--  ] %v; the %s here may be left behind\n", live.err, instance.EndpointsFile)
				case stateLeftBehind:
					fmt.Fprintf(out, "[--  ] %v; start replaces the %s left behind\n", live.err, instance.EndpointsFile)
				}
				for _, n := range portNames(cfg) {
					p := cfg.Port(n)
					if p == 0 {
						continue
					}
					pr := probePort(cfg.Bind, p)
					if n == "ar" && pr.err != nil && hasRuntime {
						holder := registryRelayHolder(cmd.Context(), cl, cfg, p)
						if holder.ours {
							fmt.Fprintf(out, "[ok  ] port %s (ar) is held by %s, a Registry relay a previous run left; start removes it first\n", pr.addr, holder.name)
							continue
						}
						checkPort(out, report, runtime.GOOS, n, p, pr)
						reportRegistryPortHolder(out, holder, p, forwardsHostNetwork(det.Endpoint))
						continue
					}
					checkPort(out, report, runtime.GOOS, n, p, pr)
					if n == "dns" {
						checkDNSUDP(out, report, cfg.Bind, strconv.Itoa(p))
					}
				}
			}

			checkLANBind(out, report, cfg, running, hasRuntime, hostRuntime, ctr)
			if running {
				checkUnpublished(out, cfg)
				checkBuildDaemon(report, cfg)
				checkRegistryRelay(out, report, cfg)
				checkVMRelayProbe(report, cfg)
				checkLinks(out, report, cfg)
				checkExternal(report, cfg)
				checkDNSForwarding(out, cfg)
			}
			checkHostOnly(out, cfg, runtime.GOOS, inContainer, running)
			if !inContainer {
				checkResolver(out, cfg)
			}

			dir := cfg.InstanceDir()
			if err := os.MkdirAll(dir, 0o700); err != nil {
				report(false, "data dir "+dir+" writable", err.Error())
			} else {
				if free, err := freeGiB(dir); err == nil {
					report(free >= 2, fmt.Sprintf("disk: %d GiB free in %s", free, dir), "free at least 2 GiB (container images and Postgres data)")
				}
			}

			caPath := filepath.Join(dir, ca.CertFile)
			if pemBytes, err := os.ReadFile(caPath); err == nil {
				fmt.Fprintf(out, "[ok  ] Instance CA present at %s\n", caPath)
				checkCATrust(out, cfg.Instance, pemBytes, inContainer, socketTarget(det.Endpoint))
			} else {
				fmt.Fprintln(out, "[--  ] Instance CA not created yet (created on first start)")
			}

			checkPublicRoots(out, trust.PublicRootsSource(), bytes.Count(trust.PublicRoots(), []byte("-----BEGIN CERTIFICATE-----")))
			checkForeignCreds(out, report)

			if problems > 0 {
				return fmt.Errorf("%d problem(s) found", problems)
			}
			fmt.Fprintln(out, "all checks passed")
			return nil
		},
	}
}

// checkLinks reports each link of the running Instance: its state, and
// whether the other Instance answers over it and at which protocol
// version (ADR 0027). A link the other Instance only connects in on is
// reported, not failed, and so is a warning, which this side cannot verify.
func checkLinks(out io.Writer, report func(bool, string, string), cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	c.http.Timeout = 30 * time.Second
	b, err := c.get("/_emu/v1/links/status")
	if err != nil {
		return
	}
	var r struct{ Links []link.Status }
	_ = json.Unmarshal(b, &r)
	for _, l := range r.Links {
		switch {
		case l.Reachable:
			report(true, fmt.Sprintf("link %q: %s, reachable, protocol version %d", l.Name, l.State, l.Version), "")
		case l.State == link.StateBroken:
			report(false, fmt.Sprintf("link %q: broken", l.Name), l.Error)
		case l.InboundOnly:
			report(true, fmt.Sprintf("link %q: %s, inbound only (%s)", l.Name, l.State, l.Error), "")
		default:
			report(false, fmt.Sprintf("link %q: %s, not reachable: %s", l.Name, l.State, l.Error),
				"start the other Instance with --link-bind, or unpair and pair again if its address or CA changed")
		}
		if l.Warning != "" {
			fmt.Fprintf(out, "[WARN] link %q: %s\n", l.Name, l.Warning)
		}
	}
}

// portProbe is what doctor found binding and dialling a named port.
type portProbe struct {
	// addr is the --bind address probed, and err its bind.
	addr string
	err  error
	// v6 reports [::1] probed too: the Instance twins a loopback --bind
	// there (emu.ListenBind), if the host has IPv6 loopback.
	v6    bool
	v6Err error
	// answered reports a connection to the port accepted after the binds
	// succeeded: another process holds it on all interfaces.
	answered bool
}

// probePort binds bind:port, and [::1]:port on a loopback --bind, then
// dials the port. macOS lets a specific bind sit beside another process's
// on all interfaces, so a free bind there does not mean a free port (#641).
func probePort(bind string, port int) portProbe {
	ps := strconv.Itoa(port)
	host := bind
	if host == "localhost" {
		host = "127.0.0.1"
	}
	pr := portProbe{addr: net.JoinHostPort(host, ps)}
	if pr.err = probeBind(pr.addr); pr.err != nil {
		return pr
	}
	dial := []string{emu.Dialable(pr.addr)}
	if emu.Twinned(bind) {
		v6 := net.JoinHostPort("::1", ps)
		if err := probeBind(v6); err == nil || loopback.AddrInUse(err) {
			pr.v6, pr.v6Err = true, err
			if err != nil {
				return pr
			}
			dial = append(dial, v6)
		}
	}
	for _, a := range dial {
		if c, err := net.DialTimeout("tcp", a, 300*time.Millisecond); err == nil {
			c.Close()
			pr.answered = true
		}
	}
	return pr
}

func probeBind(addr string) error {
	l, err := net.Listen("tcp", addr)
	if err == nil {
		l.Close()
	}
	return err
}

// checkPort reports a named port from its probe, warning when another
// process answers on it on all interfaces. On macOS, 5000 and 7000 are
// AirPlay Receiver's; a port in LocalStack's range is named as such (#645).
func checkPort(out io.Writer, report func(bool, string, string), goos, name string, port int, pr portProbe) {
	fix := fmt.Sprintf("stop whatever holds it or use --port %s=0", name)
	localStack := localStackPort(port)
	if localStack {
		fix = fmt.Sprintf("it is in LocalStack's range (4510-4559, 4566): stop LocalStack or use --port %s=0", name)
	}
	if pr.err != nil {
		report(false, fmt.Sprintf("port %s (%s) free", pr.addr, name), fix)
		return
	}
	v6 := net.JoinHostPort("::1", strconv.Itoa(port))
	if pr.v6Err != nil {
		report(false, fmt.Sprintf("port %s (%s) free on IPv6", v6, name), fix)
		return
	}
	what := fmt.Sprintf("port %s (%s) free", pr.addr, name)
	if pr.v6 {
		what += ", and " + v6
	}
	report(true, what, "")
	if !pr.answered {
		return
	}
	fmt.Fprintf(out, "[WARN] port %d (%s): another process also holds it on all interfaces; "+
		"the Instance's loopback listeners take precedence, but clients on other addresses reach that process\n", port, name)
	if goos == "darwin" && (port == 5000 || port == 7000) {
		fmt.Fprintln(out, "       it is likely AirPlay Receiver: turn it off in System Settings → General → AirDrop & Handoff")
	}
	if localStack {
		fmt.Fprintln(out, "       "+fix)
	}
}

// localStackPort reports whether port is LocalStack's edge port or in the
// range it publishes for external services.
func localStackPort(port int) bool {
	return port >= 4510 && port <= 4559 || port == 4566
}

// checkResolver reports the Instance's Resolver routes and, on Windows,
// whether port 53, which they need dns on, is free while dns is elsewhere.
func checkResolver(out io.Writer, cfg *config.Config) {
	recs, err := readResolverRecords()
	if err != nil {
		fmt.Fprintf(out, "[--  ] Resolver routes: cannot read their record: %v\n", err)
		return
	}
	rec := recs[cfg.Instance]
	if len(rec.Suffixes) == 0 {
		return
	}
	h, err := resolverHostNow(true)
	if err != nil {
		fmt.Fprintf(out, "[--  ] Resolver routes: %v\n", err)
		return
	}
	port := dnsPort(cfg)
	checkResolverRoutes(out, h, cfg.Instance, rec, port)
	if h.goos == "windows" && port != 53 {
		u, err := net.ListenPacket("udp", "127.0.0.1:53")
		if err == nil {
			u.Close()
			fmt.Fprintln(out, "[ok  ] port 127.0.0.1:53/udp free for --port dns=53")
			return
		}
		fmt.Fprintln(out, "[WARN] port 127.0.0.1:53/udp is taken, so the Instance can't start with --port dns=53, which Resolver routes need")
		fmt.Fprintln(out, "       fix: stop whatever holds it (Internet Connection Sharing, or a Hyper-V or WSL DNS proxy)")
	}
}

// portNames lists the configured ports' names: the default ones and any
// other --port, sorted.
func portNames(cfg *config.Config) []string {
	var names []string
	for n := range config.DefaultPorts {
		names = append(names, n)
	}
	for n := range cfg.Ports {
		if _, dflt := config.DefaultPorts[n]; !dflt && n != config.AllPorts {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// checkHostOnly runs the checks of goos's host: the loopback aliases on
// macOS and the excluded port ranges on Windows. In a container
// (inContainer, the marker files), even on the host's network (#564), the
// host's OS is unknown and out of reach, so it notes what to check on each
// host instead.
func checkHostOnly(out io.Writer, cfg *config.Config, goos string, inContainer, running bool) {
	switch {
	case inContainer:
		fmt.Fprintf(out, "[--  ] host checks not run in a container; on the host: on a macOS host, `%s` with the native binary adds the loopback aliases; "+
			"on a Windows host, check the published ports and --port-range against `netsh int ipv4 show excludedportrange protocol=tcp`\n", loopback.InstallHint)
	case goos == "darwin":
		checkLoopback(out, loopback.Lo0Aliases())
	case goos == "windows":
		checkExcludedPorts(out, cfg, running)
	}
}

// checkExcludedPorts warns, on Windows, about ports in one of its
// excluded port ranges, which no address binds there (ADR 0015): the
// running Instance's forwarding rules' ports, which its --lb-bind
// addresses serve too, or else the configured ports.
func checkExcludedPorts(out io.Writer, cfg *config.Config, running bool) {
	ports := map[string]int{}
	if running {
		c, err := clientFor(cfg)
		if err != nil {
			return
		}
		b, err := c.get("/_emu/v1/lb/listeners")
		if err != nil {
			return
		}
		ports = forwardingRulePorts(b)
	} else {
		for _, n := range portNames(cfg) {
			if p := cfg.Port(n); p != 0 {
				ports["port "+n] = p
			}
		}
	}
	if len(ports) == 0 {
		return
	}
	tcp, err := loopback.ExcludedRanges("tcp")
	if err != nil {
		fmt.Fprintf(out, "[--  ] excluded port ranges: cannot read them: %v\n", err)
		return
	}
	reportExcludedPorts(out, "tcp", tcp, ports)
	if p := cfg.Port("dns"); !running && p != 0 {
		if udp, err := loopback.ExcludedRanges("udp"); err == nil {
			reportExcludedPorts(out, "udp", udp, map[string]int{"port dns": p})
		}
	}
}

// forwardingRulePorts returns the port of each forwarding rule in an lb
// listeners report, served or unavailable, by "forwarding rule <path>".
func forwardingRulePorts(body []byte) map[string]int {
	type rule struct {
		ForwardingRule string `json:"forwardingRule"`
		Port           int    `json:"port"`
	}
	var v struct{ Listeners, Unavailable []rule }
	ports := map[string]int{}
	if json.Unmarshal(body, &v) != nil {
		return ports
	}
	for _, r := range append(v.Listeners, v.Unavailable...) {
		ports["forwarding rule "+r.ForwardingRule] = r.Port
	}
	return ports
}

// reportExcludedPorts warns about each of ports (by what uses it) that one
// of ranges, network's excluded port ranges, holds.
func reportExcludedPorts(out io.Writer, network string, ranges []loopback.PortRange, ports map[string]int) {
	warned := false
	for _, what := range sortedKeys(ports) {
		r, ok := loopback.ExcludedPort(ranges, ports[what])
		if !ok {
			continue
		}
		fmt.Fprintf(out, "[WARN] %s (port %d) is in Windows' excluded port range %s, so nothing can listen on it\n", what, ports[what], r)
		warned = true
	}
	if warned {
		fmt.Fprintf(out, "       fix: use a port outside the ranges `netsh int ipv4 show excludedportrange protocol=%s` lists; Hyper-V, WSL and others reserve them\n", network)
	}
}

// checkPlatform reports goos/goarch and whether it is supported.
func checkPlatform(report func(bool, string, string), goos, goarch string) {
	platform := fmt.Sprintf("platform %s/%s", goos, goarch)
	report(goos == "linux" || goos == "darwin" || goos == "windows", platform, "run on Linux, macOS or Windows")
}

// checkVMRelay prints whether an Instance started now uses the VM relay
// (ADR 0005), and why. Its services network does not exist before it
// starts, so the runtime's default bridge network stands in for it; only
// Linux looks at it, and at what info says of the runtime (ADRs 0056,
// 0058). It reports whether the runtime is a VM runtime, if that was
// determined.
func checkVMRelay(ctx context.Context, out io.Writer, cl *emuruntime.Client, info emuruntime.Info) (vm, known bool) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	d, ok := vmrelay.DecideDefault(ctx, runtime.GOOS, cl.Self() != "", cl, info, vmrelay.HostHolder)
	if !ok && runtime.GOOS == "linux" && cl.Self() == "" && os.Getenv(vmrelay.Env) == "" {
		fmt.Fprintln(out, "[--  ] VM relay: undetermined (no default bridge network to probe)")
		return false, false
	}
	fmt.Fprintf(out, "[ok  ] VM relay: %s\n", d)
	return d.VM, true
}

// checkVMRuntime prints, for a Containerized Instance, whether it treats
// its runtime as a VM runtime and serves GKE LoadBalancer Services on its
// published ports (ADR 0012), and flags clusters created otherwise.
func checkVMRuntime(ctx context.Context, out io.Writer, cl *emuruntime.Client, cfg *config.Config, info emuruntime.Info) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// `start` may have had the settings as flags, which doctor lacks and
	// which win over env and file there.
	setting, portRange, aliasSetting := cfg.VMRuntime, cfg.PortRange, cfg.LoopbackAliases
	self, err := cl.InspectContainer(ctx, cl.Self())
	if err == nil {
		if v := startFlag(self.Cmd, "vm-runtime"); v != "" {
			setting = v
		}
		if v := startFlag(self.Cmd, "port-range"); v != "" {
			portRange = v
		}
		if v := startFlag(self.Cmd, "loopback-aliases"); v != "" {
			aliasSetting = v
		}
	}
	d := emuruntime.DecideVM(setting, true, info)
	aliases := emuruntime.DecideLoopbackAliases(aliasSetting, info)
	published, perr := cl.SelfPorts(ctx)
	if err = errors.Join(err, perr); err != nil {
		fmt.Fprintf(out, "[--  ] VM runtime: %s; cannot read this container's published ports: %v\n", d, err)
	} else {
		reportVMRuntime(out, d, aliases, portRange, published)
	}
	dir, err := filepath.Abs(cfg.InstanceDir())
	if err != nil {
		return
	}
	servers, err := cl.ListContainers(ctx, map[string]string{
		emuruntime.LabelService: "gke", emuruntime.LabelRole: "server", emuruntime.LabelDir: dir,
	})
	if err != nil {
		fmt.Fprintf(out, "[--  ] GKE clusters: cannot list them: %v\n", err)
		return
	}
	reportServiceLB(out, d.On, servers)
}

// checkUnpublished lists the forwarding rules of the running Instance that
// have no published port (ADR 0012), which only a Containerized Instance
// has, the GROUNDFOG_LB_* variables withheld as ambiguous (ADR 0013), and the
// --lb-bind addresses frontends cannot serve; an Instance without the lb
// service reports none of them. It also lists
// what keeps host clients from Kubernetes Services (ADR 0014), which an
// Instance without the gke service does not report.
func checkUnpublished(out io.Writer, cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	if b, err := c.get("/_emu/v1/lb/listeners"); err == nil {
		reportUnpublished(out, b)
	}
	if b, err := c.get("/_emu/v1/host/services"); err == nil {
		reportHostServices(out, b)
	}
	if b, err := c.get("/_emu/v1/sql/hosts"); err == nil {
		reportSQLHosts(out, b)
	}
}

// checkBuildDaemon reports a running Instance's Build daemon, which an
// Instance without the build service does not report.
func checkBuildDaemon(report func(bool, string, string), cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	if b, err := c.get("/_emu/v1/build/daemon"); err == nil {
		reportBuildDaemon(report, b)
	}
}

// checkRegistryRelay reports a running Instance's Registry relay (ADR
// 0043), through which VM-side clients reach the registry.
func checkRegistryRelay(out io.Writer, report func(bool, string, string), cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	if b, err := c.get("/_emu/v1/registry-relay"); err == nil {
		reportRegistryRelay(out, report, b)
	}
}

func reportRegistryRelay(out io.Writer, report func(bool, string, string), body []byte) {
	var v instance.RegistryRelayStatus
	if json.Unmarshal(body, &v) != nil {
		return
	}
	const cant = ", so the runtime's own docker push can't reach the registry"
	switch v.State {
	case instance.RegistryRelayRunning:
		report(true, "Registry relay: VM-side clients, such as the runtime's own docker push, reach the registry at "+v.Listen+" inside the runtime's VM", "")
	case instance.RegistryRelaySkipped:
		report(false, "Registry relay: "+v.Reason+cant, v.Fix)
	case instance.RegistryRelayFailed:
		report(false, "Registry relay failed to start"+cant+": "+v.Reason, "see the Instance's log, then restart it")
	case instance.RegistryRelayStarting:
		fmt.Fprintln(out, "[--  ] Registry relay: starting")
	default:
		if v.Reason != "" {
			fmt.Fprintf(out, "[--  ] Registry relay: off (%s)\n", v.Reason)
		}
	}
	// A Containerized Instance on Podman machine (#835) and Podman on a
	// Linux host have the step with the relay off.
	if v.Podman != "" && (v.State == instance.RegistryRelayRunning || v.State == instance.RegistryRelayOff) {
		fmt.Fprintf(out, "[WARN] Podman pushes to the registry over HTTPS by default\n       fix: %s\n", v.Podman)
	}
}

// checkVMRelayProbe has a running Instance that uses the VM relay probe
// its inward path, the way a VPC workload's connection to an Offered port
// takes it, and reports the Control session (#1381). The probe runs inside
// the Instance: doctor never dials the relay's control port, since the
// relay keeps only the newest Control session and would drop the
// Instance's. An Instance without a VM relay, or older than the probe,
// reports nothing; one that does not answer the probe fails.
func checkVMRelayProbe(report func(bool, string, string), cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	code, b, err := c.do(http.MethodPost, "/_emu/v1/vm-relay/probe")
	reportVMRelayProbe(report, code, b, err)
}

// reportVMRelayProbe reports the probe's answer: code and body, or err
// when there was none.
func reportVMRelayProbe(report func(bool, string, string), code int, body []byte, err error) {
	const unanswered = "VM relay: the Instance did not answer doctor's probe: "
	switch {
	case err != nil:
		report(false, unanswered+err.Error(), "see the Instance's log; restart it if this persists")
		return
	case code == http.StatusNotFound:
		return
	case code != http.StatusOK:
		report(false, fmt.Sprintf("%s%d %s", unanswered, code, strings.TrimSpace(string(body))), "see the Instance's log; restart it if this persists")
		return
	}
	var v instance.VMRelayProbeStatus
	if json.Unmarshal(body, &v) != nil || !v.Relay {
		return
	}
	const again = "; if it happens again, report it with this output and the Instance's log"
	s := v.Session
	var what, fix string
	switch v.Hop {
	case vmrelay.HopNone:
		if s.Live {
			report(true, fmt.Sprintf("VM relay: inward path round-trips in %s; %s", shortDuration(v.RoundTrip), describeSession(s)), "")
			return
		}
		report(false, fmt.Sprintf("VM relay: the Control session was down for %s when doctor ran, and is back now (inward path round-trips in %s)",
			shortDuration(s.DownFor), shortDuration(v.RoundTrip)),
			"VPC workloads couldn't reach the host through the VM relay until doctor ran: a stall after start that the relay's reconnect loop should recover (ADR 0050); report it with this output and the Instance's log")
		return
	case vmrelay.HopSession:
		what = "no Control session, and connecting failed"
		fix = "VPC workloads reach nothing on the host through the VM relay: restart the Instance" + again
	case vmrelay.HopStream:
		what = "a stream on the Control session did not open in time"
		fix = "the Control session carries nothing, as when the runtime's port forward to its VM stalls: restart the Instance" + again
	case vmrelay.HopHostDial:
		what = "the relay handed the connection in, but the host's dial failed"
		fix = "something on the host refuses connections to 127.0.0.1, such as a firewall or endpoint security tool; allow groundfog, then report it if that is not the cause"
	default:
		what = "the connection was handed in, but no bytes came back"
		fix = "restart the Instance; report it with this output and the Instance's log"
	}
	if v.Error != "" {
		what += ": " + v.Error
	}
	report(false, "VM relay: inward path fails: "+what+" ("+describeSession(s)+")", fix)
}

// describeSession says how long the Control session has been up, or
// down, and how often it has reconnected.
func describeSession(s vmrelay.SessionState) string {
	if s.Live {
		return fmt.Sprintf("Control session up %s (reconnected %d times)", shortDuration(s.Up), s.Reconnects)
	}
	return fmt.Sprintf("Control session down for %s (reconnected %d times)", shortDuration(s.DownFor), s.Reconnects)
}

// shortDuration prints d to the millisecond under a second, to the second
// under an hour, and to the minute above.
func shortDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return d.Round(time.Microsecond).String()
	case d < time.Second:
		return d.Round(time.Millisecond).String()
	case d < time.Hour:
		return d.Round(time.Second).String()
	}
	return strings.TrimSuffix(d.Truncate(time.Minute).String(), "0s")
}

// relayHolder is a Registry relay that listens on the registry's port in
// the runtime's VM, which OrbStack and Colima forward to the host.
type relayHolder struct {
	name string
	// dir is the data dir of the Instance it belongs to; ours, that it is
	// the checked Instance's own, left by a previous run.
	dir  string
	ours bool
}

// registryRelayHolder finds the Registry relay listening on port, of any
// Instance, or returns the zero relayHolder.
func registryRelayHolder(ctx context.Context, cl *emuruntime.Client, cfg *config.Config, port int) relayHolder {
	dir, err := filepath.Abs(cfg.InstanceDir())
	if err != nil {
		return relayHolder{}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cts, err := registryrelay.Leftovers(ctx, cl, "")
	if err != nil {
		return relayHolder{}
	}
	listen := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	for _, c := range cts {
		ct, err := cl.InspectContainer(ctx, c.ID)
		if err != nil || len(ct.Cmd) == 0 || ct.Cmd[0] != listen {
			continue
		}
		d := ct.Labels[emuruntime.LabelDir]
		return relayHolder{name: ct.Name, dir: d, ours: d == dir}
	}
	return relayHolder{}
}

// reportRegistryPortHolder says what may hold the registry's port, which
// doctor found taken: another Instance's Registry relay, or on a runtime
// that forwards its VM's host network to the host, any container with
// host networking.
func reportRegistryPortHolder(out io.Writer, h relayHolder, port int, forwards bool) {
	switch {
	case h.name != "":
		fmt.Fprintf(out, "       it is held by %s, the Registry relay of the Instance in %s\n", h.name, h.dir)
	case forwards:
		fmt.Fprintf(out, "       OrbStack and Colima forward their VM's host network to this host: a container with host networking that listens on port %d holds it here too\n", port)
	}
}

// forwardsHostNetwork reports whether the runtime at endpoint forwards a
// port that a container with host networking takes in its VM to the
// host, as OrbStack and Colima do.
func forwardsHostNetwork(endpoint string) bool {
	e := strings.ToLower(endpoint)
	return strings.Contains(e, "orbstack") || strings.Contains(e, "colima")
}

// checkExternal reports the running Instance's External emulators.
func checkExternal(report func(bool, string, string), cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	if b, err := c.get("/_emu/v1/external"); err == nil {
		reportExternal(report, b)
	}
}

// checkDNSForwarding reports whether a running Instance's DNS resolves a
// name outside every zone, which it forwards to the Host nameservers
// (#1196). An Instance without the `dns` Service reports nothing.
func checkDNSForwarding(out io.Writer, cfg *config.Config) {
	c, err := clientFor(cfg)
	if err != nil {
		return
	}
	// The query waits up to 10 s on dead Host nameservers (serveQuery).
	c.http.Timeout = 15 * time.Second
	b, err := c.get("/_emu/v1/dns/forwarding")
	if err != nil {
		return
	}
	reportDNSForwarding(out, b, func(name string) ([]byte, error) {
		return c.get("/_emu/v1/dns/query?name=" + url.QueryEscape(name))
	})
}

// outsideName is the name doctor resolves through the Instance's DNS.
const outsideName = "github.com"

// reportDNSForwarding reports, from status (GET /_emu/v1/dns/forwarding),
// whether query resolves outsideName through the Instance's DNS. Failing
// to is a warning, not a problem: it may be the host's network that is
// down, and only names outside the Instance's zones are affected.
func reportDNSForwarding(out io.Writer, status []byte, query func(name string) ([]byte, error)) {
	var st struct {
		NoForward   bool     `json:"noForward"`
		Offline     bool     `json:"offline"`
		Nameservers []string `json:"nameservers"`
		Public      string   `json:"public"`
	}
	if json.Unmarshal(status, &st) != nil {
		return
	}
	switch {
	case st.NoForward:
		fmt.Fprintln(out, "[--  ] DNS forwarding: off (--dns-no-forward); names outside every zone answer REFUSED")
		return
	case st.Offline:
		fmt.Fprintln(out, "[--  ] DNS forwarding: not checked under --offline")
		return
	}
	why := ""
	b, err := query(outsideName)
	if err != nil {
		why = err.Error()
	} else {
		var r struct {
			Rcode  string            `json:"rcode"`
			Answer []json.RawMessage `json:"answer"`
		}
		switch {
		case json.Unmarshal(b, &r) != nil:
			why = "unreadable query response"
		case r.Rcode != "NOERROR":
			why = r.Rcode
		case len(r.Answer) == 0:
			why = "no records"
		}
	}
	if why == "" {
		fmt.Fprintf(out, "[ok  ] DNS forwarding: %s resolves through the Instance's DNS\n", outsideName)
		return
	}
	using := "no Host nameservers (none found)"
	if len(st.Nameservers) > 0 {
		using = "the Host nameservers " + strings.Join(st.Nameservers, ", ")
	}
	if st.Public != "" {
		using += ", then " + st.Public
	}
	fmt.Fprintf(out, "[WARN] DNS forwarding: %s does not resolve through the Instance's DNS (%s); it forwards to %s\n", outsideName, why, using)
	fmt.Fprintln(out, "       fix: check the host's network and its nameservers; the Instance follows resolv.conf when it changes")
}

// reportExternal reports whether each Delegated API's External emulator
// accepts connections (ADR 0027). The Instance stays ready without one
// configured by address, or without a Managed emulator for want of a
// container runtime (ADR 0029), but its API answers UNAVAILABLE.
func reportExternal(report func(bool, string, string), body []byte) {
	var v struct {
		External []struct {
			API       string `json:"api"`
			Address   string `json:"address"`
			Managed   bool   `json:"managed"`
			Reachable bool   `json:"reachable"`
			Error     string `json:"error"`
		} `json:"external"`
	}
	if json.Unmarshal(body, &v) != nil {
		return
	}
	for _, e := range v.External {
		if e.Managed && e.Reachable {
			report(true, fmt.Sprintf("Managed emulator for %s accepts connections", e.API), "")
			continue
		}
		if e.Managed {
			report(false, fmt.Sprintf("Managed emulator for %s does not accept connections, so %s requests fail with UNAVAILABLE: %s", e.API, e.API, e.Error),
				"a Managed emulator needs a container runtime (Docker or Podman); with one running, stop and start the Instance, and see its log for why the emulator did not start")
			continue
		}
		if e.Reachable {
			report(true, fmt.Sprintf("External emulator for %s at %s accepts connections", e.API, e.Address), "")
			continue
		}
		report(false, fmt.Sprintf("External emulator for %s at %s does not accept connections, so %s requests fail with UNAVAILABLE: %s", e.API, e.Address, e.API, e.Error),
			fmt.Sprintf("start the External emulator at %s, or restart the Instance with --external %s=HOST:PORT naming where it listens", e.Address, e.API))
	}
}

// reportBuildDaemon flags a runtime that refused the Build daemon its
// privileged container (ADR 0016), and reports a running daemon's cache.
func reportBuildDaemon(report func(bool, string, string), body []byte) {
	var v struct {
		Running           bool   `json:"running"`
		CacheBytes        int64  `json:"cacheBytes"`
		Error             string `json:"error"`
		PrivilegedRefused bool   `json:"privilegedRefused"`
	}
	if json.Unmarshal(body, &v) != nil {
		return
	}
	switch {
	case v.PrivilegedRefused:
		report(false, "the container runtime refused the Build daemon's privileged container, so Builds fail: "+v.Error,
			"use a runtime that allows privileged containers (Docker without userns-remap, or rootful Podman), then run the Build again")
	case v.Running:
		report(true, fmt.Sprintf("Build daemon running, image cache %.1f MiB", float64(v.CacheBytes)/(1<<20)), "")
	}
}

// reportSQLHosts prints each public Cloud SQL instance's host address, and
// flags the instances that have none and a runtime that refused a
// loopback alias (ADR 0005, ADR 0012).
func reportSQLHosts(out io.Writer, body []byte) {
	var v struct {
		Instances []struct {
			Instance string `json:"instance"`
			Address  string `json:"address"`
			Missing  string `json:"missing"`
		} `json:"instances"`
		AliasesRefused bool `json:"aliasesRefused"`
	}
	if json.Unmarshal(body, &v) != nil {
		return
	}
	if v.AliasesRefused {
		fmt.Fprintln(out, "[WARN] the runtime refused a loopback alias, so Cloud SQL instances use only 127.0.0.1 and one at a time serves host clients")
		fmt.Fprintf(out, "       fix: only a macOS host needs loopback aliases added (`%s`, from the native binary), as Linux and Windows hosts already have them;\n", loopback.InstallHint)
		fmt.Fprintf(out, "       set %s=true unless the runtime is Docker Desktop, and restart the emulator\n", emuruntime.LoopbackAliasesEnv)
	}
	for _, in := range v.Instances {
		if in.Address == "" {
			fmt.Fprintf(out, "[WARN] Cloud SQL instance %s has no host address, so host clients cannot reach it: %s\n", in.Instance, in.Missing)
			continue
		}
		fmt.Fprintf(out, "[ok  ] Cloud SQL instance %s: host clients reach it on %s\n", in.Instance, in.Address)
	}
}

// reportUnpublished prints each forwarding rule of an lb listeners report
// that has no published port, with what to publish, each GROUNDFOG_LB_*
// variable withheld because more than one rule would print it (ADR 0013),
// with the qualified variables to use instead, and each --lb-bind address
// a forwarding rule or LoadBalancer Service cannot serve, and why.
func reportUnpublished(out io.Writer, body []byte) {
	var v struct {
		Listeners []struct {
			ForwardingRule string `json:"forwardingRule"`
			Port           int    `json:"port"`
			Unpublished    string `json:"unpublished"`
		} `json:"listeners"`
		Withheld []struct {
			Variable        string   `json:"variable"`
			ForwardingRules []string `json:"forwardingRules"`
			Qualified       []string `json:"qualified"`
		} `json:"withheld"`
		LANUnavailable []struct {
			Frontend string `json:"frontend"`
			Address  string `json:"address"`
			Error    string `json:"error"`
		} `json:"lanUnavailable"`
	}
	if json.Unmarshal(body, &v) != nil {
		return
	}
	for _, l := range v.Listeners {
		if l.Unpublished != "" {
			fmt.Fprintf(out, "[WARN] forwarding rule %s (port %d) has no published port, so the host cannot reach it\n", l.ForwardingRule, l.Port)
			fmt.Fprintf(out, "       fix: %s\n", l.Unpublished)
		}
	}
	for _, w := range v.Withheld {
		fmt.Fprintf(out, "[WARN] `groundfog env` does not print %s: forwarding rules %s share it\n", w.Variable, joinList(w.ForwardingRules, "and"))
		fix := "use " + joinList(w.Qualified, "or")
		if slices.Contains(w.Qualified, w.Variable) {
			// Their qualified variables flatten alike.
			fix = "rename one of the forwarding rules"
		}
		fmt.Fprintf(out, "       fix: %s\n", fix)
	}
	for _, f := range v.LANUnavailable {
		fmt.Fprintf(out, "[WARN] %s is not served on --lb-bind address %s: %s\n", f.Frontend, f.Address, f.Error)
	}
}

// joinList joins items as "a, b and c", with conj for "and".
func joinList(items []string, conj string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " " + conj + " " + items[len(items)-1]
}

// startFlag returns the value of --name in a container's command, as
// "--name value" or "--name=value", or "".
func startFlag(cmd []string, name string) string {
	for i, a := range cmd {
		if v, ok := strings.CutPrefix(a, "--"+name+"="); ok {
			return v
		}
		if a == "--"+name && i+1 < len(cmd) {
			return cmd[i+1]
		}
	}
	return ""
}

// reportVMRuntime prints the VM-runtime decision d and, on a VM runtime,
// the loopback-alias decision for Cloud SQL and how many ports of
// portRange the container publishes, warning when none.
func reportVMRuntime(out io.Writer, d emuruntime.VMDecision, aliases emuruntime.AliasDecision, portRange string, published map[int]string) {
	fmt.Fprintf(out, "[ok  ] VM runtime: %s\n", d)
	if !d.On {
		return
	}
	fmt.Fprintf(out, "[ok  ] loopback aliases for Cloud SQL: %s\n", aliases)
	n := 0
	c := config.Config{PortRange: portRange}
	lo, hi, ranged, _ := c.ParsePortRange()
	for p := range published {
		if ranged && p >= lo && p <= hi {
			n++
		}
	}
	if n > 0 {
		fmt.Fprintf(out, "[ok  ] VM runtime: %d --port-range port(s) published for GKE LoadBalancer Services\n", n)
		return
	}
	fix := "start the image with --port-range 20000-20019 and publish it: -p 127.0.0.1:20000-20019:20000-20019"
	if ranged {
		fix = "publish the range: -p 127.0.0.1:" + portRange + ":" + portRange
	}
	fmt.Fprintln(out, "[WARN] VM runtime: no --port-range port is published, so the host cannot reach GKE LoadBalancer Services")
	fmt.Fprintf(out, "       fix: %s\n", fix)
}

// reportServiceLB flags the GKE clusters (server containers) whose
// servicelb setting does not match the VM-runtime decision vm: they were
// last started under another decision. Starting the emulator recreates
// their servers with the current one.
func reportServiceLB(out io.Writer, vm bool, servers []emuruntime.Container) {
	for _, ct := range servers {
		off := false
		for i := 1; i < len(ct.Cmd); i++ {
			off = off || ct.Cmd[i-1] == "--disable" && ct.Cmd[i] == "servicelb"
		}
		name := ct.Labels[emuruntime.LabelResource]
		switch {
		case vm && !off:
			fmt.Fprintf(out, "[WARN] GKE cluster %s runs servicelb, whose node addresses the host cannot reach on a VM runtime\n", name)
		case !vm && ct.Labels[emuruntime.LabelHostLB] == emuruntime.HostLBVM:
			fmt.Fprintf(out, "[WARN] GKE cluster %s was created for a VM runtime, without servicelb\n", name)
		default:
			continue
		}
		fmt.Fprintln(out, "       fix: restart the emulator with the "+emuruntime.VMRuntimeEnv+" setting you want; it recreates the cluster's server")
	}
}

// checkEviction flags the GKE node containers of this Instance whose
// kubelet eviction thresholds differ from the ones the image-GC floor
// gives (reportEviction). A Containerized Instance may have had the floor
// as a flag to start, which wins over doctor's own settings.
func checkEviction(ctx context.Context, out io.Writer, cl *emuruntime.Client, cfg *config.Config) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	setting := cfg.GKEImageGCFreeSpace
	if cl.Self() != "" {
		if self, err := cl.InspectContainer(ctx, cl.Self()); err == nil {
			if v := startFlag(self.Cmd, "gke-image-gc-free-space"); v != "" {
				setting = v
			}
		}
	}
	floor, err := (&config.Config{GKEImageGCFreeSpace: setting}).GKEImageGCFreeSpaceBytes()
	if err != nil {
		fmt.Fprintf(out, "[--  ] GKE nodes' eviction thresholds: unchecked: %v\n", err)
		return
	}
	dir, err := filepath.Abs(cfg.InstanceDir())
	if err != nil {
		return
	}
	nodes, err := cl.ListContainers(ctx, map[string]string{
		emuruntime.LabelService: "gke", emuruntime.LabelRole: "node", emuruntime.LabelDir: dir,
	})
	if err != nil {
		fmt.Fprintf(out, "[--  ] GKE nodes: cannot list them: %v\n", err)
		return
	}
	reportEviction(out, floor, nodes)
}

// reportEviction flags the GKE nodes (node containers) whose kubelet
// eviction thresholds, in their command, are not the ones floor gives
// (config.GKEEvictionArgs): they were created by an older emulator or
// under another floor, and keep theirs until recreated (ADR 0073).
func reportEviction(out io.Writer, floor int64, nodes []emuruntime.Container) {
	want := config.GKEEvictionArgs(floor)
	slices.Sort(want)
	for _, ct := range nodes {
		var got []string
		for _, a := range ct.Cmd {
			if strings.HasPrefix(a, "--kubelet-arg=eviction-") {
				got = append(got, a)
			}
		}
		slices.Sort(got)
		if slices.Equal(got, want) {
			continue
		}
		fmt.Fprintf(out, "[WARN] GKE node %s of cluster %s has kubelet eviction thresholds other than the image-GC floor's: it may evict pods before the floor frees images\n",
			ct.Labels["groundfog.gke.node"], ct.Labels[emuruntime.LabelResource])
		fmt.Fprintln(out, "       fix: recreate the node to pick up the thresholds: upgrade its node pool, even to the version it runs; on Autopilot, where a cluster's last node is never removed, create the cluster again")
	}
}

// checkLoopback reports whether the host has the 127.0.0.x loopback
// aliases (ADR 0005), and warns when one is not a /32 (#677). Missing ones
// are a note, not a failure: one Cloud SQL instance and the forwarding
// rules still work on 127.0.0.1.
func checkLoopback(out io.Writer, aliases loopback.AliasState) {
	switch aliases {
	case loopback.AliasesNarrow:
		fmt.Fprintln(out, "[ok  ] loopback aliases 127.0.0.2-127.0.0.254 present")
		return
	case loopback.AliasesWide:
		fmt.Fprintln(out, "[WARN] loopback aliases 127.0.0.2-127.0.0.254 are not all /32; "+loopback.WideHint)
		fmt.Fprintf(out, "       fix: `%s` adds them again as /32\n", loopback.InstallHint)
		return
	}
	fmt.Fprintf(out, "[--  ] loopback aliases 127.0.0.2-127.0.0.254 missing: `%s` lets more than one Cloud SQL instance run, gives each load balancer forwarding rule its own address and lets host clients reach Kubernetes Services by name\n", loopback.InstallHint)
}

// checkDNSUDP checks the UDP side of the DNS port. An mDNS daemon (avahi or
// browsers on most Linux desktops, mDNSResponder on macOS) holds UDP
// 0.0.0.0:5353; the emulator and its services-network forwarder share the
// port on a specific address, so that clash is a note, not a failure, unless
// the bind is the wildcard.
func checkDNSUDP(out io.Writer, report func(bool, string, string), host, port string) {
	addr := net.JoinHostPort(host, port)
	pc, err := net.ListenPacket("udp", addr)
	if err == nil {
		pc.Close()
		report(true, fmt.Sprintf("port %s/udp (dns) free", addr), "")
		return
	}
	pc, err = netplane.ListenUDP(context.Background(), host, port)
	if err == nil {
		pc.Close()
		fmt.Fprintf(out, "[ok  ] port %s/udp (dns) shared with another socket on the wildcard address, likely mDNS (avahi-daemon, mDNSResponder or a browser); DNS answers still reach the emulator\n", addr)
		return
	}
	report(false, fmt.Sprintf("port %s/udp (dns) free", addr),
		"stop whatever holds it, bind a specific address (--bind 127.0.0.1) or use --port dns=5354")
}

// checkCATrust reports where the CA is trusted: the OS store, then each
// browser (NSS) database on Linux, which browsers read instead of the OS
// store, then the container runtimes (checkRuntimeTrust, for the runtime
// at endpoint). Missing trust is a note, not a failure, since only HTTPS
// to load balancers, host mode and image pulls from the emulated registry
// need it. In a container (inContainer, the marker files), even on the
// host's network (#564), trust is the host's, which the container cannot
// see, so it notes the commands that trust the CA there (#496).
func checkCATrust(out io.Writer, instance string, pemBytes []byte, inContainer bool, endpoint string) {
	if inContainer {
		fmt.Fprintln(out, "[--  ] Instance CA trust is the host's in a container: on the host, not in the container, run "+
			"`docker exec CONTAINER /groundfog ca print > groundfog-ca.pem` and `groundfog --instance container ca install --cert groundfog-ca.pem` "+
			"(see https://groundfog.dev/guides/running/container-image/#trusting-the-ca-on-the-host)")
		return
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		fmt.Fprintln(out, "[--  ] Instance CA unreadable; skipping trust checks")
		return
	}
	trusted := func(ok bool, where string) {
		if ok {
			fmt.Fprintf(out, "[ok  ] Instance CA trusted by %s\n", where)
		} else {
			fmt.Fprintf(out, "[--  ] Instance CA not trusted by %s (run `groundfog ca install`)\n", where)
		}
	}
	trusted(osTrustsCA(block.Bytes), "the OS trust store")
	if runtime.GOOS == "linux" {
		checkNSSTrust(out, instance, trusted)
	}
	checkRuntimeTrust(out, hostTrust(), instance, pemBytes, endpoint)
}

// checkNSSTrust reports, through trusted, whether each browser (NSS)
// database holds the CA.
func checkNSSTrust(out io.Writer, instance string, trusted func(ok bool, where string)) {
	home, _ := nssUser(os.Geteuid() == 0)
	var dbs []nssDB
	for _, d := range nssDBs(home) {
		if fileExists(filepath.Join(d.dir, "cert9.db")) {
			dbs = append(dbs, d)
		}
	}
	if len(dbs) == 0 {
		return
	}
	if !certutilPresent() {
		fmt.Fprintf(out, "[--  ] cannot check browser (NSS) trust: certutil not found (install %s, then run `groundfog ca install`)\n", nssProvider)
		return
	}
	for _, d := range dbs {
		trusted(nssCerts(d.dir, nssNickname(instance)) > 0, d.what+" ("+d.dir+")")
	}
}

// checkRuntimeTrust reports whether the container runtimes trust the
// Instance CA for image pulls from the emulated registry hosts, as `ca
// install` sets up (containerTrustPlan), on a Linux host; then, for the
// VM runtime at endpoint, whose store doctor cannot see, the advice `ca
// install` prints for it (#28). Nothing is run inside the VM.
func checkRuntimeTrust(out io.Writer, h trustHost, instance string, pemBytes []byte, endpoint string) {
	if h.goos == "linux" {
		checkLinuxRuntimeTrust(out, h, instance, pemBytes)
	}
	v := vmTrustCommand(endpoint, instance, &certFile{pem: pemBytes}, true)
	if v.what == "" {
		return
	}
	fmt.Fprintf(out, "[--  ] cannot check whether %s trusts the Instance CA for image pulls: its VM is out of reach\n", v.what)
	writeVMTrust(out, v, true, false)
}

// checkLinuxRuntimeTrust reports Docker's trust (h.etc's docker exists)
// when each registry host's certs.d holds groundfog-INSTANCE.crt matching
// the CA, and containerd's (h.etc's containerd exists) when each host's
// hosts.toml names the shared CA file and that file matches; a
// hosts.toml groundfog did not write, which `ca install` skips, gets the
// manual fix by name. With containerd it also says whether Kubernetes
// (CRI) pulls read those hosts.toml files (checkCRIConfigPath).
func checkLinuxRuntimeTrust(out io.Writer, h trustHost, instance string, pemBytes []byte) {
	etc := h.etc
	if etc == "" {
		etc = "/etc"
	}
	hosts := registryHosts()
	file := "groundfog-" + instance + ".crt"
	if h.isDir(filepath.Join(etc, "docker")) {
		missing := 0
		for _, host := range hosts {
			if !sameCert(filepath.Join(etc, "docker", "certs.d", host, file), pemBytes) {
				missing++
			}
		}
		if missing == 0 {
			fmt.Fprintf(out, "[ok  ] Instance CA trusted by Docker for %d registry hosts\n", len(hosts))
		} else {
			fmt.Fprintf(out, "[--  ] Instance CA not trusted by Docker for %d of %d registry hosts (run `groundfog ca install`)\n", missing, len(hosts))
		}
	}
	if h.isDir(filepath.Join(etc, "containerd")) {
		shared := etc + "/groundfog/" + file
		sharedOK := sameCert(shared, pemBytes)
		missing, needsInstall := 0, !sharedOK
		var manual []string
		for _, host := range hosts {
			name := filepath.Join(etc, "containerd", "certs.d", host, "hosts.toml")
			b, err := os.ReadFile(name)
			namesShared := err == nil && bytes.Contains(b, []byte(`"`+shared+`"`))
			if sharedOK && namesShared {
				continue
			}
			missing++
			if err == nil && !namesShared && !groundfogWrote(b) {
				manual = append(manual, name)
			} else {
				needsInstall = true
			}
		}
		if missing == 0 {
			fmt.Fprintf(out, "[ok  ] Instance CA trusted by containerd for %d registry hosts\n", len(hosts))
		} else {
			var fixes []string
			if needsInstall {
				fixes = append(fixes, "run `groundfog ca install`")
			}
			if len(manual) > 0 {
				fixes = append(fixes, "add `ca = \""+shared+"\"` to "+strings.Join(manual, ", ")+", which `groundfog ca install` does not change")
			}
			fmt.Fprintf(out, "[--  ] Instance CA not trusted by containerd for %d of %d registry hosts (%s)\n", missing, len(hosts), strings.Join(fixes, "; "))
		}
		writeCRICheck(out, checkCRIConfigPath(h), etc, true)
	}
}

// groundfogWrote reports whether a containerd hosts.toml carries the marker
// comment `ca install` writes, so that `ca install` replaces it.
func groundfogWrote(toml []byte) bool {
	for _, l := range strings.Split(string(toml), "\n") {
		if strings.HasPrefix(l, "# written by groundfog") {
			return true
		}
	}
	return false
}

// sameCert reports whether the file name holds the PEM certificate
// pemBytes. Surrounding whitespace is ignored: `ca install` writes the
// trimmed PEM plus a newline through a heredoc, whatever pemBytes ends with.
func sameCert(name string, pemBytes []byte) bool {
	b, err := os.ReadFile(name)
	return err == nil && bytes.Equal(bytes.TrimSpace(b), bytes.TrimSpace(pemBytes))
}

// systemBundles are the CA bundles update-ca-certificates and
// update-ca-trust generate. They are read directly, not through Go's
// system pool, so SSL_CERT_FILE (`groundfog env --trust`) cannot pass for
// OS trust.
var systemBundles = []string{
	"/etc/ssl/certs/ca-certificates.crt",
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem",
	"/etc/pki/tls/certs/ca-bundle.crt",
}

// osTrustsCA reports whether the OS trust store holds the CA (DER).
func osTrustsCA(der []byte) bool {
	if runtime.GOOS != "linux" {
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return false
		}
		_, err = cert.Verify(x509.VerifyOptions{KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
		return err == nil
	}
	for _, f := range systemBundles {
		rest, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for {
			var b *pem.Block
			if b, rest = pem.Decode(rest); b == nil {
				break
			}
			if bytes.Equal(b.Bytes, der) {
				return true
			}
		}
	}
	return false
}

// containerFacts is what doctor's network checks know of the emulator's
// container (#564). markers: the container marker files are present, so
// the host's files, OS and trust store are out of reach, and the runtime is
// reached through a mounted socket, even on the host's network.
// containerized: it is a Containerized Instance (runtime.DecideContainerized),
// whose addresses and sysctl are its own network namespace's. bridge: the
// runtime confirms the Instance's own container (lanbind.Bridge).
type containerFacts struct {
	markers, containerized, bridge bool
}

// checkLANBind reports the --lb-bind, --gke-bind, --ar-bind, --gfe-bind,
// --sql-bind and --link-bind addresses: what the running instance serves on them, otherwise whether
// the configured ones can be bound (an address of this host; privileged
// --lb-bind ports need the lb-lan relay, and --gfe-bind's 443 an
// unprivileged port start at or below it, or the gfe-lan relay, which
// needs hostRuntime: a container runtime that is not a VM runtime, for an
// emulator not in a container). In a Containerized Instance the addresses
// and the sysctl are the container's; on a bridge network they reach only
// container networks, and the fix says how to reach the LAN (#497). In
// any container the fix lists the addresses itself, since the image has no
// `ip`.
func checkLANBind(out io.Writer, report func(bool, string, string), cfg *config.Config, running, hasRuntime, hostRuntime bool, ctr containerFacts) {
	if running {
		c, err := clientFor(cfg)
		if err != nil {
			return
		}
		b, err := c.get("/_emu/v1/info")
		if err != nil {
			return
		}
		var i struct{ Endpoints map[string]string }
		_ = json.Unmarshal(b, &i)
		reportLANEndpoints(out, i.Endpoints)
		return
	}
	if !slices.ContainsFunc(cfg.LANBinds(), func(b config.LANBind) bool { return len(b.Addrs) > 0 }) {
		return
	}
	local := map[string]bool{}
	var lan []string
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				local[ipn.IP.String()] = true
				if !ipn.IP.IsLoopback() && !ipn.IP.IsLinkLocalUnicast() {
					lan = append(lan, ipn.IP.String())
				}
			}
		}
	}
	whose, fix := "this host", "pick one from "+listAddrsCmd(runtime.GOOS)
	switch {
	case ctr.containerized && ctr.markers:
		// The image has no `ip`, so the fix lists the addresses itself.
		whose, fix = "this container", "pick one of the container's addresses: "+strings.Join(lan, ", ")
		if len(lan) == 0 {
			fix = "attach the container to a network with an address beyond loopback (docker run --network)"
		}
	case ctr.containerized:
		whose = "this container"
	case ctr.markers:
		fix = "pick one of this host's addresses: " + strings.Join(lan, ", ")
		if len(lan) == 0 {
			fix = "give this host an address beyond loopback"
		}
	}
	if ctr.bridge {
		fix += "; these addresses reach only container networks: " + lanbind.Fix
	}
	for _, b := range cfg.LANBinds() {
		for _, a := range b.Addrs {
			ip := net.ParseIP(a)
			report(ip != nil && local[ip.String()], fmt.Sprintf("--%s %s is an address of %s", b.Flag, a, whose), fix)
		}
	}
	b, err := os.ReadFile("/proc/sys/net/ipv4/ip_unprivileged_port_start")
	if err != nil {
		return
	}
	start, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if _, set := cfg.PortSet(frontend.LANEndpoint); len(cfg.GFEBind) > 0 && !set {
		checkGFEPort(report, start, os.Geteuid() == 0, hostRuntime, ctr)
	}
	if len(cfg.LBBind) > 0 {
		checkLBPort(report, start, hasRuntime, ctr)
	}
}

// reportLANEndpoints prints what a running Instance serves on its LAN
// listeners, from its endpoints.
func reportLANEndpoints(out io.Writer, endpoints map[string]string) {
	for _, n := range sortedKeys(endpoints) {
		if name, ok := strings.CutPrefix(n, "lb-lan:"); ok {
			what := "forwarding rule " + name
			if svc, ok := strings.CutPrefix(name, "gke:"); ok {
				what = "LoadBalancer Service " + svc
			}
			fmt.Fprintf(out, "[ok  ] %s exposed beyond loopback on %s\n", what, endpoints[n])
		}
		if name, ok := strings.CutPrefix(n, "gke-lan:"); ok {
			fmt.Fprintf(out, "[ok  ] Kubernetes API of %s exposed beyond loopback on %s\n", name, endpoints[n])
		}
		if name, ok := strings.CutPrefix(n, "sql-lan:"); ok {
			fmt.Fprintf(out, "[ok  ] Cloud SQL instance %s exposed beyond loopback on %s (credentials required)\n", name, endpoints[n])
		}
		if n == "ar-lan" {
			fmt.Fprintf(out, "[ok  ] Artifact Registry registry exposed beyond loopback on %s (TLS, credentials required)\n", endpoints[n])
		}
		if n == frontend.LANEndpoint {
			fmt.Fprintf(out, "[ok  ] Google front end exposed beyond loopback on %s (TLS, credentials required)\n", endpoints[n])
		}
		if n == link.Endpoint {
			fmt.Fprintf(out, "[ok  ] link protocol exposed beyond loopback on %s (mutual TLS, paired Instances and Pairing requests only)\n", endpoints[n])
		}
	}
}

// checkLBPort reports whether --lb-bind's ports below start, the
// unprivileged port start, are relayed by the lb-lan container, which
// needs hasRuntime. In a container (ctr.markers), even on the host's
// network, the runtime is the host's, reached through its socket mounted
// in the container.
func checkLBPort(report func(bool, string, string), start int, hasRuntime bool, ctr containerFacts) {
	if start <= 80 {
		return
	}
	runtimeFix := "install a container runtime"
	if ctr.markers {
		runtimeFix = "mount the container runtime's socket (`docker run -v /var/run/docker.sock:/var/run/docker.sock`)"
	}
	report(hasRuntime, fmt.Sprintf("--lb-bind ports below %d relayed by the lb-lan container", start),
		runtimeFix+", or let the emulator bind them: "+sysctlFix(80, ctr.containerized))
}

// sysctlFix is the command that lets the emulator bind ports from port
// on: on the host, a container on the host's network included, or in a
// Containerized Instance (containerized), where the sysctl is the
// container's network namespace's, when it starts (#564).
func sysctlFix(port int, containerized bool) string {
	if containerized {
		return fmt.Sprintf("start the container with `docker run --sysctl net.ipv4.ip_unprivileged_port_start=%d`", port)
	}
	return fmt.Sprintf("sudo sysctl net.ipv4.ip_unprivileged_port_start=%d", port)
}

// checkGFEPort reports how --gfe-bind's port 443 is served on Linux,
// whose unprivileged port start is start: by the emulator, when it may bind
// it, otherwise by the gfe-lan relay (the LAN front-end relay) when there is
// a hostRuntime for it, otherwise not until the sysctl is lowered (the
// container's, in a Containerized Instance).
func checkGFEPort(report func(bool, string, string), start int, root, hostRuntime bool, ctr containerFacts) {
	if start > 443 && !root && hostRuntime {
		report(true, "--gfe-bind port 443 relayed by the gfe-lan container", "")
		return
	}
	report(start <= 443 || root, fmt.Sprintf("--gfe-bind port 443 can be bound (net.ipv4.ip_unprivileged_port_start is %d)", start),
		sysctlFix(443, ctr.containerized))
}

// listAddrsCmd is the command that lists this host's addresses on goos.
func listAddrsCmd(goos string) string {
	switch goos {
	case "linux":
		return "`ip -br addr`"
	case "windows":
		return "`ipconfig`"
	}
	return "`ifconfig`"
}

// checkRuntimeDetection reports the runtime endpoint detection picked and
// why, the others it found, and any it skipped because it serves Windows
// containers.
func checkRuntimeDetection(out io.Writer, report func(ok bool, what, fix string), det emuruntime.Detection, err error) {
	if err != nil {
		fix := "install Docker Engine >= 24, Docker Desktop, OrbStack, Colima or Podman >= 4.9 (needed only for GKE, Cloud SQL and Cloud NAT)"
		switch {
		case errors.Is(err, emuruntime.ErrWindowsContainers) && det.Source != "":
			fix = "or choose a runtime serving Linux containers (unset DOCKER_HOST or DOCKER_CONTEXT, or `docker context use`)"
		case errors.Is(err, emuruntime.ErrWindowsContainers):
			fix = "" // the error says what to do
		case det.Source != "":
			fix = "start that runtime, or choose a running one (unset DOCKER_HOST or DOCKER_CONTEXT, or `docker context use`)"
		}
		report(false, "container runtime: "+err.Error(), fix)
	} else {
		report(true, fmt.Sprintf("container runtime %s (chosen by %s)", det.Endpoint, det.Source), "")
	}
	if others := slices.DeleteFunc(slices.Clone(det.Found), func(s string) bool {
		return s == det.Endpoint || slices.Contains(det.Skipped, s)
	}); len(others) > 0 {
		fmt.Fprintf(out, "       also found: %s\n", strings.Join(others, ", "))
	}
	for _, s := range det.Skipped {
		fmt.Fprintf(out, "[--  ] skipped %s: serves Windows containers\n", s)
	}
}

// checkContainerized decides from f, once, whether the Instance is a
// Containerized Instance, for the network checks (#564), and warns when
// that is a guess from the marker files: in a container whose runtime is
// missing or can't find it, under --containerized=auto (#502).
func checkContainerized(out io.Writer, f emuruntime.ContainerizedFacts) containerFacts {
	d := emuruntime.DecideContainerized(f)
	if d.Guess != "" {
		fmt.Fprintln(out, "[WARN] "+d.Guess)
	}
	return containerFacts{markers: f.Markers, containerized: d.On,
		bridge: lanbind.Locate(d.On, f.Runtime && f.Found) == lanbind.Bridge}
}

// checkRuntimeArch notes a container runtime whose architecture is not the
// host's. Everything still works, but on a VM runtime the VM is emulated,
// so every container runs several times slower.
func checkRuntimeArch(out io.Writer, goos, hostArch, rtArch string) {
	if rtArch == "" {
		return
	}
	if rtArch == hostArch {
		fmt.Fprintf(out, "[ok  ] container runtime architecture linux/%s matches the host\n", rtArch)
		return
	}
	if goos != "darwin" {
		fmt.Fprintf(out, "[--  ] container runtime is linux/%s but the host is %s/%s; Sidecar agents and images are pulled for linux/%s\n", rtArch, goos, hostArch, rtArch)
		return
	}
	fmt.Fprintf(out, "[--  ] container runtime VM is linux/%s but this Mac is %s: the VM is emulated, so every container runs slowly; "+
		"recreate it for %s (Colima: `colima delete`, then `colima start --arch %s`; Docker Desktop, OrbStack and Podman: install the build for this Mac)\n",
		rtArch, hostArch, hostArch, vmArch(hostArch))
}

// checkCPUSet reports a runtime whose containers lack the cpuset cgroup
// controller, on which GKE nodes cannot start (#632).
func checkCPUSet(report func(bool, string, string), goos string, info emuruntime.Info) {
	if problem, fix := emuruntime.CPUSetProblem(info, goos); problem != "" {
		report(false, problem, fix)
	}
}

// machineArch is the host's GOARCH. An amd64 build under Rosetta on an
// Apple silicon Mac reports arm64, the architecture a VM runs natively.
func machineArch() string {
	if runtime.GOOS == "darwin" && runtime.GOARCH == "amd64" {
		if b, err := exec.Command("sysctl", "-n", "sysctl.proc_translated").Output(); err == nil && strings.TrimSpace(string(b)) == "1" {
			return "arm64"
		}
	}
	return runtime.GOARCH
}

// vmArch is Colima's (QEMU's) name for a GOARCH.
func vmArch(goarch string) string {
	switch goarch {
	case "arm64":
		return "aarch64"
	case "amd64":
		return "x86_64"
	}
	return goarch
}

// checkForeignCreds reports Foreign credentials that ADC would pick up
// (#247): a GOOGLE_APPLICATION_CREDENTIALS file from outside the Invalid
// universe, or gcloud's application-default credentials, which `groundfog
// env` overrides only while GOOGLE_APPLICATION_CREDENTIALS is unset.
func checkForeignCreds(out io.Writer, report func(bool, string, string)) {
	if p := os.Getenv(adcEnv); p != "" {
		why, err := foreignCredsFile(p)
		switch {
		case err != nil:
			report(false, adcEnv+": "+err.Error(), "point it at a readable key file, unset it, or run `eval \"$(groundfog env)\"` again")
		case why != "":
			report(false, adcEnv+": "+why, "unset it, or use a key created against groundfog; its token requests go to real Google")
		default:
			report(true, adcEnv+" is an emulator key", "")
		}
		return
	}
	if wk := wellKnownADC(); wk != "" {
		fmt.Fprintf(out, "[--  ] gcloud's application-default credentials at %s go to real Google; `eval \"$(groundfog env)\"` points ADC at an emulator key instead\n", wk)
	}
}

// checkPublicRoots reports where the Public roots that pods, Cloud Build
// steps and `groundfog env --trust` get come from: n certificates from src
// (#1138).
func checkPublicRoots(out io.Writer, src trust.Source, n int) {
	switch {
	case src.FallbackErr != nil:
		fmt.Fprintf(out, "[WARN] Public roots: %d certificates from %s, not the macOS keychain (%v); "+
			"pods, Cloud Build steps and `groundfog env --trust` may not trust every public site the host does\n", n, src.Where, src.FallbackErr)
	case n == 0:
		fmt.Fprintln(out, "[WARN] Public roots: none found; pods, Cloud Build steps and `groundfog env --trust` trust only the Instance CA")
	default:
		fmt.Fprintf(out, "[ok  ] Public roots: %d certificates from %s (an Instance reads them when it starts)\n", n, src.Where)
	}
}

// checkAbandoned is doctor's read-only report of Abandoned Instance IDs;
// err is FindAbandoned's.
func checkAbandoned(out io.Writer, found []instance.Abandoned, err error) {
	if err != nil {
		fmt.Fprintf(out, "[--  ] abandoned Instance IDs: cannot list runtime objects: %v\n", err)
		return
	}
	if len(found) == 0 {
		fmt.Fprintln(out, "[ok  ] no abandoned Instance IDs on the container runtime")
		return
	}
	for _, a := range found {
		fmt.Fprintf(out, "[WARN] abandoned Instance ID %s: %d container(s), %d network(s), %d volume(s)%s\n",
			a.ID, len(a.Containers), len(a.Networks), len(a.Volumes), abandonedNote(a))
	}
	fmt.Fprintln(out, "       fix: `groundfog prune` lists and removes them; their networks can push new instances onto fallback ranges")
}

// findAbandoned is FindAbandoned with doctor's time limit.
func findAbandoned(ctx context.Context, cl *emuruntime.Client) ([]instance.Abandoned, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return instance.FindAbandoned(ctx, cl, config.StateHome())
}
