package gongfeng

import (
	"context"
	"fmt"
	"net/http"
)

// Branch 表示工蜂代码分支。
type Branch struct {
	Name               string  `json:"name,omitempty"`
	Protected          bool    `json:"protected,omitempty"`
	DevelopersCanPush  bool    `json:"developers_can_push,omitempty"`
	DevelopersCanMerge bool    `json:"developers_can_merge,omitempty"`
	Commit             *Commit `json:"commit,omitempty"`
}

// BranchesService 处理与工蜂分支相关的 API。
type BranchesService struct {
	client *Client
}

// CreateBranchOptions 表示 CreateBranch 的可选参数。
type CreateBranchOptions struct {
	BranchName *string `json:"branch_name,omitempty"`
	Ref        *string `json:"ref,omitempty"`
}

// CreateBranch 创建一个新分支。
func (s *BranchesService) CreateBranch(ctx context.Context, pid interface{}, opts *CreateBranchOptions) (*Branch, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches", project)

	req, err := s.client.NewRequest(ctx, http.MethodPost, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var b Branch
	resp, err := s.client.Do(req, &b)
	if err != nil {
		return nil, resp, err
	}

	return &b, resp, nil
}

// DeleteBranch 删除分支。
func (s *BranchesService) DeleteBranch(ctx context.Context, pid interface{}, branch string) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches/%s", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodDelete, u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ListBranchesOptions 表示 ListBranches 的可选参数。
type ListBranchesOptions struct {
	ListOptions
}

// ListBranches 获取项目分支列表。
func (s *BranchesService) ListBranches(ctx context.Context, pid interface{}, opts *ListBranchesOptions) ([]*Branch, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var branches []*Branch
	resp, err := s.client.Do(req, &branches)
	if err != nil {
		return nil, resp, err
	}

	return branches, resp, nil
}

// GetBranch 获取单个分支的详情。
func (s *BranchesService) GetBranch(ctx context.Context, pid interface{}, branch string) (*Branch, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches/%s", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, err
	}

	var b Branch
	resp, err := s.client.Do(req, &b)
	if err != nil {
		return nil, resp, err
	}

	return &b, resp, nil
}

// ProtectedBranch 表示保护分支的详情。
type ProtectedBranch struct {
	Name                      string  `json:"name,omitempty"`
	Protected                 bool    `json:"protected,omitempty"`
	DevelopersCanPush         bool    `json:"developers_can_push,omitempty"`
	DevelopersCanMerge        bool    `json:"developers_can_merge,omitempty"`
	Commit                    *Commit `json:"commit,omitempty"`
	SuggestionReviewers       []User  `json:"suggestion_reviewers,omitempty"`
	NecessaryReviewers        []User  `json:"necessary_reviewers,omitempty"`
	PushResetEnabled          bool    `json:"push_reset_enabled,omitempty"`
	CanApproveByCreator       bool    `json:"can_approve_by_creator,omitempty"`
	AutoCreateReviewAfterPush bool    `json:"auto_create_review_after_push,omitempty"`
	ApproverRule              int     `json:"approver_rule,omitempty"`
	NecessaryApproverRule     int     `json:"necessary_approver_rule,omitempty"`
	MergeRequestTemplate      *string `json:"merge_request_template,omitempty"`
	PathReviewerRules         string  `json:"path_reviewer_rules,omitempty"`
}

// GetProtectedBranch 获取保护分支详情。
func (s *BranchesService) GetProtectedBranch(ctx context.Context, pid interface{}, branch string) (*ProtectedBranch, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches/%s/protect", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, err
	}

	var pb ProtectedBranch
	resp, err := s.client.Do(req, &pb)
	if err != nil {
		return nil, resp, err
	}

	return &pb, resp, nil
}

// ProtectBranchOptions 表示 ProtectBranch 的可选参数。
// push_access_level / merge_access_level（0/30/40）有值时覆盖
// developers_can_push / developers_can_merge。
type ProtectBranchOptions struct {
	DevelopersCanPush  *bool `json:"developers_can_push,omitempty"`
	DevelopersCanMerge *bool `json:"developers_can_merge,omitempty"`
	PushAccessLevel    *int  `json:"push_access_level,omitempty"`
	MergeAccessLevel   *int  `json:"merge_access_level,omitempty"`
	// 以下两字段官方文档 PUT protect 未列（文档只载 developers_can_*/access
	// level），但下游 adapter 面的 wire 实测在发（go-git-platform extras
	// 历史形态）；SDK 按镜像补全表达力，服务端忽略与否由 live 实证裁决
	// （open item）。
	AllowForcePush            *bool `json:"allow_force_push,omitempty"`
	CodeOwnerApprovalRequired *bool `json:"code_owner_approval_required,omitempty"`
}

