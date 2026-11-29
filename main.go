package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type etherpadReply struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type config struct {
	listen     string
	etherpad   string
	apiVersion string
	apiKey     string
	timeout    time.Duration
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadConfig() config {
	return config{
		listen:     env("LISTEN", ":8080"),
		etherpad:   env("ETHERPAD_URL", "http://writer.friedmicro-lab.org"),
		apiVersion: env("ETHERPAD_API_VERSION", "1.2.1"),
		apiKey:     os.Getenv("ETHERPAD_API_KEY"),
		timeout:    10 * time.Second,
	}
}

func (c config) apiURL(method string, params map[string]string) string {
	u := c.etherpad + "/api/" + c.apiVersion + "/" + method
	q := []string{"apikey=" + c.apiKey}
	for k, v := range params {
		q = append(q, k+"="+v)
	}
	return u + "?" + strings.Join(q, "&")
}

func (c config) call(method string, params map[string]string, out interface{}) error {
	if c.apiKey == "" {
		return errors.New("ETHERPAD_API_KEY is not set")
	}
	client := &http.Client{Timeout: c.timeout}
	resp, err := client.Get(c.apiURL(method, params))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("etherpad returned " + resp.Status)
	}

	var reply etherpadReply
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return err
	}
	if reply.Code != 0 {
		return errors.New("etherpad " + method + ": " + reply.Message)
	}
	if out != nil && reply.Data != nil {
		return json.Unmarshal(reply.Data, out)
	}
	return nil
}

func (c config) listPads() ([]string, error) {
	var data struct {
		PadIDs []string `json:"padIDs"`
	}
	if err := c.call("listAllPads", nil, &data); err != nil {
		return nil, err
	}
	return data.PadIDs, nil
}

func (c config) padText(padID string) (string, error) {
	var data struct {
		Text string `json:"text"`
	}
	if err := c.call("getText", map[string]string{"padID": padID}, &data); err != nil {
		return "", err
	}
	return data.Text, nil
}

func (c config) allContent() (map[string]string, error) {
	ids, err := c.listPads()
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		text, err := c.padText(id)
		if err != nil {
			return nil, err
		}
		out[id] = text
	}
	return out, nil
}

func main() {
	cfg := loadConfig()

	mux := http.NewServeMux()
	cache := newLastResponseCache()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/get-all-documents", cache.wrap("/get-all-documents", func(w http.ResponseWriter, _ *http.Request) {
		ids, err := cfg.listPads()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"padIDs": ids})
	}))

	mux.HandleFunc("/get-all-content", cache.wrap("/get-all-content", func(w http.ResponseWriter, _ *http.Request) {
		content, err := cfg.allContent()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(content)
	}))

	mux.HandleFunc("/get-page-document", cache.wrap("/get-page-document", func(w http.ResponseWriter, r *http.Request) {
		padID := r.URL.Query().Get("padID")
		if padID == "" {
			http.Error(w, "missing padID query parameter", http.StatusBadRequest)
			return
		}
		text, err := cfg.padText(padID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"padID": padID, "text": text})
	}))

	log.Printf("writer-api listening on %s (etherpad=%s api=%s)", cfg.listen, cfg.etherpad, cfg.apiVersion)
	if err := http.ListenAndServe(cfg.listen, mux); err != nil {
		log.Fatal(err)
	}
}
