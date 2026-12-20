#!/usr/bin/env python3
"""docs/api 镜像 vs SDK 路由全量比对（wire 契约审计）。

用法：python3 scripts/wire-audit.py（仓根目录执行，或改 BASE）。
判定：sdk-only 非空 = SDK 有文档外私加端点（红）；doc-only = 文档侧笔误
或提取器局限（逐条判——无参路由需确认 fmt.Sprintf 之外的直写字面量）。
"""
import re, os
BASE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
docs = {}
for fn in os.listdir(os.path.join(BASE, 'docs', 'api')):
    if not fn.endswith('.md') or fn == 'README.md':
        continue
    txt = open(os.path.join(BASE, 'docs', 'api', fn)).read()
    for m in re.finditer(r'(GET|POST|PUT|DELETE|PATCH)\s+(/api/v3/[^`\s\)]+)', txt):
        raw = m.group(2).split('?')[0].rstrip('/.,;')
        raw = re.sub(r'/:(\w+)', '/:X', raw)
        raw = re.sub(r'/\{(\w+)\}', '/:X', raw)
        raw = raw[len('/api/v3'):].lstrip('/').rstrip('/')
        docs.setdefault((m.group(1), raw), fn)
sdk = {}
for fn in os.listdir(BASE):
    if not fn.endswith('.go') or fn.endswith('_test.go'):
        continue
    txt = open(os.path.join(BASE, fn)).read()
    # 路由字符串：fmt.Sprintf 模板与直写字面量（无参端点）
    for m in re.finditer(r'fmt\.Sprintf\("([^"]+)"', txt):
        p = m.group(1)
        if not p.startswith(('projects/', 'groups/', 'user/', 'users/', 'issues', 'namespaces', 'session', 'merge_request')):
            continue
        p = p.replace('%s', ':X').replace('%d', ':X')
        sdk[p.rstrip('/')] = fn
    # 无参路由的直写字面量（Sprintf 模板覆盖不到的）
    for m in re.finditer(r'"((?:groups|user|users|issues|namespaces|session|projects)(?:/[^"]*)?)"', txt):
        lit = m.group(1)
        if '%' in lit:
            continue
        sdk.setdefault(lit.rstrip('/'), fn)
doc_p = set(k[1] for k in docs)
only_doc = sorted(doc_p - set(sdk))
only_sdk = sorted(set(sdk) - doc_p)
print("doc-unique:", len(doc_p), " sdk:", len(sdk))
print("sdk-only (私加端点):", len(only_sdk), only_sdk if only_sdk else "✓ 无")
print("doc-only (笔误/漏报，逐条判):", len(only_doc))
for p in only_doc:
    print("  ", ",".join(sorted(set(k[0] for k in docs if k[1] == p))), p)
