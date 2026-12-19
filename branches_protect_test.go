package gongfeng

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 本文件钉保护分支写端点与 tloc 分支生命周期的 wire 形态：
// METHOD + 精确路径 + JSON 请求体（PUT/POST）+ 响应解码。

func TestProtectBranch(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/repository/branches/main/protect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		var reqBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		// 四个字段全部到体：access_level 覆盖字段（0/30/40）与布尔开关并存。
		if got, ok := reqBody["developers_can_push"].(bool); !ok || got {
			t.Errorf("developers_can_push = %v, want false", reqBody["developers_can_push"])
		}
		if got, ok := reqBody["developers_can_merge"].(bool); !ok || !got {
			t.Errorf("developers_can_merge = %v, want true", reqBody["developers_can_merge"])
		}
		if got, ok := reqBody["push_access_level"].(float64); !ok || int(got) != 40 {
			t.Errorf("push_access_level = %v, want 40", reqBody["push_access_level"])
		}
		if got, ok := reqBody["merge_access_level"].(float64); !ok || int(got) != 30 {
			t.Errorf("merge_access_level = %v, want 30", reqBody["merge_access_level"])
		}
		w.WriteHeader(http.StatusOK)
	})

	opts := &ProtectBranchOptions{
		DevelopersCanPush:  Ptr(false),
		DevelopersCanMerge: Ptr(true),
		PushAccessLevel:    Ptr(40),
		MergeAccessLevel:   Ptr(30),
	}
	resp, err := client.Branches.ProtectBranch(context.Background(), 1, "main", opts)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestProtectBranchOmitUnsetFields(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/repository/branches/dev/protect", func(w http.ResponseWriter, r *http.Request) {
		var reqBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		// 未设置的字段（omitempty 指针）不得出现在请求体。
		if len(reqBody) != 1 {
			t.Fatalf("expected only developers_can_push in body, got %v", reqBody)
		}
		if got, ok := reqBody["developers_can_push"].(bool); !ok || !got {
			t.Errorf("developers_can_push = %v, want true", reqBody["developers_can_push"])
		}
		w.WriteHeader(http.StatusOK)
	})

	resp, err := client.Branches.ProtectBranch(context.Background(), 1, "dev", &ProtectBranchOptions{
		DevelopersCanPush: Ptr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestUnprotectBranch(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/repository/branches/main/unprotect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	})

	resp, err := client.Branches.UnprotectBranch(context.Background(), 1, "main")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestAddProtectedBranchMember(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/branches/protected/main/members", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		var reqBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if got, ok := reqBody["user_id"].(float64); !ok || int(got) != 1001 {
			t.Errorf("user_id = %v, want 1001", reqBody["user_id"])
		}
		if got, ok := reqBody["access_level"].(float64); !ok || int(got) != 30 {
			t.Errorf("access_level = %v, want 30", reqBody["access_level"])
		}
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Branches.AddProtectedBranchMember(context.Background(), 1, "main", &AddProtectedBranchMemberOptions{
		UserID:      Ptr(1001),
		AccessLevel: Ptr(30),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
}

func TestListProtectedBranchMembers(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/branches/protected/main/members", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		q := r.URL.Query()
		if q.Get("page") != "2" {
			t.Fatalf("expected page=2, got %q", q.Get("page"))
		}
		if q.Get("per_page") != "50" {
			t.Fatalf("expected per_page=50, got %q", q.Get("per_page"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Total", "1")
		fmt.Fprint(w, `[{"id":7,"user_id":1001,"access_level":40}]`)
	})

	members, resp, err := client.Branches.ListProtectedBranchMembers(context.Background(), 1, "main", &ListProtectedBranchMembersOptions{
		ListOptions: ListOptions{Page: 2, PerPage: 50},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 {
		t.Fatalf("expected 1 member, got %d", len(members))
	}
	if members[0].ID != 7 || members[0].UserID != 1001 || members[0].AccessLevel != 40 {
		t.Fatalf("unexpected member: %+v", members[0])
	}
	if resp.TotalItems != 1 {
		t.Fatalf("expected TotalItems=1, got %d", resp.TotalItems)
	}
}

func TestEditProtectedBranchMember(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/branches/protected/main/members/1001", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		var reqBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if got, ok := reqBody["access_level"].(float64); !ok || int(got) != 40 {
			t.Errorf("access_level = %v, want 40", reqBody["access_level"])
		}
		w.WriteHeader(http.StatusOK)
	})

	resp, err := client.Branches.EditProtectedBranchMember(context.Background(), 1, "main", 1001, &EditProtectedBranchMemberOptions{
		AccessLevel: Ptr(40),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestDeleteProtectedBranchMember(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/branches/protected/main/members/1001", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	})

	resp, err := client.Branches.DeleteProtectedBranchMember(context.Background(), 1, "main", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetBranchLifecycle(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/branch/lifecycle", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		q := r.URL.Query()
		if q.Get("branch_name") != "release/1.0" {
			t.Fatalf("expected branch_name=release/1.0, got %q", q.Get("branch_name"))
		}
		if q.Get("tag_name") != "" {
			t.Fatalf("tag_name must be absent when branch_name is set, got %q", q.Get("tag_name"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"creator":"git_user1","ref_name":"release/1.0","create_date":"2026-01-01T06:18:54+0000","last_pusher":"git_user2","last_push_date":"2026-02-01T07:00:00+0000"}]`)
	})

	lifecycle, _, err := client.Branches.GetBranchLifecycle(context.Background(), 1, &GetBranchLifecycleOptions{
		BranchName: Ptr("release/1.0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lifecycle) != 1 {
		t.Fatalf("expected 1 lifecycle entry, got %d", len(lifecycle))
	}
	if lifecycle[0].Creator != "git_user1" || lifecycle[0].RefName != "release/1.0" {
		t.Fatalf("unexpected lifecycle: %+v", lifecycle[0])
	}
	if lifecycle[0].CreateDate == nil || lifecycle[0].CreateDate.Format("2006-01-02") != "2026-01-01" {
		t.Fatalf("unexpected create_date: %v", lifecycle[0].CreateDate)
	}
	if lifecycle[0].LastPusher != "git_user2" {
		t.Fatalf("unexpected last_pusher: %q", lifecycle[0].LastPusher)
	}
}

func TestGetBranchLifecycleByTag(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/branch/lifecycle", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		// tag_name 与 branch_name 互斥（tag_name 仅在 branch_name 为空时生效）。
		if q.Get("tag_name") != "v1.0.0" {
			t.Fatalf("expected tag_name=v1.0.0, got %q", q.Get("tag_name"))
		}
		if q.Get("branch_name") != "" {
			t.Fatalf("branch_name must be absent when querying by tag, got %q", q.Get("branch_name"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"creator":"git_user1","ref_name":"v1.0.0"}]`)
	})

	lifecycle, _, err := client.Branches.GetBranchLifecycle(context.Background(), 1, &GetBranchLifecycleOptions{
		TagName: Ptr("v1.0.0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lifecycle) != 1 || lifecycle[0].RefName != "v1.0.0" {
		t.Fatalf("unexpected lifecycle: %+v", lifecycle)
	}
}

// TestProtectBranchExtendedFields 钉镜像补全面：allow_force_push 与
// code_owner_approval_required（官方文档 PUT protect 未列、下游 adapter
// wire 实测在发）进 JSON body；成员列表响应解 username/name。
func TestProtectBranchExtendedFields(t *testing.T) {
	var gotBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/projects/1/repository/branches/main/protect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/api/v3/projects/1/branches/protected/main/members", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"user_id":7,"username":"u1","name":"User One","access_level":40}]`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := NewClient("tok", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient = %v", err)
	}
	if _, err := c.Branches.ProtectBranch(context.Background(), 1, "main", &ProtectBranchOptions{
		AllowForcePush:            Ptr(true),
		CodeOwnerApprovalRequired: Ptr(true),
	}); err != nil {
		t.Fatalf("ProtectBranch = %v", err)
	}
	if gotBody["allow_force_push"] != true || gotBody["code_owner_approval_required"] != true {
		t.Fatalf("body = %v, want both extended fields true", gotBody)
	}

	members, _, err := c.Branches.ListProtectedBranchMembers(context.Background(), 1, "main", nil)
	if err != nil {
		t.Fatalf("ListProtectedBranchMembers = %v", err)
	}
	if len(members) != 1 || members[0].Username != "u1" || members[0].Name != "User One" {
		t.Fatalf("members = %+v, want username/name decoded", members)
	}
}
