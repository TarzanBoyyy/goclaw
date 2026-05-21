-- =============================================================
-- GoClaw Dummy Seed Data
-- Controlled by GOCLAW_SEED_DUMMY_DATA=true in .env
-- Run via: make seed-dummy
-- Idempotent: skips if seed teams already exist
-- =============================================================

DO $$
DECLARE
  v_tenant UUID := '0193a5b0-7000-7000-8000-000000000001';
  v_fox    UUID := '019e3c4e-3549-7128-806c-977fd40b9e61';
  v_caa    UUID := '019e3c4f-848f-78ec-89a5-726532bf97e6';
  v_pm     UUID := '019e40cb-6fe3-7d5d-bb5e-e6176d8e8f5e';
  v_arch   UUID; v_dev UUID; v_rev UUID; v_qa UUID;
  v_team_pay UUID; v_team_inf UUID; v_team_mob UUID;
  v_t1 UUID; v_t2 UUID; v_t3 UUID; v_t4 UUID;
  v_t5 UUID; v_t6 UUID; v_t7 UUID; v_t8 UUID;
  v_s1 UUID; v_s2 UUID; v_s3 UUID; v_s4 UUID; v_s5 UUID;
  v_s6 UUID; v_s7 UUID; v_s8 UUID; v_s9 UUID;
  v_r1 UUID; v_r2 UUID;
  v_already_seeded BOOLEAN;
BEGIN

-- ── Idempotency guard ─────────────────────────────────────────
-- Skip entirely if seed teams already exist to prevent duplicates.
SELECT EXISTS(
  SELECT 1 FROM agent_teams
  WHERE tenant_id = v_tenant AND name = 'Payments Platform' AND created_by = 'seed'
) INTO v_already_seeded;

IF v_already_seeded THEN
  RAISE NOTICE '⏭️  Dummy seed already applied — skipping (delete seed teams to re-seed).';
  RETURN;
END IF;

-- ── Agents ───────────────────────────────────────────────────
v_arch:=gen_random_uuid(); v_dev:=gen_random_uuid();
v_rev:=gen_random_uuid();  v_qa:=gen_random_uuid();

INSERT INTO agents (id,tenant_id,agent_key,display_name,emoji,agent_type,status,provider,model,owner_id,other_config) VALUES
  (v_arch,v_tenant,'arch-agent',  'Arch Agent',  '🏗️','predefined','active','anthropic','claude-sonnet-4-5','system','{"agent_type":"architect"}'),
  (v_dev, v_tenant,'dev-agent',   'Dev Agent',   '💻','predefined','active','anthropic','claude-sonnet-4-5','system','{"agent_type":"developer"}'),
  (v_rev, v_tenant,'review-agent','Review Agent','🔍','predefined','active','anthropic','claude-sonnet-4-5','system','{"agent_type":"reviewer"}'),
  (v_qa,  v_tenant,'qa-agent',    'QA Agent',    '🧪','predefined','active','anthropic','claude-sonnet-4-5','system','{"agent_type":"qa"}')
ON CONFLICT (tenant_id,agent_key) WHERE deleted_at IS NULL DO NOTHING;

SELECT id INTO v_arch FROM agents WHERE tenant_id=v_tenant AND agent_key='arch-agent'   AND deleted_at IS NULL;
SELECT id INTO v_dev  FROM agents WHERE tenant_id=v_tenant AND agent_key='dev-agent'    AND deleted_at IS NULL;
SELECT id INTO v_rev  FROM agents WHERE tenant_id=v_tenant AND agent_key='review-agent' AND deleted_at IS NULL;
SELECT id INTO v_qa   FROM agents WHERE tenant_id=v_tenant AND agent_key='qa-agent'     AND deleted_at IS NULL;

-- ── Teams ────────────────────────────────────────────────────
v_team_pay:=gen_random_uuid(); v_team_inf:=gen_random_uuid(); v_team_mob:=gen_random_uuid();

INSERT INTO agent_teams (id,tenant_id,name,lead_agent_id,status,settings,created_by) VALUES
  (v_team_pay,v_tenant,'Payments Platform',v_pm, 'active','{"version":2}','seed'),
  (v_team_inf,v_tenant,'Infrastructure',   v_fox,'active','{"version":2}','seed'),
  (v_team_mob,v_tenant,'Mobile App',       v_caa,'active','{"version":2}','seed');

