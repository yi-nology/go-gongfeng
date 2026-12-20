package gongfeng

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 本文件覆盖三个新域的真实环境探针：tloc 统计（只读）、保护分支写家族
// （双重门控）、OAuth2 client_credentials（独立凭据门控）。无对应环境
// 变量时逐测试跳过；写家族必须显式配置 GONGFENG_TEST_PROJECT 才落盘。

// tlocWindow 返回最近 30 天的 [begin, end] 时间窗。格式为 tloc 端点要求
// 的 yyyy-MM-dd'T'HH:mm:ssZ（statistics.go 格式注释）：布局里的 "+0000"
// 是字面量，配合 UTC 时间即为零时区偏移。
func tlocWindow() (begin, end string) {
	const layout = "2006-01-02T15:04:05+0000"
	now := time.Now().UTC()
	return now.AddDate(0, 0, -30).Format(layout), now.Format(layout)
}

// TestIntegration_TlocStats 只读验证 tloc 统计三端点：按天提交计数、按天
// 行增量、分支生命周期。集成项目有无数据不受本仓控制——空结果集是合法
// 状态（记日志不判失败），nil error（成功解码 wire 响应）才是验证点。
func TestIntegration_TlocStats(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := integrationCtx(t)
	defer cancel()

	begin, end := tlocWindow()
	opts := &StatisticsOptions{
		BeginDate: Ptr(begin),
		EndDate:   Ptr(end),
	}

	commits, _, err := c.Statistics.ListDailyCommitCount(ctx, integrationProject, opts)
	if err != nil {
		t.Fatalf("ListDailyCommitCount: %v", err)
	}
	t.Logf("daily commit stats: %d rows in [%s, %s]", len(commits), begin, end)

	diffs, _, err := c.Statistics.ListDailyLineDiff(ctx, integrationProject, opts)
	if err != nil {
		t.Fatalf("ListDailyLineDiff: %v", err)
	}
	t.Logf("daily line diff: %d rows", len(diffs))

	defaultBranch := resolveDefaultBranch(t, c)
	lifecycle, _, err := c.Branches.GetBranchLifecycle(ctx, integrationProject,
		&GetBranchLifecycleOptions{BranchName: Ptr(defaultBranch)})
	if err != nil {
		t.Fatalf("GetBranchLifecycle(%s): %v", defaultBranch, err)
	}
	t.Logf("branch lifecycle (%s): %d rows", defaultBranch, len(lifecycle))
}

