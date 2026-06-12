// serveonce serves a single file over HTTP on 0.0.0.0:<port> and exits
// after the first successful retrieval. It prints loopback, LAN and any
// other reachable URLs so a remote client can grab the file.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
)

func localIPs() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4 == nil {
			continue
		}
		ips = append(ips, ip4.String())
	}
	return ips
}

func main() {
	port := flag.Int("port", 8765, "TCP port to listen on")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [-port N] <file>\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	path := flag.Arg(0)

	abs, err := filepath.Abs(path)
	if err != nil {
		log.Fatalf("resolve path: %v", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		log.Fatalf("stat: %v", err)
	}
	if info.IsDir() {
		log.Fatalf("%s is a directory; serveonce serves a single file", abs)
	}

	addr := fmt.Sprintf("0.0.0.0:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	urlPath := "/" + url.PathEscape(filepath.Base(abs))
	fmt.Printf("Serving %s\n", abs)
	fmt.Printf("  http://127.0.0.1:%d%s\n", *port, urlPath)
	for _, ip := range localIPs() {
		fmt.Printf("  http://%s:%d%s\n", ip, *port, urlPath)
	}

	done := make(chan struct{})
	var once sync.Once
	finish := func() { once.Do(func() { close(done) }) }

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		f, err := os.Open(abs)
		if err != nil {
			http.Error(w, "open: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
		w.Header().Set("Content-Disposition",
			fmt.Sprintf(`inline; filename=%q`, filepath.Base(abs)))

		if r.Method == http.MethodHead {
			return
		}
		if _, err := io.Copy(w, f); err != nil {
			log.Printf("send: %v", err)
			return
		}
		log.Printf("served to %s", r.RemoteAddr)
		finish()
	})

	srv := &http.Server{Handler: mux}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-done
	_ = srv.Close()
	fmt.Println("Served once; exiting.")
}