INSERT INTO agent_team_members (team_id,agent_id,tenant_id,role) VALUES
  (v_team_pay,v_pm,  v_tenant,'lead'),  (v_team_pay,v_arch,v_tenant,'member'),
  (v_team_pay,v_dev, v_tenant,'member'),(v_team_pay,v_rev, v_tenant,'member'),
  (v_team_pay,v_qa,  v_tenant,'member'),(v_team_inf,v_fox, v_tenant,'lead'),
  (v_team_inf,v_dev, v_tenant,'member'),(v_team_mob,v_caa, v_tenant,'lead'),
  (v_team_mob,v_dev, v_tenant,'member'),(v_team_mob,v_qa,  v_tenant,'member')
ON CONFLICT (team_id,agent_id) DO NOTHING;

-- ── Tasks ────────────────────────────────────────────────────
v_t1:=gen_random_uuid(); v_t2:=gen_random_uuid(); v_t3:=gen_random_uuid(); v_t4:=gen_random_uuid();
v_t5:=gen_random_uuid(); v_t6:=gen_random_uuid(); v_t7:=gen_random_uuid(); v_t8:=gen_random_uuid();

INSERT INTO team_tasks (id,team_id,tenant_id,subject,description,status,task_type,task_number,identifier,owner_agent_id,priority,progress_percent,progress_step,metadata) VALUES
  (v_t1,v_team_pay,v_tenant,'Add Stripe webhook handler for subscription events',
   'Implement webhook endpoint to handle Stripe subscription.created, subscription.updated, subscription.deleted events. Must be idempotent.',
   'in_review','backend',10,'PAY-10',v_dev,2,75,'Code review in progress',
   '{"workflowStatus":"IN_REVIEW","workflowStatusHistory":[{"from":"DRAFT","to":"IN_DEV","actor":"pm-agent","at":"2026-05-19T10:00:00Z"},{"from":"IN_DEV","to":"IN_REVIEW","actor":"dev-agent","at":"2026-05-20T14:00:00Z"}]}'::jsonb),
  (v_t2,v_team_pay,v_tenant,'Implement 3D Secure authentication flow',
   'Add 3DS2 support for European card payments. Requires frontend modal and backend confirmation endpoint.',
   'in_progress','fullstack',11,'PAY-11',v_dev,1,40,'Implementing backend confirmation',
   '{"workflowStatus":"IN_DEV","workflowStatusHistory":[{"from":"DRAFT","to":"ARCHITECTURE_READY","actor":"arch-agent","at":"2026-05-18T09:00:00Z"}]}'::jsonb),
  (v_t3,v_team_pay,v_tenant,'Payment retry logic with exponential backoff',
   'Failed payments retry with exponential backoff: 1h, 4h, 24h, 72h.',
   'pending','backend',12,'PAY-12',v_pm,0,0,NULL,'{"workflowStatus":"DRAFT"}'::jsonb),
  (v_t4,v_team_pay,v_tenant,'Refund API endpoint',
   'Full and partial refund support. Must update ledger atomically.',
   'blocked','backend',13,'PAY-13',v_dev,2,30,'Blocked on ledger service API',
   '{"workflowStatus":"BLOCKED_DEPENDENCY","blockedReason":"Waiting for ledger service v2 API"}'::jsonb),
  (v_t5,v_team_inf,v_tenant,'Migrate PostgreSQL to pgvector 0.8',
   'Upgrade pgvector extension for improved HNSW index performance.',
   'completed','backend',10,'INF-10',v_fox,1,100,'Migration complete',
   '{"workflowStatus":"COMPLETED"}'::jsonb),
  (v_t6,v_team_inf,v_tenant,'Set up Kubernetes horizontal pod autoscaling',
   'Configure HPA for the gateway service based on CPU and custom RPS metrics.',
   'in_progress','backend',11,'INF-11',v_dev,2,55,'Configuring custom metrics adapter',
   '{"workflowStatus":"IN_DEV"}'::jsonb),
  (v_t7,v_team_mob,v_tenant,'iOS push notification deep linking',
   'Handle push notification taps to navigate to specific screens.',
   'in_review','frontend',10,'MOB-10',v_dev,1,80,'QA testing on iOS 17',
   '{"workflowStatus":"READY_TO_MERGE"}'::jsonb),
  (v_t8,v_team_mob,v_tenant,'Android biometric authentication',
   'Add fingerprint and face unlock support using BiometricPrompt API.',
   'pending','frontend',11,'MOB-11',v_caa,0,0,NULL,
   '{"workflowStatus":"WAITING_PM_ANALYSIS"}'::jsonb);

-- ── Engineering subtasks PAY-10 (in_review 75%) ──────────────
v_s1:=gen_random_uuid(); v_s2:=gen_random_uuid(); v_s3:=gen_random_uuid();
v_s4:=gen_random_uuid(); v_s5:=gen_random_uuid();