// ProtectBranch 将分支设为保护分支。
func (s *BranchesService) ProtectBranch(ctx context.Context, pid interface{}, branch string, opts *ProtectBranchOptions) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches/%s/protect", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodPut, u, opts)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// UnprotectBranch 取消分支保护。
func (s *BranchesService) UnprotectBranch(ctx context.Context, pid interface{}, branch string) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/repository/branches/%s/unprotect", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodPut, u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ProtectedBranchMember 表示保护分支成员（access_level：20=REPORTER /
// 30=DEVELOPER / 40=MASTER）。
type ProtectedBranchMember struct {
	ID          int    `json:"id,omitempty"`
	UserID      int    `json:"user_id,omitempty"`
	Username    string `json:"username,omitempty"`
	Name        string `json:"name,omitempty"`
	AccessLevel int    `json:"access_level,omitempty"`
}

// AddProtectedBranchMemberOptions 表示 AddProtectedBranchMember 的参数。
type AddProtectedBranchMemberOptions struct {
	UserID      *int `json:"user_id" url:"user_id"`
	AccessLevel *int `json:"access_level" url:"access_level"`
}

// ListProtectedBranchMembersOptions 表示 ListProtectedBranchMembers 的可选参数。
type ListProtectedBranchMembersOptions struct {
	ListOptions
}

// AddProtectedBranchMember 为保护分支添加成员。
func (s *BranchesService) AddProtectedBranchMember(ctx context.Context, pid interface{}, branch string, opts *AddProtectedBranchMemberOptions) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/branches/protected/%s/members", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodPost, u, opts)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ListProtectedBranchMembers 获取保护分支的成员列表。
func (s *BranchesService) ListProtectedBranchMembers(ctx context.Context, pid interface{}, branch string, opts *ListProtectedBranchMembersOptions) ([]*ProtectedBranchMember, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/branches/protected/%s/members", project, pathEscape(branch))

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var members []*ProtectedBranchMember
	resp, err := s.client.Do(req, &members)
	if err != nil {
		return nil, resp, err
	}

	return members, resp, nil
}

// EditProtectedBranchMemberOptions 表示 EditProtectedBranchMember 的参数。
type EditProtectedBranchMemberOptions struct {
	AccessLevel *int `json:"access_level" url:"access_level"`
}

// EditProtectedBranchMember 编辑保护分支成员的权限等级。
func (s *BranchesService) EditProtectedBranchMember(ctx context.Context, pid interface{}, branch string, userID int, opts *EditProtectedBranchMemberOptions) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/branches/protected/%s/members/%d", project, pathEscape(branch), userID)

	req, err := s.client.NewRequest(ctx, http.MethodPut, u, opts)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteProtectedBranchMember 删除保护分支的指定成员。
func (s *BranchesService) DeleteProtectedBranchMember(ctx context.Context, pid interface{}, branch string, userID int) (*Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("projects/%s/branches/protected/%s/members/%d", project, pathEscape(branch), userID)

	req, err := s.client.NewRequest(ctx, http.MethodDelete, u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// BranchLifecycle 表示分支生命周期（tloc 统计线）。
type BranchLifecycle struct {
	Creator      string `json:"creator,omitempty"`
	RefName      string `json:"ref_name,omitempty"`
	CreateDate   *Time  `json:"create_date,omitempty"`
	DeleteUser   string `json:"delete_user,omitempty"`
	DeleteDate   *Time  `json:"delete_date,omitempty"`
	LastPusher   string `json:"last_pusher,omitempty"`
	LastPushDate *Time  `json:"last_push_date,omitempty"`
}

// GetBranchLifecycleOptions 表示 GetBranchLifecycle 的可选参数。
type GetBranchLifecycleOptions struct {
	BranchName *string `url:"branch_name,omitempty"`
	TagName    *string `url:"tag_name,omitempty"`
}

// GetBranchLifecycle 查询分支生命周期（tag_name 仅在 branch_name 为空时生效）。
func (s *BranchesService) GetBranchLifecycle(ctx context.Context, pid interface{}, opts *GetBranchLifecycleOptions) ([]*BranchLifecycle, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/branch/lifecycle", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var lifecycle []*BranchLifecycle
	resp, err := s.client.Do(req, &lifecycle)
	if err != nil {
		return nil, resp, err
	}

	return lifecycle, resp, nil
}
