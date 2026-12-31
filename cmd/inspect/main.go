package main
import ("crypto/tls"; "fmt"; "os"; "strings")
func main() {
	b, _ := os.ReadFile(os.Args[1])
	var out strings.Builder
	for _, l := range strings.Split(string(b), "\n") {
		h := strings.TrimSpace(strings.TrimPrefix(l, "- "))
		if h == "" { continue }
		c, err := tls.Dial("tcp", h+":443", nil)
		if err == nil { fmt.Fprintf(&out, "%s\t%d\n", h, len(c.ConnectionState().PeerCertificates)); c.Close() }
	}
	os.WriteFile("/tmp/tls.tsv.tmp", []byte(out.String()), 0600); os.Rename("/tmp/tls.tsv.tmp", "tls.tsv"); fmt.Print(out.String())
}