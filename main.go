// example-dkotakfs-client demonstrates how to use the dkotakfs Go SDK.
//
// Quick start:
//
//	export KOTAKFS_URL=http://localhost:8888
//	export KOTAKFS_USER=myuser
//	export KOTAKFS_PASS=mypassword
//	# Optional: skip login and use an existing API key directly
//	# export KOTAKFS_APIKEY=ksk_live_...
//	go run .
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/narkosu/dkotakfs"
)

const bucket = "demo-bucket"

func main() {
	ctx := context.Background()

	apiURL := envOrDefault("KOTAKFS_URL", "http://localhost:8888")
	username := envOrDefault("KOTAKFS_USER", "")
	password := envOrDefault("KOTAKFS_PASS", "")
	existingAPIKey := envOrDefault("KOTAKFS_APIKEY", "")

	// ── Step 1: Get a JWT client ──────────────────────────────────────────────
	//
	// We need a JWT to call the API-key management endpoints.
	// If credentials are not set, we skip the API-key demo section.

	var jwtClient *dkotakfs.Client

	if username != "" && password != "" {
		header("LOGIN")
		c, lr, err := dkotakfs.Login(ctx, apiURL, username, password)
		must(err, "login")
		jwtClient = c
		printf("✓ Logged in as %s (token expires in %ds)", username, lr.ExpiresIn)
	}

	// ── Step 2: Resolve the working client (JWT or API key) ──────────────────

	var client *dkotakfs.Client

	if existingAPIKey != "" {
		// Use the provided API key directly — no login needed.
		client = dkotakfs.New(apiURL, existingAPIKey)
		header("USING API KEY")
		printf("✓ Client initialised with existing API key (%s…)", existingAPIKey[:min(20, len(existingAPIKey))])
	} else if jwtClient != nil {
		// Create a fresh API key and use that for all subsequent operations.
		header("CREATE API KEY")
		keyName := fmt.Sprintf("demo-key-%d", time.Now().Unix())
		created, err := jwtClient.CreateAPIKey(ctx, keyName)
		must(err, "create api key")
		printf("✓ Created key  name=%s", created.Name)
		printf("  prefix       %s…", created.KeyPrefix)
		printf("  token        %s", created.Token)
		printf("  ⚠ Save the token — it will not be shown again!")

		client = dkotakfs.New(apiURL, created.Token)
	} else {
		fatalf("Set KOTAKFS_USER+KOTAKFS_PASS to login, or KOTAKFS_APIKEY to use an existing key.")
	}

	// ── Step 3: Quota ─────────────────────────────────────────────────────────

	header("QUOTA")
	quota, err := client.Quota(ctx)
	must(err, "quota")
	printf("  Total     %s", fmtBytes(quota.TotalQuota))
	printf("  Used      %s", fmtBytes(quota.UsedQuota))
	printf("  Remaining %s", fmtBytes(quota.RemainingQuota))

	// ── Step 4: Create folder ─────────────────────────────────────────────────

	header("CREATE FOLDER")
	err = client.CreateFolder(ctx, bucket, "reports")
	must(err, "create folder")
	printf("✓ Created folder 'reports/' in bucket '%s'", bucket)

	// ── Step 5: Upload files ──────────────────────────────────────────────────

	header("UPLOAD")
	files := []struct {
		name    string
		content string
	}{
		{"hello.txt", "Hello, KotakFS! This is a plain-text file.\n"},
		{"reports/summary.txt", "Monthly summary\n---\nFiles: 2\nSize: tiny\n"},
		{"data.json", `{"service":"kotakfs","status":"ok","timestamp":"` + time.Now().Format(time.RFC3339) + `"}` + "\n"},
	}

	for _, f := range files {
		resp, err := client.Upload(ctx, bucket, f.name, strings.NewReader(f.content))
		must(err, "upload "+f.name)
		printf("✓ Uploaded %-30s  size=%d  chunks=%d  checksum=%s…",
			resp.Filename, resp.Size, resp.Chunks, resp.Checksum[:min(12, len(resp.Checksum))])
	}

	// ── Step 6: List files ────────────────────────────────────────────────────

	header("LIST")
	listResp, err := client.List(ctx, bucket)
	must(err, "list")
	printf("  Bucket: %s  Count: %d", listResp.Bucket, listResp.Count)
	for _, f := range listResp.Files {
		printf("  %-35s %8s  %s", f.Name, fmtBytes(f.Size), f.ContentType)
	}

	// ── Step 7: Autocomplete ──────────────────────────────────────────────────

	header("AUTOCOMPLETE (prefix: 'rep')")
	suggestions, err := client.Autocomplete(ctx, "rep")
	must(err, "autocomplete")
	if len(suggestions) == 0 {
		printf("  (no suggestions)")
	}
	for _, s := range suggestions {
		printf("  → %s", s)
	}

	// ── Step 8: Download and verify ───────────────────────────────────────────

	header("DOWNLOAD")
	rc, httpResp, err := client.Download(ctx, bucket, "hello.txt")
	must(err, "download hello.txt")
	defer rc.Close()

	content, err := io.ReadAll(rc)
	must(err, "read download")
	printf("✓ Downloaded hello.txt")
	printf("  Content-Type    %s", httpResp.Header.Get("Content-Type"))
	printf("  Content-Length  %s", httpResp.Header.Get("Content-Length"))
	printf("  Checksum header %s…", httpResp.Header.Get("X-Checksum-SHA256")[:min(12, len(httpResp.Header.Get("X-Checksum-SHA256")))])
	printf("  Body            %q", strings.TrimSpace(string(content)))

	// ── Step 9: Rename ────────────────────────────────────────────────────────

	header("RENAME")
	err = client.Rename(ctx, bucket, "hello.txt", "hello-renamed.txt")
	must(err, "rename")
	printf("✓ Renamed hello.txt → hello-renamed.txt")

	// Verify it shows up under the new name.
	listResp2, err := client.List(ctx, bucket)
	must(err, "list after rename")
	for _, f := range listResp2.Files {
		if f.Name == "hello-renamed.txt" {
			printf("✓ Confirmed new name in listing: %s", f.Name)
		}
	}

	// ── Step 10: Delete individual file ──────────────────────────────────────

	header("DELETE FILE")
	err = client.Delete(ctx, bucket, "hello-renamed.txt")
	must(err, "delete hello-renamed.txt")
	printf("✓ Deleted hello-renamed.txt")

	err = client.Delete(ctx, bucket, "data.json")
	must(err, "delete data.json")
	printf("✓ Deleted data.json")

	// ── Step 11: Delete folder ────────────────────────────────────────────────

	header("DELETE FOLDER")
	err = client.DeleteFolder(ctx, bucket, "reports")
	must(err, "delete folder")
	printf("✓ Deleted folder 'reports/' and its contents")

	// Confirm bucket is empty.
	listFinal, err := client.List(ctx, bucket)
	must(err, "final list")
	printf("  Bucket count after cleanup: %d", listFinal.Count)

	// ── Step 12: API Key management (requires JWT) ────────────────────────────

	if jwtClient == nil {
		header("API KEY MANAGEMENT — skipped (no JWT available)")
		goto done
	}

	{
		header("API KEY MANAGEMENT")

		// List keys
		keyList, err := jwtClient.ListAPIKeys(ctx)
		must(err, "list api keys")
		printf("  Active keys: %d", len(keyList.Keys))
		for _, k := range keyList.Keys {
			lastUsed := "never"
			if k.LastUsedAt != nil {
				lastUsed = timeAgo(*k.LastUsedAt)
			}
			printf("  %-30s  %s…  last used: %s  created: %s",
				k.Name, k.KeyPrefix, lastUsed, timeAgo(k.CreatedAt))
		}

		// Create a second key and immediately revoke it.
		tempKey, err := jwtClient.CreateAPIKey(ctx, "temp-key-to-revoke")
		must(err, "create temp key")
		printf("✓ Created temp key: %s", tempKey.Name)

		err = jwtClient.RevokeAPIKey(ctx, tempKey.ID)
		must(err, "revoke temp key")
		printf("✓ Revoked temp key: %s (id=%s)", tempKey.Name, tempKey.ID)

		// Confirm the revoked key no longer works.
		revokedClient := dkotakfs.New(apiURL, tempKey.Token)
		_, err = revokedClient.Quota(ctx)
		if err != nil {
			printf("✓ Confirmed: revoked key correctly rejected (%v)", err)
		} else {
			printf("✗ Unexpected: revoked key was still accepted!")
		}
	}

done:
	header("DONE")
	printf("All SDK operations completed successfully.")
}

// ── helpers ──────────────────────────────────────────────────────────────────

func header(title string) {
	fmt.Printf("\n\033[1;33m── %s %s\033[0m\n", title, strings.Repeat("─", max(0, 50-len(title))))
}

func printf(format string, args ...interface{}) {
	fmt.Printf("  "+format+"\n", args...)
}

func must(err error, op string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "\033[1;31m✗ %s: %v\033[0m\n", op, err)
		os.Exit(1)
	}
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "\033[1;31m"+format+"\033[0m\n", args...)
	os.Exit(1)
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func fmtBytes(b int64) string {
	if b == 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	unit := 0
	f := float64(b)
	for f >= 1024 && unit < len(units)-1 {
		f /= 1024
		unit++
	}
	if f == float64(int64(f)) {
		return fmt.Sprintf("%.0f %s", f, units[unit])
	}
	return fmt.Sprintf("%.1f %s", f, units[unit])
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// Dummy io usage to satisfy import.
var _ = bytes.NewReader

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