// TestIntegration_BranchProtectLifecycle 验证保护分支写家族全链路：
// 建分支（缺才建）→ 保护 → 查保护态 → 成员加/查/改/删（可选）→
// cleanup 解保护 + 删分支。写操作落在别人的项目上是破坏性的，因此整测
// 须显式设置 GONGFENG_TEST_PROJECT（指向操作者自有的可弃置项目）才运行。
func TestIntegration_BranchProtectLifecycle(t *testing.T) {
	project := strings.TrimSpace(os.Getenv("GONGFENG_TEST_PROJECT"))
	if project == "" {
		t.Skip("GONGFENG_TEST_PROJECT not set; protect-family writes require explicit project opt-in")
	}
	c := newIntegrationClient(t)
	ctx, cancel := integrationCtx(t)
	defer cancel()

	branchName := strings.TrimSpace(os.Getenv("GONGFENG_TEST_BRANCH"))
	if branchName == "" {
		branchName = "integration-test"
	}
	defaultBranch := resolveDefaultBranch(t, c)

	// 分支不存在（404 容忍）才创建；存在则直接复用。
	_, _, err := c.Branches.GetBranch(ctx, project, branchName)
	created := false
	if err != nil {
		if !IsNotFound(err) {
			t.Fatalf("GetBranch(%s): %v", branchName, err)
		}
		if _, _, err := c.Branches.CreateBranch(ctx, project, &CreateBranchOptions{
			BranchName: Ptr(branchName),
			Ref:        Ptr(defaultBranch),
		}); err != nil {
			t.Fatalf("CreateBranch(%s from %s): %v", branchName, defaultBranch, err)
		}
		created = true
	}
	t.Logf("branch %s: created=%v (default branch %s)", branchName, created, defaultBranch)

	// cleanup 解保护再删分支：受保护分支直接删会被服务端拒绝。
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := c.Branches.UnprotectBranch(cleanupCtx, project, branchName); err != nil {
			t.Logf("cleanup UnprotectBranch(%s): %v", branchName, err)
		}
		if _, err := c.Branches.DeleteBranch(cleanupCtx, project, branchName); err != nil {
			t.Logf("cleanup DeleteBranch(%s): %v", branchName, err)
		}
	})

	if _, err := c.Branches.ProtectBranch(ctx, project, branchName, &ProtectBranchOptions{
		DevelopersCanPush: Ptr(false),
	}); err != nil {
		t.Fatalf("ProtectBranch(%s): %v", branchName, err)
	}

	pb, _, err := c.Branches.GetProtectedBranch(ctx, project, branchName)
	if err != nil {
		t.Fatalf("GetProtectedBranch(%s): %v", branchName, err)
	}
	if !pb.Protected {
		t.Fatalf("expected %s protected after ProtectBranch, got: %+v", branchName, pb)
	}
	t.Logf("protected branch %s confirmed (developers_can_push=%v)", pb.Name, pb.DevelopersCanPush)

	members, _, err := c.Branches.ListProtectedBranchMembers(ctx, project, branchName, nil)
	if err != nil {
		t.Fatalf("ListProtectedBranchMembers: %v", err)
	}
	t.Logf("protected branch members: %d (may be empty)", len(members))

	// 成员家族需要真实 user id，独立门控。
	userIDStr := strings.TrimSpace(os.Getenv("GONGFENG_TEST_USER_ID"))
	if userIDStr == "" {
		t.Log("GONGFENG_TEST_USER_ID not set; member add/edit/delete skipped")
		return
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		t.Fatalf("GONGFENG_TEST_USER_ID %q not an int: %v", userIDStr, err)
	}

	if _, err := c.Branches.AddProtectedBranchMember(ctx, project, branchName,
		&AddProtectedBranchMemberOptions{UserID: Ptr(userID), AccessLevel: Ptr(30)}); err != nil {
		t.Fatalf("AddProtectedBranchMember(user %d): %v", userID, err)
	}

	members, _, err = c.Branches.ListProtectedBranchMembers(ctx, project, branchName, nil)
	if err != nil {
		t.Fatalf("ListProtectedBranchMembers after add: %v", err)
	}
	level := 0
	for _, m := range members {
		if m.UserID == userID {
			level = m.AccessLevel
			break
		}
	}
	if level == 0 {
		t.Fatalf("user %d not found in protected branch members after add: %+v", userID, members)
	}
	if level != 30 {
		t.Fatalf("user %d access_level = %d, want 30 after add", userID, level)
	}

	if _, err := c.Branches.EditProtectedBranchMember(ctx, project, branchName, userID,
		&EditProtectedBranchMemberOptions{AccessLevel: Ptr(40)}); err != nil {
		t.Fatalf("EditProtectedBranchMember(user %d): %v", userID, err)
	}

	members, _, err = c.Branches.ListProtectedBranchMembers(ctx, project, branchName, nil)
	if err != nil {
		t.Fatalf("ListProtectedBranchMembers after edit: %v", err)
	}
	level = 0
	for _, m := range members {
		if m.UserID == userID {
			level = m.AccessLevel
			break
		}
	}
	if level != 40 {
		t.Fatalf("user %d access_level = %d, want 40 after edit", userID, level)
	}

	if _, err := c.Branches.DeleteProtectedBranchMember(ctx, project, branchName, userID); err != nil {
		t.Fatalf("DeleteProtectedBranchMember(user %d): %v", userID, err)
	}
	t.Logf("member lifecycle done: user %d add(30) -> edit(40) -> delete", userID)
}

// TestIntegration_OAuth2ClientCredentials 验证 client_credentials grant 真
// 实换 token。OAuth2 凭据与个人 token 独立，故门控只看应用凭据两个环境
// 变量；token 端点本身无认证头（oauth2.go token()），placeholder token
// 不会上线。
func TestIntegration_OAuth2ClientCredentials(t *testing.T) {
	clientID := strings.TrimSpace(os.Getenv("GONGFENG_OAUTH_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GONGFENG_OAUTH_CLIENT_SECRET"))
	if clientID == "" || clientSecret == "" {
		t.Skip("GONGFENG_OAUTH_CLIENT_ID / GONGFENG_OAUTH_CLIENT_SECRET not set, skipping OAuth2 integration test")
	}

	// 默认 BaseURL 构造即可：token 请求不携带认证头。
	c, err := NewClient("placeholder-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := integrationCtx(t)
	defer cancel()

	tok, _, err := c.OAuth2.ClientCredentialsToken(ctx, &ClientCredentialsOptions{
		ClientID:     Ptr(clientID),
		ClientSecret: Ptr(clientSecret),
	})
	if err != nil {
		t.Fatalf("ClientCredentialsToken: %v", err)
	}
	if tok.AccessToken == "" {
		t.Fatalf("empty access_token: %+v", tok)
	}
	if tok.ExpiresIn <= 0 {
		t.Fatalf("expires_in = %d, want > 0: %+v", tok.ExpiresIn, tok)
	}
	t.Logf("oauth2 client_credentials token ok: type=%s expires_in=%d", tok.TokenType, tok.ExpiresIn)
}
