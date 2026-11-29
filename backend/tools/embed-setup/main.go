// Command embed-setup warms the fastembed model cache so the daemon
// never downloads at runtime. The cache lives UNDER THE DAEMON HOME
// (<home>/data/cache/fastembed — daemon-parity-2 D-N4): --home, else
// ZBOT_HOME, else ~/.zbot (the daemon's own resolution rule). Optional:
// on failure the daemon runs in keyword+graph recall (degraded) mode.
package main

import (
	"flag"
	"fmt"
	"os"

	"zbot/backend/chitta"
	"zbot/backend/internal/config"
)

func main() {
	homeFlag := flag.String("home", "", "z-Bot home root (default ~/.zbot; ZBOT_HOME also honored)")
	flag.Parse()
	home, err := config.ResolveHome(*homeFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "embed-setup:", err)
		os.Exit(1)
	}
	dir := chitta.EmbedModelDir(home)
	e, err := chitta.NewFastEmbedder("BAAI/bge-small-en-v1.5", dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "embed-setup:", err)
		os.Exit(1)
	}
	_ = e.Close()
	fmt.Println("embed model cache warm:", dir)
}
