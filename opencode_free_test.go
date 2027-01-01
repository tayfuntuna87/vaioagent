package main

import (
	"testing"
)

func TestParseOpenCodeFreeModelsJSON(t *testing.T) {
	sample := []byte(`{
		"data": [
			{"id":"deepseek-v4.1-flash-free","name":"DeepSeek V4.1 Flash Free","cost":{"text":{"input":{"price":0},"output":{"price":0}}},"api":{"chat-completions":{"base_url":"https://opencode.ai/inference/openai/v1"}}},
			{"id":"paid-model","name":"Paid Model","cost":{"text":{"input":{"price":2},"output":{"price":8}}},"api":{"chat-completions":{"base_url":"https://opencode.ai/inference/go/openai/v1"}}}
		]
	}`)
	list, err := parseOpenCodeFreeModelsJSON(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 || list[0].ID != "deepseek-v4.1-flash-free" {
		t.Fatalf("unexpected free list: %+v", list)
	}
	if !isFreeOpenCodeModel("deepseek-v4.1-flash-free") {
		t.Fatal("expected free model to be detected")
	}
}

func TestDescribeCall(t *testing.T) {
	a := call{}
	a.Function.Name = "run_shell"
	a.Function.Arguments = `{"command":"mkdir -p /sdcard/tayfun"}`
	if got := describeCall(a); got != "$ mkdir -p /sdcard/tayfun" {
		t.Fatalf("unexpected shell description: %q", got)
	}
	b := call{}
	b.Function.Name = "write_file"
	b.Function.Arguments = `{"path":"/sdcard/test.txt","content":"hi"}`
	if got := describeCall(b); got != "write: /sdcard/test.txt" {
		t.Fatalf("unexpected write description: %q", got)
	}
}
