package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
)

type responseStreamEvent struct {
	Type         string   `json:"type"`
	OutputIndex  int      `json:"output_index"`
	ContentIndex int      `json:"content_index"`
	Delta        string   `json:"delta"`
	Text         string   `json:"text"`
	Response     apiReply `json:"response"`
}

type responseTextIndex struct{ output, content int }

func readResponsesStream(body io.Reader) (apiReply, error) {
	limited := &io.LimitedReader{R: body, N: maxResponseBytes + 1}
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 4096), maxResponseBytes+1)
	textParts := make(map[responseTextIndex]*strings.Builder)
	var eventName string
	var data []string
	for scanner.Scan() {
		if limited.N == 0 {
			return apiReply{}, errors.New("API 流式响应过大")
		}
		line := scanner.Text()
		if line != "" {
			field, value, _ := strings.Cut(line, ":")
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "event":
				eventName = value
			case "data":
				data = append(data, value)
			}
			continue
		}

		name, payload := eventName, strings.Join(data, "\n")
		eventName, data = "", nil
		if payload == "" {
			continue
		}
		if payload == "[DONE]" {
			break
		}
		var event responseStreamEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			return apiReply{}, errors.New("API 流式响应事件格式有误")
		}
		if event.Type == "" {
			event.Type = name
		}

		switch event.Type {
		case "response.output_text.delta", "response.output_text.done":
			index := responseTextIndex{event.OutputIndex, event.ContentIndex}
			part := textParts[index]
			if part == nil {
				part = &strings.Builder{}
				textParts[index] = part
			}
			if event.Type == "response.output_text.done" && event.Text != "" {
				part.Reset()
				part.WriteString(event.Text)
			} else {
				part.WriteString(event.Delta)
			}
		case "response.completed":
			reply := event.Response
			if reply.OutputText == "" {
				reply.OutputText = joinResponseText(textParts)
			}
			return reply, nil
		case "response.failed", "response.incomplete", "error":
			return apiReply{}, errors.New("API 流式响应未生成完整文案")
		}
	}

	if limited.N == 0 {
		return apiReply{}, errors.New("API 流式响应过大")
	}
	if err := scanner.Err(); err != nil {
		if os.IsTimeout(err) {
			return apiReply{}, errors.New("读取 API 流式响应超时")
		}
		return apiReply{}, errors.New("读取 API 流式响应失败")
	}
	return apiReply{}, errors.New("API 流式响应提前结束，未收到 response.completed")
}

func joinResponseText(textParts map[responseTextIndex]*strings.Builder) string {
	keys := make([]responseTextIndex, 0, len(textParts))
	for key, value := range textParts {
		if value.Len() > 0 {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b responseTextIndex) int {
		if a.output != b.output {
			return cmp.Compare(a.output, b.output)
		}
		return cmp.Compare(a.content, b.content)
	})
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, textParts[key].String())
	}
	return strings.Join(parts, "\n")
}
