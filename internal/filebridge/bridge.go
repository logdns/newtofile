package filebridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Request struct {
	Operation string `json:"operation"`
	Kind      string `json:"kind,omitempty"`
	Name      string `json:"name,omitempty"`
	Directory string `json:"directory,omitempty"`
}

type Response struct {
	Kinds     []string `json:"kinds"`
	Office    string   `json:"office"`
	Path      string   `json:"path"`
	Error     string   `json:"error"`
	Directory string   `json:"directory"`
	OpenAfter bool     `json:"openAfter"`
}

type Client struct{ Executable string }

func (c Client) Call(request Request) (Response, error) {
	var response Response
	data, err := json.Marshal(request)
	if err != nil {
		return response, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.Executable)
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return response, fmt.Errorf("文件服务不可用：%w", err)
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return response, fmt.Errorf("无法读取文件服务响应：%w", err)
	}
	if response.Error != "" {
		return response, errors.New(response.Error)
	}
	return response, nil
}

var TextKinds = []string{"txt", "md", "rtf", "json", "csv", "html"}

var officeKinds = []string{"docx", "xlsx", "pptx", "odt", "ods", "odp"}

func IsOfficeKind(kind string) bool { return slices.Contains(officeKinds, kind) }

func KnownKind(kind string) bool { return slices.Contains(TextKinds, kind) || IsOfficeKind(kind) }

// ParseURL never performs a write. Finder requests only prefill the visible form.
func ParseURL(raw string) (Request, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "newtofile" || u.User != nil || u.Path != "" || u.Fragment != "" {
		return Request{}, errors.New("无效的新建文件链接")
	}
	if u.Host == "settings" && u.RawQuery == "" {
		return Request{Operation: "settings"}, nil
	}
	q, err := url.ParseQuery(u.RawQuery)
	directory := q.Get("directory")
	if err != nil || u.Host != "create" || len(q) != 2 || len(q["type"]) != 1 || len(q["directory"]) != 1 ||
		!KnownKind(q.Get("type")) || !utf8.ValidString(directory) || !filepath.IsAbs(directory) ||
		strings.ContainsRune(directory, 0) {
		return Request{}, errors.New("无效的新建文件链接")
	}
	return Request{Operation: "create", Kind: q.Get("type"), Directory: directory}, nil
}
