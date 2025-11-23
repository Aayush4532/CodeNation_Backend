package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type BatchSubmission struct {
	SourceCode     string `json:"source_code"`
	LanguageId     int    `json:"language_id"`
	Stdin          string `json:"stdin"`
	ExpectedOutput string `json:"expected_output"`
}

type SubmitStatus struct {
	Token         string `json:"token"`
	StatusId      int    `json:"status_id"`
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	CompileOutput string `json:"compile_output"`
}

const JUDGE0_KEY = "177e0a6d42mshb45b036233d5984p1042b0jsnefd4c1ffb8b8"          
const JUDGE0_HOST = "judge0-ce.p.rapidapi.com"
const JUDGE0_URL = "https://judge0-ce.p.rapidapi.com"

var httpClient = &http.Client{Timeout: 60 * time.Second}


func setJudgeHeaders(req *http.Request) {
	req.Header.Set("x-rapidapi-key", JUDGE0_KEY)
	req.Header.Set("x-rapidapi-host", JUDGE0_HOST)
	req.Header.Set("Content-Type", "application/json")
}

func GetLanguageByID(lang string) int {
	switch strings.ToLower(lang) {
	case "c++", "cpp":
		return 54
	case "java":
		return 62
	case "javascript", "js", "node":
		return 63
	case "python", "py":
		return 71
	case "c":
		return 50
	default:
		return 63
	}
}

func SubmitBatch(ctx context.Context, submissions []BatchSubmission) ([]string, error) {

	if len(submissions) == 0 {
		return nil, errors.New("no submissions provided")
	}

	url := JUDGE0_URL + "/submissions/batch?base64_encoded=false&fields=*"

	bodyData := map[string]interface{}{
		"submissions": submissions,
	}

	bodyBytes, _ := json.Marshal(bodyData)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	setJudgeHeaders(req)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	resBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("judge0 error: %s", string(resBytes))
	}


	var arr []map[string]interface{}
	json.Unmarshal(resBytes, &arr)

	var tokens []string
	for _, item := range arr {
		tokens = append(tokens, item["token"].(string))
	}

	return tokens, nil
}

func SubmitToken(ctx context.Context, tokens []string) ([]SubmitStatus, error) {

	joined := strings.Join(tokens, ",")
	url := fmt.Sprintf(
		"%s/submissions/batch?tokens=%s&base64_encoded=false&fields=token,status_id,stdout,stderr,compile_output",
		JUDGE0_URL,
		joined,
	)

	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	setJudgeHeaders(req)

	for i := 0; i < 15; i++ {

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)

		var data map[string]interface{}
		json.Unmarshal(body, &data)

		subArr, ok := data["submissions"].([]interface{})
		if !ok {
			time.Sleep(1 * time.Second)
			continue
		}

		var results []SubmitStatus

		allDone := true
		for _, v := range subArr {
			m := v.(map[string]interface{})

			status := SubmitStatus{
				Token:         m["token"].(string),
				StatusId:      int(m["status_id"].(float64)),
				Stdout:        getStr(m["stdout"]),
				Stderr:        getStr(m["stderr"]),
				CompileOutput: getStr(m["compile_output"]),
			}

			if status.StatusId <= 2 {
				allDone = false
			}

			results = append(results, status)
		}

		if allDone {
			return results, nil
		}

		time.Sleep(1 * time.Second)
	}

	return nil, errors.New("judge0 timeout")
}

func getStr(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}