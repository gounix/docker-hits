/*
MIT License

Copyright (c) 2026 gounix

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/

package consumer

import (
	"docker-hits/data"
	"fmt"
	"log/slog"
	"net/http"
)

const promHeader = `# HELP docker_pull_count number of pulls of a docker repo
# TYPE docker_pull_count gauge
# HELP docker_star_count number of stars of a docker repo
# TYPE docker_star_count gauge`

var interval int

func logRequest(r *http.Request) {
	slog.Info("consumer.logRequest","host", r.Host, "method", r.Method, "url", r.URL.Path, "userAgent", r.UserAgent())
}

func sendPromLines(w http.ResponseWriter, entry data.RepoT) {
	var str string

	str = fmt.Sprintf("docker_pull_count{docker_namespace=\"%s\",repo=\"%s\"} %d\n", entry.Namespace, entry.Name, entry.PullCount)
	fmt.Fprintf(w, str)
	slog.Info("sendPromLines", "str", str)

	str = fmt.Sprintf("docker_star_count{docker_namespace=\"%s\",repo=\"%s\"} %d\n", entry.Namespace, entry.Name, entry.StarCount)
	fmt.Fprintf(w, str)
	slog.Info("sendPromLines", "str", str)
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {

	logRequest(r)
	dat := data.Get()

	fmt.Fprintln(w, promHeader)
	for _, value := range dat.Results {
		sendPromLines(w, value)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	if data.Alive(interval) {
		fmt.Fprintf(w, "OK")
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}

func Get(port int, intrvl int) {
	interval = intrvl
	http.HandleFunc("/metrics", metricsHandler)
	http.HandleFunc("/health", healthHandler)
	addr := fmt.Sprintf(":%d", port)
	http.ListenAndServe(addr, nil)
}