INSERT INTO engineering_subtask (id,parent_task_id,tenant_id,team_id,subtask_type,title,status,owner_agent_id,sort_order,metadata) VALUES
  (v_s1,v_t1,v_tenant,v_team_pay,'pm_analysis',           'PM Analysis',           'COMPLETED', v_pm,  10,'{}'),
  (v_s2,v_t1,v_tenant,v_team_pay,'architecture',          'Architecture Design',   'COMPLETED', v_arch,20,'{}'),
  (v_s3,v_t1,v_tenant,v_team_pay,'backend_implementation','Backend Implementation','COMPLETED', v_dev, 30,'{}'),
  (v_s4,v_t1,v_tenant,v_team_pay,'code_review',           'Code Review',           'IN_REVIEW', v_rev, 40,'{}'),
  (v_s5,v_t1,v_tenant,v_team_pay,'qa_testing',            'QA Testing',            'DRAFT',     v_qa,  50,'{}');

INSERT INTO engineering_subtask_status_history (id,subtask_id,parent_task_id,from_status,to_status,changed_by_type,changed_at,metadata) VALUES
  (gen_random_uuid(),v_s1,v_t1,'DRAFT',      'IN_PROGRESS','PM_AGENT',          NOW()-'3 days'::interval,'{}'),
  (gen_random_uuid(),v_s1,v_t1,'IN_PROGRESS','COMPLETED',  'USER',              NOW()-'2 days'::interval,'{}'),
  (gen_random_uuid(),v_s2,v_t1,'DRAFT',      'IN_PROGRESS','ARCHITECTURE_AGENT',NOW()-'2 days'::interval,'{}'),
  (gen_random_uuid(),v_s2,v_t1,'IN_PROGRESS','COMPLETED',  'USER',              NOW()-'1 day'::interval, '{}'),
  (gen_random_uuid(),v_s3,v_t1,'DRAFT',      'IN_PROGRESS','CODING_AGENT',      NOW()-'1 day'::interval, '{}'),
  (gen_random_uuid(),v_s3,v_t1,'IN_PROGRESS','COMPLETED',  'USER',              NOW()-'4 hours'::interval,'{}'),
  (gen_random_uuid(),v_s4,v_t1,'DRAFT',      'IN_REVIEW',  'REVIEW_AGENT',      NOW()-'2 hours'::interval,'{}');

-- ── Engineering subtasks PAY-11 (in_progress 40%) ────────────
v_s6:=gen_random_uuid(); v_s7:=gen_random_uuid(); v_s8:=gen_random_uuid(); v_s9:=gen_random_uuid();

INSERT INTO engineering_subtask (id,parent_task_id,tenant_id,team_id,subtask_type,title,status,owner_agent_id,sort_order,metadata) VALUES
  (v_s6,v_t2,v_tenant,v_team_pay,'pm_analysis',            'PM Analysis',            'COMPLETED',  v_pm,  10,'{}'),
  (v_s7,v_t2,v_tenant,v_team_pay,'architecture',           'Architecture Design',    'COMPLETED',  v_arch,20,'{}'),
  (v_s8,v_t2,v_tenant,v_team_pay,'backend_implementation', 'Backend Implementation', 'IN_PROGRESS',v_dev, 30,'{}'),
  (v_s9,v_t2,v_tenant,v_team_pay,'frontend_implementation','Frontend Implementation','DRAFT',      v_dev, 40,'{}');

INSERT INTO engineering_subtask_status_history (id,subtask_id,parent_task_id,from_status,to_status,changed_by_type,changed_at,metadata) VALUES
  (gen_random_uuid(),v_s6,v_t2,'DRAFT',      'IN_PROGRESS','PM_AGENT',          NOW()-'4 days'::interval,'{}'),
  (gen_random_uuid(),v_s6,v_t2,'IN_PROGRESS','COMPLETED',  'USER',              NOW()-'3 days'::interval,'{}'),
  (gen_random_uuid(),v_s7,v_t2,'DRAFT',      'IN_PROGRESS','ARCHITECTURE_AGENT',NOW()-'3 days'::interval,'{}'),
  (gen_random_uuid(),v_s7,v_t2,'IN_PROGRESS','COMPLETED',  'USER',              NOW()-'2 days'::interval,'{}'),
  (gen_random_uuid(),v_s8,v_t2,'DRAFT',      'IN_PROGRESS','CODING_AGENT',      NOW()-'1 day'::interval, '{}');

