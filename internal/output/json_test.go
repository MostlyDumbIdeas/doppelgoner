package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

func TestWriteJSON(t *testing.T) {
	modTime := time.Date(2024, 12, 15, 10, 30, 0, 0, time.UTC)
	hash := [32]byte{0xa1, 0xb2, 0xc3, 0xd4}

	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Hash: hash,
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/home/user/file1.txt", Size: 1024, ModTime: modTime, IsSuggestedKeep: true},
					{Path: "/home/user/file2.txt", Size: 1024, ModTime: modTime, IsSuggestedKeep: false},
				},
			},
		},
		TotalFiles:  100,
		TotalSize:   102400,
		Reclaimable: 1024,
		Duration:    5 * time.Second,
		Directories: 10,
	}

	var buf bytes.Buffer
	err := WriteJSON(&buf, result, "1.0.0")
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	var output map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &output)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if output["version"] != "1.0.0" {
		t.Errorf("Version = %q, want %q", output["version"], "1.0.0")
	}

	scanned := output["scanned"].(map[string]interface{})
	if int(scanned["files"].(float64)) != 100 {
		t.Errorf("Scanned.Files = %v, want %d", scanned["files"], 100)
	}

	if int(scanned["directories"].(float64)) != 10 {
		t.Errorf("Scanned.Directories = %v, want %d", scanned["directories"], 10)
	}

	if int(scanned["duration_ms"].(float64)) != 5000 {
		t.Errorf("Scanned.DurationMs = %v, want %d", scanned["duration_ms"], 5000)
	}

	groups := output["groups"].([]interface{})
	if len(groups) != 1 {
		t.Fatalf("len(Groups) = %d, want %d", len(groups), 1)
	}

	group := groups[0].(map[string]interface{})
	if int(group["count"].(float64)) != 2 {
		t.Errorf("Groups[0].Count = %v, want %d", group["count"], 2)
	}

	files := group["files"].([]interface{})
	file0 := files[0].(map[string]interface{})
	if file0["is_suggested_keep"] != true {
		t.Error("Groups[0].Files[0].IsSuggestedKeep should be true")
	}

	summary := output["summary"].(map[string]interface{})
	if int(summary["duplicate_groups"].(float64)) != 1 {
		t.Errorf("Summary.DuplicateGroups = %v, want %d", summary["duplicate_groups"], 1)
	}

	if int(summary["reclaimable_bytes"].(float64)) != 1024 {
		t.Errorf("Summary.ReclaimableBytes = %v, want %d", summary["reclaimable_bytes"], 1024)
	}
}

func TestWriteJSONEmpty(t *testing.T) {
	result := &scan.ScanResult{
		Groups:      []scan.DuplicateGroup{},
		TotalFiles:  50,
		TotalSize:   51200,
		Reclaimable: 0,
		Duration:    2 * time.Second,
	}

	var buf bytes.Buffer
	err := WriteJSON(&buf, result, "1.0.0")
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	var output map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &output)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	groups := output["groups"].([]interface{})
	if len(groups) != 0 {
		t.Errorf("len(Groups) = %d, want %d", len(groups), 0)
	}

	summary := output["summary"].(map[string]interface{})
	if int(summary["duplicate_groups"].(float64)) != 0 {
		t.Errorf("Summary.DuplicateGroups = %v, want %d", summary["duplicate_groups"], 0)
	}
}

func TestWriteJSONWithErrors(t *testing.T) {
	errTime := time.Date(2024, 12, 15, 10, 30, 0, 0, time.UTC)

	result := &scan.ScanResult{
		Groups:      []scan.DuplicateGroup{},
		TotalFiles:  50,
		TotalSize:   51200,
		Reclaimable: 0,
		Duration:    2 * time.Second,
		Errors: []scan.ScanError{
			{
				Path:     "/protected/file.txt",
				Category: scan.ErrPermission,
				Err:      &testError{msg: "access denied"},
				Time:     errTime,
			},
		},
	}

	var buf bytes.Buffer
	err := WriteJSON(&buf, result, "1.0.0")
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	var output map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &output)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	errs := output["errors"].([]interface{})
	if len(errs) != 1 {
		t.Fatalf("len(Errors) = %d, want %d", len(errs), 1)
	}

	errObj := errs[0].(map[string]interface{})
	if errObj["path"] != "/protected/file.txt" {
		t.Errorf("Errors[0].Path = %q, want %q", errObj["path"], "/protected/file.txt")
	}

	if errObj["category"] != "permission denied" {
		t.Errorf("Errors[0].Category = %q, want %q", errObj["category"], "permission denied")
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
