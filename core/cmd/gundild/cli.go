package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/monarsh/gundil-network/core/api"
)

const cliUsage = `Usage: gundild <command> [args]

Without a command, gundild runs the daemon (needs root).
Commands talk to the running daemon on ` + api.DefaultAddr + ` (set GUNDIL_API to change it).

  status                 show this peer, the network code and all peers
  join <key> [name]      set the network key (and device name), then connect
  up                     connect
  down                   disconnect (stays down after a restart)
  newkey                 print a new random network key
  set name <name>        change the device name
  set key <key>          change the network key
  set subnets <a,b|none> share local subnets, e.g. 192.168.1.0/24 (subnet router)
  set accept-routes <on|off>  use subnets that other peers share
  config                 print the config as JSON (keys hidden; add --show-keys to show)
  logs [-f]              print the daemon log (-f: follow)
  version                print the version
`

var cliCommands = map[string]bool{"status": true, "join": true, "up": true, "down": true, "newkey": true,
	"set": true, "config": true, "logs": true, "version": true, "help": true, "-h": true, "--help": true}

func apiAddr() string {
	if a := os.Getenv("GUNDIL_API"); a != "" {
		return a
	}
	return api.DefaultAddr
}

func call(method, path string, body any) (map[string]any, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, "http://"+apiAddr()+path, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set(api.HeaderName, "1")
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("daemon not reachable on %s (start it: sudo systemctl start gundild): %w", apiAddr(), err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if e, ok := out["error"].(string); ok && e != "" {
		return out, errors.New(e)
	}
	return out, nil
}

func runCLI(args []string) int {
	if err := cli(args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}

func cli(args []string) error {
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(cliUsage)
		return nil
	case "status":
		st, err := call("GET", "/api/status", nil)
		if err != nil {
			return err
		}
		printStatus(st)
		return nil
	case "up":
		if _, err := call("POST", "/api/up", nil); err != nil {
			return err
		}
		fmt.Println("connected")
		return nil
	case "down":
		if _, err := call("POST", "/api/down", nil); err != nil {
			return err
		}
		fmt.Println("disconnected")
		return nil
	case "newkey":
		r, err := call("GET", "/api/newkey", nil)
		if err != nil {
			return err
		}
		fmt.Println(r["key"])
		return nil
	case "join":
		if len(args) < 2 {
			return errors.New("usage: gundild join <key> [name]")
		}
		upd := map[string]any{"networkKey": args[1]}
		if len(args) > 2 {
			upd["name"] = strings.Join(args[2:], " ")
		}
		if err := updateConfig(upd); err != nil {
			return err
		}
		if _, err := call("POST", "/api/up", nil); err != nil {
			return err
		}
		st, err := call("GET", "/api/status", nil)
		if err == nil {
			fmt.Printf("joined network %v\n", st["network"])
		}
		return nil
	case "set":
		if len(args) < 3 {
			return errors.New("usage: gundild set <name|key|subnets|accept-routes> <value>")
		}
		v := strings.Join(args[2:], " ")
		upd := map[string]any{}
		switch args[1] {
		case "name":
			upd["name"] = v
		case "key":
			upd["networkKey"] = v
		case "subnets":
			subs := []string{}
			if v != "none" && v != "" {
				for _, s := range strings.Split(v, ",") {
					if s = strings.TrimSpace(s); s != "" {
						subs = append(subs, s)
					}
				}
			}
			upd["subnets"] = subs
		case "accept-routes":
			switch strings.ToLower(v) {
			case "on", "true", "yes", "1":
				upd["acceptRoutes"] = true
			case "off", "false", "no", "0":
				upd["acceptRoutes"] = false
			default:
				return errors.New("use on or off")
			}
		default:
			return fmt.Errorf("unknown setting %q", args[1])
		}
		if err := updateConfig(upd); err != nil {
			return err
		}
		fmt.Println("saved")
		return nil
	case "config":
		c, err := call("GET", "/api/config", nil)
		if err != nil {
			return err
		}
		if len(args) < 2 || args[1] != "--show-keys" {
			for _, k := range []string{"privateKey", "networkKey"} {
				if s, _ := c[k].(string); s != "" {
					c[k] = "(hidden)"
				}
			}
		}
		b, _ := json.MarshalIndent(c, "", "  ")
		fmt.Println(string(b))
		return nil
	case "logs":
		follow := len(args) > 1 && (args[1] == "-f" || args[1] == "--follow")
		seen := []string{}
		for {
			r, err := call("GET", "/api/logs", nil)
			if err != nil {
				return err
			}
			lines := toStrings(r["lines"])
			for _, l := range newLines(seen, lines) {
				fmt.Println(l)
			}
			seen = lines
			if !follow {
				return nil
			}
			time.Sleep(time.Second)
		}
	}
	return fmt.Errorf("unknown command %q (see gundild help)", args[0])
}

// updateConfig reads the config, applies changes and saves it.
func updateConfig(upd map[string]any) error {
	c, err := call("GET", "/api/config", nil)
	if err != nil {
		return err
	}
	for k, v := range upd {
		c[k] = v
	}
	_, err = call("PUT", "/api/config", c)
	return err
}

func toStrings(v any) []string {
	out := []string{}
	if l, ok := v.([]any); ok {
		for _, x := range l {
			out = append(out, fmt.Sprint(x))
		}
	}
	return out
}

// newLines returns the lines of cur that come after the end of prev.
func newLines(prev, cur []string) []string {
	if len(prev) == 0 {
		return cur
	}
	last := prev[len(prev)-1]
	for i := len(cur) - 1; i >= 0; i-- {
		if cur[i] == last {
			return cur[i+1:]
		}
	}
	return cur
}

func printStatus(st map[string]any) {
	fmt.Printf("version   %v\n", st["version"])
	fmt.Printf("network   %v\n", orDash(st["network"]))
	if e, _ := st["error"].(string); e != "" {
		fmt.Printf("error     %s\n", e)
	}
	eng, _ := st["engine"].(map[string]any)
	if st["running"] != true || eng == nil {
		fmt.Println("state     disconnected")
		return
	}
	relays, _ := eng["relays"].([]any)
	ok := 0
	for _, r := range relays {
		if m, _ := r.(map[string]any); m["ok"] == true {
			ok++
		}
	}
	fmt.Println("state     connected")
	fmt.Printf("name      %v\n", eng["name"])
	fmt.Printf("ip        %v\n", eng["ip"])
	fmt.Printf("relays    %d/%d\n", ok, len(relays))
	if s := toStrings(eng["subnets"]); len(s) > 0 {
		fmt.Printf("sharing   %s\n", strings.Join(s, ", "))
	}
	if s := toStrings(eng["routes"]); len(s) > 0 {
		fmt.Printf("routes    %s\n", strings.Join(s, ", "))
	}
	if w, _ := eng["warning"].(string); w != "" {
		fmt.Printf("warning   %s\n", w)
	}
	peers, _ := eng["peers"].([]any)
	fmt.Printf("\npeers (%d)\n", len(peers))
	if len(peers) == 0 {
		return
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tIP\tSTATE\tPATH\tRTT\tSUBNETS\tOS")
	for _, p := range peers {
		m, _ := p.(map[string]any)
		rtt := "-"
		if v, _ := m["rttMs"].(float64); v > 0 {
			rtt = fmt.Sprintf("%.0fms", v)
		}
		subs := strings.Join(toStrings(m["subnets"]), ",")
		if subs == "" {
			subs = "-"
		}
		fmt.Fprintf(tw, "%v\t%v\t%v\t%v\t%s\t%s\t%v\n", m["name"], m["ip"], m["state"], m["path"], rtt, subs, m["os"])
	}
	tw.Flush()
}

func orDash(v any) string {
	if s, _ := v.(string); s != "" {
		return s
	}
	return "-"
}