-- ── Engineering documents ────────────────────────────────────
INSERT INTO engineering_task_document (id,parent_task_id,tenant_id,team_id,doc_type,title,content_markdown,version,is_active) VALUES
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,'pm_analysis','PM Analysis — Stripe Webhooks',
   E'# PM Analysis\n\n## Problem\nHandle Stripe subscription lifecycle events reliably.\n\n## Scope\n- `subscription.created`, `subscription.updated`, `subscription.deleted`\n- Idempotent processing\n- Audit log\n\n## Success Criteria\n- Zero missed events in 30-day window\n- P99 latency < 500ms',1,true),
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,'architecture_plan','Architecture Plan — Stripe Webhooks',
   E'# Architecture Plan\n\n## Approach\n```\nStripe → POST /v1/webhooks/stripe\n  → verify HMAC-SHA256\n  → enqueue to Redis stream\n  → worker processes idempotently\n```\n\n## Key Decisions\n- Redis Streams for durability\n- Idempotency key = Stripe event ID\n- Dead letter queue after 3 retries',2,true),
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,'review_notes','Code Review Notes',
   E'# Code Review Notes\n\n## Approved ✅\n- Signature verification correct\n- Idempotency solid\n\n## Suggestions\n- Add structured logging per event type\n- Use jitter in retry backoff\n\n## Verdict: Approve',1,true),
  (gen_random_uuid(),v_t2,v_tenant,v_team_pay,'pm_analysis','PM Analysis — 3D Secure',
   E'# PM Analysis\n\n## Problem\nPSD2 requires Strong Customer Authentication for EU cards.\n\n## Scope\n- 3DS2 flow for EU cards\n- Frontend modal\n- Backend confirmation endpoint',1,true),
  (gen_random_uuid(),v_t2,v_tenant,v_team_pay,'architecture_plan','Architecture Plan — 3DS2',
   E'# Architecture Plan\n\n## Flow\n```\nFrontend → POST /v1/payments/initiate\n  → Stripe PaymentIntent with 3DS\n  → Return client_secret\nFrontend → Stripe.js handleCardAction\n  → 3DS modal shown\n  → POST /v1/payments/confirm\n```',1,true);

-- ── Engineering comments ─────────────────────────────────────
INSERT INTO engineering_task_comment (id,parent_task_id,tenant_id,team_id,author_agent_id,comment_type,body) VALUES
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,v_pm,  'AGENT_NOTE',    'PM analysis complete. Scope well-defined. Architecture team can proceed.'),
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,v_arch,'DECISION',      'Using Redis Streams over RabbitMQ for better replay capability.'),
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,v_dev, 'AGENT_NOTE',    'Implementation complete. All 3 event types handled. Idempotency tested.'),
  (gen_random_uuid(),v_t1,v_tenant,v_team_pay,v_rev, 'REVIEW_COMMENT','Signature verification correct. Suggest structured logging per event type.'),
  (gen_random_uuid(),v_t2,v_tenant,v_team_pay,v_pm,  'AGENT_NOTE',    'PM analysis done. 3DS2 required for PSD2. Prioritize EU cards first.'),
  (gen_random_uuid(),v_t2,v_tenant,v_team_pay,v_arch,'DECISION',      'Using Stripe.js handleCardAction — avoids PCI scope expansion.');

-- ── Repo links + GitHub enrichment ──────────────────────────
v_r1:=gen_random_uuid(); v_r2:=gen_random_uuid();

INSERT INTO engineering_repo_link (id,parent_task_id,repo_url,pull_request_url,pull_request_number,link_type,is_primary) VALUES
  (v_r1,v_t1,'https://github.com/nextlevelbuilder/goclaw/pull/142','https://github.com/nextlevelbuilder/goclaw/pull/142','142','pr',true),
  (v_r2,v_t2,'https://github.com/nextlevelbuilder/goclaw/pull/138','https://github.com/nextlevelbuilder/goclaw/pull/138','138','pr',true);

INSERT INTO engineering_github_enrichment (id,repo_link_id,tenant_id,parent_task_id,link_type,pull_request_url,pr_state,pr_title,pr_author,additions,deletions,changed_files,review_state,ci_state,ci_url,enriched_at,raw) VALUES
  (gen_random_uuid(),v_r1,v_tenant,v_t1,'pr','https://github.com/nextlevelbuilder/goclaw/pull/142',
   'open','feat: add Stripe webhook handler with idempotency','dev-agent',312,45,18,'approved','success',
   'https://github.com/nextlevelbuilder/goclaw/pull/142/checks',NOW()-'30 minutes'::interval,'{"consecutiveFailures":0}'::jsonb),
  (gen_random_uuid(),v_r2,v_tenant,v_t2,'pr','https://github.com/nextlevelbuilder/goclaw/pull/138',
   'open','feat: 3DS2 authentication flow','dev-agent',187,23,11,'pending','pending',
   'https://github.com/nextlevelbuilder/goclaw/pull/138/checks',NOW()-'2 hours'::interval,'{"consecutiveFailures":0}'::jsonb);

