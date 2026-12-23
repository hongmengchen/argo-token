package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

type rpcRequest struct {
	Protocol int               `json:"protocol"`
	ID       any               `json:"id"`
	Method   string            `json:"method"`
	Args     []json.RawMessage `json:"args"`
}

type rpcResponse struct {
	Protocol int    `json:"protocol"`
	ID       any    `json:"id"`
	Value    any    `json:"value,omitempty"`
	Error    string `json:"error,omitempty"`
}

func runHDService(in io.Reader, out io.Writer) int {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{Protocol: 2, Error: "请求 JSON 无效"})
			continue
		}
		if req.Protocol != 2 {
			_ = enc.Encode(rpcResponse{Protocol: 2, ID: req.ID, Error: "不支持的协议版本"})
			continue
		}
		if req.Method == "$hello" {
			_ = enc.Encode(rpcResponse{Protocol: 2, ID: req.ID, Value: map[string]any{"protocol": 2, "id": "argo-token"}})
			continue
		}
		val, err := handleHDMethod(req.Method, req.Args)
		if err != nil {
			_ = enc.Encode(rpcResponse{Protocol: 2, ID: req.ID, Error: err.Error()})
			continue
		}
		_ = enc.Encode(rpcResponse{Protocol: 2, ID: req.ID, Value: val})
	}
	return 0
}

func handleHDMethod(method string, args []json.RawMessage) (any, error) {
	switch method {
	case "status":
		cfg, cfgPath, ok, err := readConfig()
		if err != nil {
			return nil, err
		}
		envP, _ := envPath()
		tok, tokErr := readToken(cfg.TokenFile)
		res := map[string]any{
			"version":      version,
			"configExists": ok,
			"configPath":   shortenHome(cfgPath),
			"server":       cfg.Server,
			"tokenFile":    shortenHome(cfg.TokenFile),
			"tokenPresent": tokErr == nil,
			"tokenMasked":  "",
			"tokenInfo":    fileInfo(cfg.TokenFile),
			"grpcWeb":      cfg.GRPCWeb,
			"envFile":      shortenHome(envP),
		}
		if tokErr == nil {
			res["tokenMasked"] = maskToken(tok)
		}
		return res, nil

	case "check":
		cfg, _, _, err := readConfig()
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(cfg.Server) == "" {
			return map[string]any{"ok": false, "status": "missing", "error": "尚未配置 Argo CD 服务器地址"}, nil
		}
		tok, err := readToken(cfg.TokenFile)
		if err != nil {
			return map[string]any{"ok": false, "status": "missing", "error": "尚未保存 token"}, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		id, err := verify(ctx, cfg.Server, tok)
		if err != nil {
			status := "unknown"
			if errors.Is(err, ErrAuth) {
				status = "invalid"
			}
			return map[string]any{"ok": false, "status": status, "error": err.Error()}, nil
		}
		return map[string]any{
			"ok":            true,
			"status":        "ok",
			"server":        cfg.Server,
			"user":          id.User,
			"issuer":        id.Issuer,
			"serverVersion": id.ServerVersion,
		}, nil

	case "set":
		if len(args) == 0 {
			return nil, errors.New("缺少参数")
		}
		var input struct {
			Server   string `json:"server"`
			Token    string `json:"token"`
			GRPCWeb  *bool  `json:"grpcWeb"`
			NoVerify bool   `json:"noVerify"`
		}
		if err := json.Unmarshal(args[0], &input); err != nil {
			return nil, errors.New("参数格式无效")
		}
		cfg, _, _, err := readConfig()
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(input.Server) != "" {
			cfg.Server = strings.TrimSpace(input.Server)
		}
		if strings.TrimSpace(cfg.Server) == "" {
			return nil, errors.New("请填写 Argo CD 服务器地址")
		}
		cfg.Server = normalizeServer(cfg.Server)
		if input.GRPCWeb != nil {
			cfg.GRPCWeb = *input.GRPCWeb
		}
		raw := normalizeToken(input.Token)
		if raw == "" {
			return nil, errors.New("请粘贴 token")
		}
		var verified any
		if !input.NoVerify {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			id, err := verify(ctx, cfg.Server, raw)
			if err != nil {
				return nil, err
			}
			verified = map[string]any{
				"user":          id.User,
				"issuer":        id.Issuer,
				"serverVersion": id.ServerVersion,
			}
		}
		if _, _, err := saveCredentials(cfg, raw); err != nil {
			return nil, err
		}
		return map[string]any{
			"ok":          true,
			"server":      cfg.Server,
			"tokenMasked": maskToken(raw),
			"verified":    verified,
		}, nil

	case "clear":
		cfg, _, _, err := readConfig()
		if err != nil {
			return nil, err
		}
		if err := os.Remove(cfg.TokenFile); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	default:
		return nil, errors.New("不支持的方法: " + method)
	}
}
