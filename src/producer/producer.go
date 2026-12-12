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

package producer

import (
	"encoding/json"
	"fmt"
	"docker-hits/data"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const (
	urlFormat = "https://hub.docker.com/v2/repositories/%s"
)

func GetDataImage(image string) {
	var total data.DockerT
	var dat data.RepoT

	slog.Info("producer.GetDataImage", "image", image)
	url := fmt.Sprintf(urlFormat, image)

	slog.Info("producer.GetDataImage", "url", url)
	resp, err := http.Get(url)
	if err != nil {
		slog.Error("producer.GetDataImage", "error", err)
		return
	}

	if resp.StatusCode != 200 {
		slog.Error("producer.GetDataImage", "status", resp.Status)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("producer.GetDataImage readAll", "err", err)
		return
	}

	err = json.Unmarshal(body, &dat)
	if err != nil {
		slog.Error("producer.GetDataImage json", "err", err)
		return
	}

	total.Count = 1
	total.Results = append(total.Results, dat)
	slog.Info("producer.GetDataImage", "new", dat)
	resp.Body.Close()

	data.Put(total)
}

func GetDataNamespace(namespace string) {

	var total data.DockerT

	slog.Info("producer.GetDataNamespace", "namespace", namespace)
	url := fmt.Sprintf(urlFormat, namespace)

	for {
		var dat data.DockerT

		slog.Info("producer.GetDataNamespace", "url", url)
		resp, err := http.Get(url)
		if err != nil {
			slog.Error("producer.GetDataNamespace", "error", err)
			return
		}

		if resp.StatusCode != 200 {
			slog.Error("producer.GetDataImage", "status", resp.Status)
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			slog.Error("producer.GetDataNamespace readAll", "err", err)
			return
		}

		err = json.Unmarshal(body, &dat)
		if err != nil {
			slog.Error("producer.GetDataNamespace json", "err", err)
			return
		}

		total.Count = dat.Count
		slog.Info("GetDataNamespace", "new", len(dat.Results))
		total.Results = append(total.Results, dat.Results...)
		resp.Body.Close()
		url = dat.Next
		slog.Info("GetDataNamespace", "next", url)
		if dat.Next == "" {
			slog.Info("GetDataNamespace", "entries", len(total.Results))
			break
		}
	}
	slog.Info("GetDataNamespace", "total", total)
	data.Put(total)
}

func Put(interval int, namespace string, image string) {
	for {
		if image == "" {
			GetDataNamespace(namespace)
		} else {
			GetDataImage(image)
		}
		time.Sleep(time.Duration(interval) * time.Second)
	}
}