-- ── Agent activity ───────────────────────────────────────────
INSERT INTO engineering_agent_activity (id,parent_task_id,agent_id,activity_type,summary,metadata) VALUES
  (gen_random_uuid(),v_t1,v_pm,  'subtask_status_changed','PM Analysis marked COMPLETED','{}'),
  (gen_random_uuid(),v_t1,v_arch,'document_created',      'Architecture Plan document created','{}'),
  (gen_random_uuid(),v_t1,v_arch,'subtask_status_changed','Architecture Design marked COMPLETED','{}'),
  (gen_random_uuid(),v_t1,v_dev, 'repo_link_added',       'PR #142 attached to task','{}'),
  (gen_random_uuid(),v_t1,v_dev, 'subtask_status_changed','Backend Implementation marked COMPLETED','{}'),
  (gen_random_uuid(),v_t1,v_rev, 'comment_added',         'Code review comment added','{}'),
  (gen_random_uuid(),v_t1,v_rev, 'subtask_status_changed','Code Review moved to IN_REVIEW','{}'),
  (gen_random_uuid(),v_t2,v_pm,  'subtask_status_changed','PM Analysis marked COMPLETED','{}'),
  (gen_random_uuid(),v_t2,v_arch,'document_created',      'Architecture Plan created for 3DS2','{}'),
  (gen_random_uuid(),v_t2,v_dev, 'subtask_status_changed','Backend Implementation started','{}');

-- ── Progress snapshots ───────────────────────────────────────
INSERT INTO engineering_progress_snapshot (id,parent_task_id,progress_percent,progress_step,open_subtasks,completed_subtasks,blocked_subtasks,in_review_subtasks) VALUES
  (gen_random_uuid(),v_t1,75,'Code review in progress',1,3,0,1),
  (gen_random_uuid(),v_t2,40,'Backend implementation underway',2,2,0,0);

-- ── Task comments ────────────────────────────────────────────
INSERT INTO team_task_comments (id,task_id,tenant_id,agent_id,content,comment_type) VALUES
  (gen_random_uuid(),v_t1,v_tenant,v_dev, 'Webhook signature verification implemented. All test cases passing.','note'),
  (gen_random_uuid(),v_t1,v_tenant,v_rev, 'LGTM overall. Minor: add structured logging per event type.','note'),
  (gen_random_uuid(),v_t2,v_tenant,v_arch,'3DS2 flow designed. Using Stripe.js handleCardAction.','note'),
  (gen_random_uuid(),v_t4,v_tenant,v_dev, 'Blocked on ledger service v2 API. ETA: next sprint.','note'),
  (gen_random_uuid(),v_t5,v_tenant,v_fox, 'Migration completed. HNSW index rebuild took 4 minutes.','note'),
  (gen_random_uuid(),v_t6,v_tenant,v_dev, 'Custom metrics adapter configured. HPA scaling correctly.','note'),
  (gen_random_uuid(),v_t7,v_tenant,v_dev, 'Deep linking working on iOS 17. Testing iOS 16 in progress.','note');

-- ── Sessions ─────────────────────────────────────────────────
INSERT INTO sessions (id,tenant_id,agent_id,session_key,label,input_tokens,output_tokens) VALUES
  (gen_random_uuid(),v_tenant,v_pm,  'agent:pm-agent:direct:user.demo.s1',   'Payments Platform Planning',2100,2100),
  (gen_random_uuid(),v_tenant,v_fox, 'agent:fox-spirit:direct:user.demo.s1', 'Infrastructure Review',     1400,1400),
  (gen_random_uuid(),v_tenant,v_dev, 'agent:dev-agent:direct:user.demo.s1',  'Code Review Session',       950, 950),
  (gen_random_uuid(),v_tenant,v_arch,'agent:arch-agent:direct:user.demo.s1', 'Architecture Planning',     1550,1550)
ON CONFLICT (tenant_id,session_key) DO NOTHING;

RAISE NOTICE '✅ Dummy seed complete: 3 teams, 8 tasks, 9 subtasks, 5 docs, 2 PRs, 10 activity entries';

END $$;
