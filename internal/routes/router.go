package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/handler"
)

// Router directs HTTP requests to the correct handler
func Router(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("[%s] %s\n", r.Method, r.URL.Path)
	if r.URL.Path == "/health" {
		handler.HandleHealth(w, r)
		return
	}
	if r.URL.Path == "/auth/register" && r.Method == http.MethodPost {
		handler.HandleRegister(w, r)
		return
	}
	if r.URL.Path == "/auth/login" && r.Method == http.MethodPost {
		handler.HandleLogin(w, r)
		return
	}
	if r.URL.Path == "/activity" {
		handler.HandleActivity(w, r)
		return
	}
	if r.URL.Path == "/tags" {
		handler.HandleTags(w, r)
		return
	}
	if r.URL.Path == "/timer" {
		handler.HandleActiveTimer(w, r)
		return
	}
	if r.URL.Path == "/time/report" {
		handler.HandleTimeReport(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/duplicate" {
		handler.HandleBulkDuplicate(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && (strings.HasSuffix(r.URL.Path, "/timer/start") || strings.HasSuffix(r.URL.Path, "/timer/stop")) {
		handler.HandleTaskTimer(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/time") {
		handler.HandleTaskTime(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.Contains(r.URL.Path, "/time/") {
		handler.HandleTaskTimeEntry(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/activity") {
		handler.HandleTaskActivity(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/comments") {
		handler.HandleTaskComments(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.Contains(r.URL.Path, "/comments/") {
		handler.HandleTaskCommentItem(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/occurrences") {
		handler.HandleTaskOccurrences(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/recurrence/next") {
		handler.HandleNextRecurrence(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/recurrence/skip") {
		handler.HandleSkipRecurrence(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/duplicate") {
		handler.HandleDuplicateTask(w, r)
		return
	}

	if r.URL.Path == "/tasks" {
		handler.HandleTasks(w, r)
		return
	}

	// V2 Workload & Resource Capacity Planning
	if strings.HasPrefix(r.URL.Path, "/v2/workload") {
		if handler.GlobalWorkloadHandler == nil {
			http.Error(w, "Workload handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalWorkloadHandler.ServeHTTP(w, r)
		return
	}

	// V2 Knowledge Base & Wiki Document Engine
	if strings.HasPrefix(r.URL.Path, "/v2/docs") {
		if handler.GlobalDocumentHandler == nil {
			http.Error(w, "Document handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDocumentHandler.ServeHTTP(w, r)
		return
	}

	// V2 Operational Incidents & Reliability Management
	if strings.HasPrefix(r.URL.Path, "/v2/incidents") {
		if handler.GlobalIncidentHandler == nil {
			http.Error(w, "Incident handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalIncidentHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Risk Management & Governance
	if strings.HasPrefix(r.URL.Path, "/v2/risks") {
		if handler.GlobalRiskHandler == nil {
			http.Error(w, "Risk handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalRiskHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Timesheet Management & Approvals
	if strings.HasPrefix(r.URL.Path, "/v2/timesheets") {
		if handler.GlobalTimesheetHandler == nil {
			http.Error(w, "Timesheet handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalTimesheetHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Client Invoicing & Billing
	if strings.HasPrefix(r.URL.Path, "/v2/invoices") {
		if handler.GlobalInvoiceHandler == nil {
			http.Error(w, "Invoice handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalInvoiceHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Audit Logs & Security Compliance Trail
	if strings.HasPrefix(r.URL.Path, "/v2/audit") {
		if handler.GlobalAuditHandler == nil {
			http.Error(w, "Audit handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalAuditHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Change Management & CAB Approval Workflows
	if strings.HasPrefix(r.URL.Path, "/v2/changes") {
		if handler.GlobalChangeHandler == nil {
			http.Error(w, "Change handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalChangeHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Configuration Management Database (CMDB) & Service Assets
	if strings.HasPrefix(r.URL.Path, "/v2/cmdb") {
		if handler.GlobalCMDBHandler == nil {
			http.Error(w, "CMDB handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalCMDBHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Problem Management & Known Error Database (KEDB)
	if strings.HasPrefix(r.URL.Path, "/v2/problems") || strings.HasPrefix(r.URL.Path, "/v2/kedb") {
		if handler.GlobalProblemHandler == nil {
			http.Error(w, "Problem handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalProblemHandler.ServeHTTP(w, r)
		return
	}

	// V2 On-Call Schedules, Rotations & Incident Escalation Policies
	if strings.HasPrefix(r.URL.Path, "/v2/oncall") {
		if handler.GlobalOnCallHandler == nil {
			http.Error(w, "OnCall handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalOnCallHandler.ServeHTTP(w, r)
		return
	}

	// V2 Status Page & Service Health Broadcasting System
	if strings.HasPrefix(r.URL.Path, "/v2/statuspages") {
		if handler.GlobalStatusPageHandler == nil {
			http.Error(w, "StatusPage handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalStatusPageHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Service Catalog & Service Request Fulfillment
	if strings.HasPrefix(r.URL.Path, "/v2/servicecatalog") {
		if handler.GlobalServiceCatalogHandler == nil {
			http.Error(w, "ServiceCatalog handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalServiceCatalogHandler.ServeHTTP(w, r)
		return
	}

	// V2 IT Asset Management (ITAM) & Software Licenses
	if strings.HasPrefix(r.URL.Path, "/v2/assets") {
		if handler.GlobalITAssetHandler == nil {
			http.Error(w, "ITAsset handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalITAssetHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Supplier & Contract Management System
	if strings.HasPrefix(r.URL.Path, "/v2/vendors") || strings.HasPrefix(r.URL.Path, "/v2/contracts") {
		if handler.GlobalVendorHandler == nil {
			http.Error(w, "Vendor handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalVendorHandler.ServeHTTP(w, r)
		return
	}

	// V2 Security Vulnerability & Patch Management System
	if strings.HasPrefix(r.URL.Path, "/v2/vulnerabilities") || strings.HasPrefix(r.URL.Path, "/v2/patches") {
		if handler.GlobalVulnerabilityHandler == nil {
			http.Error(w, "Vulnerability handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalVulnerabilityHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Service Continuity & Disaster Recovery Management (ITSCM / BCP)
	if strings.HasPrefix(r.URL.Path, "/v2/continuity") || strings.HasPrefix(r.URL.Path, "/v2/dr-plans") {
		if handler.GlobalContinuityHandler == nil {
			http.Error(w, "Continuity handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalContinuityHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL IT Service Financial Management & FinOps (ITFM / FinOps Cost Governance)
	if strings.HasPrefix(r.URL.Path, "/v2/finops") {
		if handler.GlobalFinOpsHandler == nil {
			http.Error(w, "FinOps handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalFinOpsHandler.ServeHTTP(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/cost-centers") {
		if handler.GlobalFinOpsHandler == nil {
			http.Error(w, "FinOps handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalFinOpsHandler.ServeCostCentersHTTP(w, r)
		return
	}

	// V2 ITIL Capacity & Performance Management (Capacity Management)
	if strings.HasPrefix(r.URL.Path, "/v2/capacity") {
		if handler.GlobalCapacityHandler == nil {
			http.Error(w, "Capacity handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalCapacityHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Availability Management (Availability Management)
	if strings.HasPrefix(r.URL.Path, "/v2/availability") {
		if handler.GlobalAvailabilityHandler == nil {
			http.Error(w, "Availability handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalAvailabilityHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Continual Service Improvement (CSI)
	if strings.HasPrefix(r.URL.Path, "/v2/csi") {
		if handler.GlobalCSIHandler == nil {
			http.Error(w, "CSI handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalCSIHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Release & Deployment Management
	if strings.HasPrefix(r.URL.Path, "/v2/deployments") {
		if handler.GlobalDeploymentHandler == nil {
			http.Error(w, "Deployment handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDeploymentHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Knowledge Management (KEDB)
	if strings.HasPrefix(r.URL.Path, "/v2/knowledge") {
		if handler.GlobalKnowledgeHandler == nil {
			http.Error(w, "Knowledge handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalKnowledgeHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Monitoring & Event Management
	if strings.HasPrefix(r.URL.Path, "/v2/events") {
		if handler.GlobalEventHandler == nil {
			http.Error(w, "Event handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalEventHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Service Validation & Testing
	if strings.HasPrefix(r.URL.Path, "/v2/testing") {
		if handler.GlobalTestingHandler == nil {
			http.Error(w, "Testing handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalTestingHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Service Desk Management
	if strings.HasPrefix(r.URL.Path, "/v2/servicedesk") {
		if handler.GlobalServiceDeskHandler == nil {
			http.Error(w, "ServiceDesk handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalServiceDeskHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL GRC & Compliance Management
	if strings.HasPrefix(r.URL.Path, "/v2/compliance") {
		if handler.GlobalComplianceHandler == nil {
			http.Error(w, "Compliance handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalComplianceHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Workforce & Talent Management
	if strings.HasPrefix(r.URL.Path, "/v2/workforce") {
		if handler.GlobalWorkforceHandler == nil {
			http.Error(w, "Workforce handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalWorkforceHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Business Relationship Management (BRM)
	if strings.HasPrefix(r.URL.Path, "/v2/relationships") {
		if handler.GlobalRelationshipHandler == nil {
			http.Error(w, "Relationship handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalRelationshipHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Architecture Management & Governance
	if strings.HasPrefix(r.URL.Path, "/v2/architecture") {
		if handler.GlobalArchitectureHandler == nil {
			http.Error(w, "Architecture handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalArchitectureHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Measurement & Reporting (KPIs, Dashboards & Scheduled Reports)
	if strings.HasPrefix(r.URL.Path, "/v2/measurement") {
		if handler.GlobalMeasurementHandler == nil {
			http.Error(w, "Measurement handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalMeasurementHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Strategy Management (Pillars, Objectives & Initiatives)
	if strings.HasPrefix(r.URL.Path, "/v2/strategy") {
		if handler.GlobalStrategyHandler == nil {
			http.Error(w, "Strategy handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalStrategyHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Organizational Change Management (OCM & ADKAR Readiness)
	if strings.HasPrefix(r.URL.Path, "/v2/ocm") {
		if handler.GlobalOCMHandler == nil {
			http.Error(w, "OCM handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalOCMHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Service Design & Transition Packages (SDP, NFR & ORR)
	if strings.HasPrefix(r.URL.Path, "/v2/design") {
		if handler.GlobalDesignHandler == nil {
			http.Error(w, "Design handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDesignHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Infrastructure & Platform Management (Clusters & Maintenance Windows)
	if strings.HasPrefix(r.URL.Path, "/v2/infrastructure") {
		if handler.GlobalInfraHandler == nil {
			http.Error(w, "Infrastructure handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalInfraHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Software Development & Lifecycle Governance (SDLC & DORA)
	if strings.HasPrefix(r.URL.Path, "/v2/sdlc") {
		if handler.GlobalSDLCHandler == nil {
			http.Error(w, "SDLC handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalSDLCHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Business Analysis & Value Stream Mapping (Lean Flow Efficiency)
	if strings.HasPrefix(r.URL.Path, "/v2/valuestream") {
		if handler.GlobalValueStreamHandler == nil {
			http.Error(w, "ValueStream handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalValueStreamHandler.ServeHTTP(w, r)
		return
	}

	// V2 ITIL Configuration & Environment Drift Detection
	if strings.HasPrefix(r.URL.Path, "/v2/drift") {
		if handler.GlobalDriftHandler == nil {
			http.Error(w, "Drift handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDriftHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Data Governance, Privacy & AI Compliance
	if strings.HasPrefix(r.URL.Path, "/v2/datagov") {
		if handler.GlobalDataGovHandler == nil {
			http.Error(w, "DataGov handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDataGovHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Feature Flagging, Progressive Delivery & Experimentation
	if strings.HasPrefix(r.URL.Path, "/v2/featureflags") {
		if handler.GlobalFeatureFlagHandler == nil {
			http.Error(w, "FeatureFlag handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalFeatureFlagHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise API Gateway, Rate Limiting & API Key Lifecycle
	if strings.HasPrefix(r.URL.Path, "/v2/apigateway") {
		if handler.GlobalAPIGatewayHandler == nil {
			http.Error(w, "APIGateway handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalAPIGatewayHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Secrets Vault, Key Rotation & Certificate Lifecycle
	if strings.HasPrefix(r.URL.Path, "/v2/secrets") {
		if handler.GlobalSecretsHandler == nil {
			http.Error(w, "Secrets handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalSecretsHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Chaos Engineering & Resilience GameDays
	if strings.HasPrefix(r.URL.Path, "/v2/chaos") {
		if handler.GlobalChaosHandler == nil {
			http.Error(w, "Chaos handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalChaosHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Observability, SLO Error Budgets & Distributed Telemetry
	if strings.HasPrefix(r.URL.Path, "/v2/observability") {
		if handler.GlobalObservabilityHandler == nil {
			http.Error(w, "Observability handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalObservabilityHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Internal Developer Portal, Service Catalog & Golden Path Scaffolding
	if strings.HasPrefix(r.URL.Path, "/v2/idp") {
		if handler.GlobalIDPHandler == nil {
			http.Error(w, "IDP handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalIDPHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Software Supply Chain Security, SBOM & Artifact Provenance
	if strings.HasPrefix(r.URL.Path, "/v2/supplychain") {
		if handler.GlobalSupplyChainHandler == nil {
			http.Error(w, "SupplyChain handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalSupplyChainHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Multi-Region Disaster Recovery, Backup Vaults & Failover Orchestration
	if strings.HasPrefix(r.URL.Path, "/v2/dr") {
		if handler.GlobalDRHandler == nil {
			http.Error(w, "DR handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDRHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Multi-Tenant Billing, Usage Metering & Subscription Entitlements
	if strings.HasPrefix(r.URL.Path, "/v2/billing") {
		if handler.GlobalBillingHandler == nil {
			http.Error(w, "Billing handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalBillingHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Incident Postmortems, Action Items & Blameless Retrospectives
	if strings.HasPrefix(r.URL.Path, "/v2/postmortems") {
		if handler.GlobalPostmortemHandler == nil {
			http.Error(w, "Postmortem handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalPostmortemHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Runbook Automation, Playbooks, Approval Gates & Schedules
	if strings.HasPrefix(r.URL.Path, "/v2/runbooks") {
		if handler.GlobalRunbookHandler == nil {
			http.Error(w, "Runbook handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalRunbookHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Data Pipelines, ETL Runs, Quality Checks & Schema Contracts
	if strings.HasPrefix(r.URL.Path, "/v2/pipelines") {
		if handler.GlobalDataPipelineHandler == nil {
			http.Error(w, "Data pipeline handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalDataPipelineHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise AI Model Registry, Inference Endpoints & Eval Benchmarks
	if strings.HasPrefix(r.URL.Path, "/v2/mlops") {
		if handler.GlobalMLOpsHandler == nil {
			http.Error(w, "MLOps handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalMLOpsHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Zero-Trust IAM, Policies, Access Reviews & Privileged Sessions
	if strings.HasPrefix(r.URL.Path, "/v2/iam") {
		if handler.GlobalIAMHandler == nil {
			http.Error(w, "IAM handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalIAMHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Multi-Region Service Mesh, Traffic Rules, mTLS Certs, Circuit Breakers & Canaries
	if strings.HasPrefix(r.URL.Path, "/v2/mesh") {
		if handler.GlobalMeshHandler == nil {
			http.Error(w, "Service mesh handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalMeshHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Edge CDN, Cache Rules, WAF Policies, Geo-Routing & Purge Jobs
	if strings.HasPrefix(r.URL.Path, "/v2/edge") {
		if handler.GlobalEdgeHandler == nil {
			http.Error(w, "Edge CDN handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalEdgeHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Distributed Event Streaming, Topics, Consumer Groups & DLQs
	if strings.HasPrefix(r.URL.Path, "/v2/streaming") {
		if handler.GlobalStreamingHandler == nil {
			http.Error(w, "Event streaming handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalStreamingHandler.ServeHTTP(w, r)
		return
	}

	// V2 Enterprise Distributed Search Indices, Aliases, Synonyms, Reindex Jobs & Query Profiles
	if r.URL.Path == "/v2/search" || strings.HasPrefix(r.URL.Path, "/v2/search/") {
		if handler.GlobalSearchHandler == nil {
			http.Error(w, "Search handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalSearchHandler.ServeHTTP(w, r)
		return
	}

	// V2 Kanban Boards, WIP-Limited Columns, Swimlanes, Cards & Flow Metrics
	if r.URL.Path == "/v2/boards" || strings.HasPrefix(r.URL.Path, "/v2/boards/") {
		if handler.GlobalBoardHandler == nil {
			http.Error(w, "Board handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalBoardHandler.ServeHTTP(w, r)
		return
	}

	// V2 Task Reminders, Snoozing, Recurring Dispatch & Task Watchers
	if r.URL.Path == "/v2/reminders" || strings.HasPrefix(r.URL.Path, "/v2/reminders/") {
		if handler.GlobalReminderHandler == nil {
			http.Error(w, "Reminder handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalReminderHandler.ServeHTTP(w, r)
		return
	}

	// V2 Planning Poker Estimation: sessions, hidden-vote rounds, reveal, re-vote & estimate analytics
	if r.URL.Path == "/v2/estimations" || strings.HasPrefix(r.URL.Path, "/v2/estimations/") {
		if handler.GlobalEstimationHandler == nil {
			http.Error(w, "Estimation handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalEstimationHandler.ServeHTTP(w, r)
		return
	}

	// V2 Habits: daily check-ins, streaks, today dashboard & year in review
	if r.URL.Path == "/v2/habits" || strings.HasPrefix(r.URL.Path, "/v2/habits/") {
		if handler.GlobalHabitHandler == nil {
			http.Error(w, "Habit handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalHabitHandler.ServeHTTP(w, r)
		return
	}

	// V2 Focus: Pomodoro sessions, pause/resume, interruptions, cycle suggestions & focus stats
	if r.URL.Path == "/v2/focus" || strings.HasPrefix(r.URL.Path, "/v2/focus/") {
		if handler.GlobalFocusHandler == nil {
			http.Error(w, "Focus handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalFocusHandler.ServeHTTP(w, r)
		return
	}

	// V2 Retrospectives: blind card collection, grouping, dot voting, discussion & action follow-through
	if r.URL.Path == "/v2/retros" || strings.HasPrefix(r.URL.Path, "/v2/retros/") {
		if handler.GlobalRetroHandler == nil {
			http.Error(w, "Retro handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalRetroHandler.ServeHTTP(w, r)
		return
	}

	// V2 Task Handoffs: checklist-gated drafts, send, accept/decline, expiry, inbox/outbox & analytics
	if r.URL.Path == "/v2/handoffs" || strings.HasPrefix(r.URL.Path, "/v2/handoffs/") {
		if handler.GlobalHandoffHandler == nil {
			http.Error(w, "Handoff handler not initialized", http.StatusInternalServerError)
			return
		}
		handler.GlobalHandoffHandler.ServeHTTP(w, r)
		return
	}

	if r.URL.Path == "/v2/tasks" && r.Method == http.MethodPost {
		handler.GlobalTaskDBHandler.HandleCreate(w, r)
		return
	}

	if r.URL.Path == "/v2/tasks" && r.Method == http.MethodGet {
		handler.GlobalTaskDBHandler.HandleList(w, r)
		return
	}

	if r.URL.Path == "/v2/tasks/blocked" && r.Method == http.MethodGet {
		handler.GlobalTaskDependencyHandler.HandleGetBlockedTasks(w, r)
		return
	}

	if r.URL.Path == "/v2/tasks/ready" && r.Method == http.MethodGet {
		handler.GlobalTaskDependencyHandler.HandleGetReadyTasks(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		if strings.HasSuffix(trimmed, "/complete") && r.Method == http.MethodPatch {
			idStr := strings.TrimSuffix(trimmed, "/complete")
			if id, err := strconv.Atoi(idStr); err == nil {
				handler.GlobalTaskDBHandler.HandleComplete(w, r, id)
				return
			}
		}
		if id, err := strconv.Atoi(trimmed); err == nil {
			switch r.Method {
			case http.MethodGet:
				handler.GlobalTaskDBHandler.HandleGetByID(w, r, id)
				return
			case http.MethodPut:
				handler.GlobalTaskDBHandler.HandleUpdate(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalTaskDBHandler.HandleDelete(w, r, id)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/subtasks") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[1] == "subtasks" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				if len(parts) == 2 {
					if r.Method == http.MethodGet {
						handler.GlobalSubtaskHandler.HandleList(w, r, taskID)
						return
					}
					if r.Method == http.MethodPost {
						handler.GlobalSubtaskHandler.HandleCreate(w, r, taskID)
						return
					}
				} else if len(parts) == 3 && parts[2] == "reorder" && r.Method == http.MethodPut {
					handler.GlobalSubtaskHandler.HandleReorder(w, r, taskID)
					return
				}
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/subtasks/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/subtasks/")
		if strings.HasSuffix(trimmed, "/toggle") && r.Method == http.MethodPatch {
			idStr := strings.TrimSuffix(trimmed, "/toggle")
			if id, err := strconv.Atoi(idStr); err == nil {
				handler.GlobalSubtaskHandler.HandleToggle(w, r, id)
				return
			}
		}
		if id, err := strconv.Atoi(trimmed); err == nil {
			switch r.Method {
			case http.MethodPut:
				handler.GlobalSubtaskHandler.HandleUpdate(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalSubtaskHandler.HandleDelete(w, r, id)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/comments") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "comments" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				if r.Method == http.MethodGet {
					handler.GlobalCommentHandler.HandleList(w, r, taskID)
					return
				}
				if r.Method == http.MethodPost {
					handler.GlobalCommentHandler.HandleCreate(w, r, taskID)
					return
				}
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/comments/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/comments/")
		if id, err := strconv.Atoi(trimmed); err == nil {
			switch r.Method {
			case http.MethodPut:
				handler.GlobalCommentHandler.HandleUpdate(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalCommentHandler.HandleDelete(w, r, id)
				return
			}
		}
	}

	if r.URL.Path == "/v2/timer" && r.Method == http.MethodGet {
		handler.GlobalTimeHandler.HandleGetActiveTimer(w, r)
		return
	}

	if r.URL.Path == "/v2/timer/stop" && r.Method == http.MethodPost {
		handler.GlobalTimeHandler.HandleStopTimer(w, r)
		return
	}

	if r.URL.Path == "/v2/time/report" && r.Method == http.MethodGet {
		handler.GlobalTimeHandler.HandleGetTimeReport(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/time/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/time/")
		if id, err := strconv.Atoi(trimmed); err == nil && r.Method == http.MethodDelete {
			handler.GlobalTimeHandler.HandleDeleteTimeEntry(w, r, id)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/timer/start") && r.Method == http.MethodPost {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				handler.GlobalTimeHandler.HandleStartTimer(w, r, taskID)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/time/summary") && r.Method == http.MethodGet {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				handler.GlobalTimeHandler.HandleGetTaskTimeSummary(w, r, taskID)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/time") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "time" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				if r.Method == http.MethodGet {
					handler.GlobalTimeHandler.HandleGetTaskTimeEntries(w, r, taskID)
					return
				}
				if r.Method == http.MethodPost {
					handler.GlobalTimeHandler.HandleLogManualTime(w, r, taskID)
					return
				}
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/dependencies") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[1] == "dependencies" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				if len(parts) == 2 {
					if r.Method == http.MethodGet {
						handler.GlobalTaskDependencyHandler.HandleGetDependencies(w, r, taskID)
						return
					}
					if r.Method == http.MethodPost {
						handler.GlobalTaskDependencyHandler.HandleAddDependency(w, r, taskID)
						return
					}
				} else if len(parts) == 3 && r.Method == http.MethodDelete {
					if depID, err := strconv.Atoi(parts[2]); err == nil {
						handler.GlobalTaskDependencyHandler.HandleRemoveDependency(w, r, taskID, depID)
						return
					}
				}
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/dependents") && r.Method == http.MethodGet {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "dependents" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				handler.GlobalTaskDependencyHandler.HandleGetDependents(w, r, taskID)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/dag") && r.Method == http.MethodGet {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "dag" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				handler.GlobalTaskDependencyHandler.HandleGetDAGSummary(w, r, taskID)
				return
			}
		}
	}

	if r.URL.Path == "/v2/activity/summary" && r.Method == http.MethodGet {
		handler.GlobalActivityHandler.HandleGetActivitySummary(w, r)
		return
	}

	if r.URL.Path == "/v2/activity/purge" && r.Method == http.MethodPost {
		handler.GlobalActivityHandler.HandlePurgeActivities(w, r)
		return
	}

	if r.URL.Path == "/v2/activity" && r.Method == http.MethodGet {
		handler.GlobalActivityHandler.HandleGetUserActivity(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/activity") && r.Method == http.MethodGet {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "activity" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				handler.GlobalActivityHandler.HandleGetTaskActivity(w, r, taskID)
				return
			}
		}
	}

	if r.URL.Path == "/projects" && r.Method == http.MethodPost {
		handler.GlobalProjectHandler.HandleCreate(w, r)
		return
	}

	if r.URL.Path == "/projects" && r.Method == http.MethodGet {
		handler.GlobalProjectHandler.HandleList(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/projects/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/projects/")
		if id, err := strconv.Atoi(trimmed); err == nil {
			switch r.Method {
			case http.MethodGet:
				handler.GlobalProjectHandler.HandleGetByID(w, r, id)
				return
			case http.MethodPut:
				handler.GlobalProjectHandler.HandleUpdate(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalProjectHandler.HandleDelete(w, r, id)
				return
			}
		}
	}

	if r.URL.Path == "/v2/tags" && r.Method == http.MethodPost {
		handler.GlobalTagHandler.HandleCreate(w, r)
		return
	}

	if r.URL.Path == "/v2/tags" && r.Method == http.MethodGet {
		handler.GlobalTagHandler.HandleList(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tags/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tags/")
		if id, err := strconv.Atoi(trimmed); err == nil {
			switch r.Method {
			case http.MethodGet:
				handler.GlobalTagHandler.HandleGetByID(w, r, id)
				return
			case http.MethodPut:
				handler.GlobalTagHandler.HandleUpdate(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalTagHandler.HandleDelete(w, r, id)
				return
			}
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/tags") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[1] == "tags" {
			if taskID, err := strconv.Atoi(parts[0]); err == nil {
				if len(parts) == 2 {
					if r.Method == http.MethodGet {
						handler.GlobalTagHandler.HandleGetTaskTags(w, r, taskID)
						return
					}
					if r.Method == http.MethodPost {
						handler.GlobalTagHandler.HandleAttachTag(w, r, taskID)
						return
					}
				} else if len(parts) == 3 && r.Method == http.MethodDelete {
					if tagID, err := strconv.Atoi(parts[2]); err == nil {
						handler.GlobalTagHandler.HandleDetachTag(w, r, taskID, tagID)
						return
					}
				}
			}
		}
	}

	// V2 Workspaces & Invites
	if r.URL.Path == "/v2/workspaces" {
		if handler.GlobalWorkspaceDBHandler == nil {
			http.Error(w, "Workspace handler not initialized", http.StatusInternalServerError)
			return
		}
		if r.Method == http.MethodPost {
			handler.GlobalWorkspaceDBHandler.HandleCreate(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalWorkspaceDBHandler.HandleList(w, r)
			return
		}
	}

	if r.URL.Path == "/v2/invites/accept" && r.Method == http.MethodPost {
		if handler.GlobalWorkspaceDBHandler != nil {
			handler.GlobalWorkspaceDBHandler.HandleAcceptInvite(w, r)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/workspaces/") {
		if handler.GlobalWorkspaceDBHandler == nil {
			http.Error(w, "Workspace handler not initialized", http.StatusInternalServerError)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/workspaces/")
		parts := strings.Split(trimmed, "/")
		wsIDStr := parts[0]

		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				handler.GlobalWorkspaceDBHandler.HandleGet(w, r, wsIDStr)
				return
			case http.MethodPut, http.MethodPatch:
				handler.GlobalWorkspaceDBHandler.HandleUpdate(w, r, wsIDStr)
				return
			case http.MethodDelete:
				handler.GlobalWorkspaceDBHandler.HandleDelete(w, r, wsIDStr)
				return
			}
		} else if len(parts) == 2 {
			if parts[1] == "members" {
				if r.Method == http.MethodGet {
					handler.GlobalWorkspaceDBHandler.HandleListMembers(w, r, wsIDStr)
					return
				}
				if r.Method == http.MethodPost {
					handler.GlobalWorkspaceDBHandler.HandleAddMember(w, r, wsIDStr)
					return
				}
			} else if parts[1] == "invites" && r.Method == http.MethodPost {
				handler.GlobalWorkspaceDBHandler.HandleInviteMember(w, r, wsIDStr)
				return
			}
		} else if len(parts) == 3 && parts[1] == "members" {
			targetUserID := parts[2]
			if r.Method == http.MethodPut || r.Method == http.MethodPatch {
				handler.GlobalWorkspaceDBHandler.HandleUpdateMemberRole(w, r, wsIDStr, targetUserID)
				return
			}
			if r.Method == http.MethodDelete {
				handler.GlobalWorkspaceDBHandler.HandleRemoveMember(w, r, wsIDStr, targetUserID)
				return
			}
		}
	}

	// V2 Notifications & Preferences
	if r.URL.Path == "/v2/notifications" {
		if handler.GlobalNotificationHandler == nil {
			http.Error(w, "Notification handler not initialized", http.StatusInternalServerError)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalNotificationHandler.HandleList(w, r)
			return
		}
		if r.Method == http.MethodPost {
			handler.GlobalNotificationHandler.HandleSendNotification(w, r)
			return
		}
	}

	if r.URL.Path == "/v2/notifications/unread-count" && r.Method == http.MethodGet {
		if handler.GlobalNotificationHandler != nil {
			handler.GlobalNotificationHandler.HandleGetUnreadCount(w, r)
			return
		}
	}

	if r.URL.Path == "/v2/notifications/read-all" && r.Method == http.MethodPost {
		if handler.GlobalNotificationHandler != nil {
			handler.GlobalNotificationHandler.HandleMarkAllAsRead(w, r)
			return
		}
	}

	if r.URL.Path == "/v2/notifications/preferences" {
		if handler.GlobalNotificationHandler == nil {
			http.Error(w, "Notification handler not initialized", http.StatusInternalServerError)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalNotificationHandler.HandleGetPreferences(w, r)
			return
		}
		if r.Method == http.MethodPut || r.Method == http.MethodPatch {
			handler.GlobalNotificationHandler.HandleUpdatePreferences(w, r)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/notifications/") {
		if handler.GlobalNotificationHandler == nil {
			http.Error(w, "Notification handler not initialized", http.StatusInternalServerError)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/notifications/")
		parts := strings.Split(trimmed, "/")
		idStr := parts[0]

		if len(parts) == 1 {
			if r.Method == http.MethodDelete {
				handler.GlobalNotificationHandler.HandleDelete(w, r, idStr)
				return
			}
		} else if len(parts) == 2 && parts[1] == "read" {
			if r.Method == http.MethodPost || r.Method == http.MethodPatch {
				handler.GlobalNotificationHandler.HandleMarkAsRead(w, r, idStr)
				return
			}
		}
	}

	// V2 Webhooks & Deliveries
	if r.URL.Path == "/v2/webhooks" {
		if handler.GlobalWebhookHandler == nil {
			http.Error(w, "Webhook handler not initialized", http.StatusInternalServerError)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalWebhookHandler.HandleListSubscriptions(w, r)
			return
		}
		if r.Method == http.MethodPost {
			handler.GlobalWebhookHandler.HandleCreateSubscription(w, r)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/webhooks/deliveries/") && strings.HasSuffix(r.URL.Path, "/retry") && r.Method == http.MethodPost {
		if handler.GlobalWebhookHandler == nil {
			http.Error(w, "Webhook handler not initialized", http.StatusInternalServerError)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/webhooks/deliveries/")
		deliveryIDStr := strings.TrimSuffix(trimmed, "/retry")
		if deliveryID, err := strconv.ParseInt(deliveryIDStr, 10, 64); err == nil {
			handler.GlobalWebhookHandler.HandleRetryDelivery(w, r, deliveryID)
			return
		}
		http.Error(w, "Invalid delivery ID", http.StatusBadRequest)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v2/webhooks/") {
		if handler.GlobalWebhookHandler == nil {
			http.Error(w, "Webhook handler not initialized", http.StatusInternalServerError)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/webhooks/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			http.Error(w, "Invalid webhook ID", http.StatusBadRequest)
			return
		}

		if len(parts) == 1 {
			if r.Method == http.MethodGet {
				handler.GlobalWebhookHandler.HandleGetSubscription(w, r, id)
				return
			}
			if r.Method == http.MethodPut || r.Method == http.MethodPatch {
				handler.GlobalWebhookHandler.HandleUpdateSubscription(w, r, id)
				return
			}
			if r.Method == http.MethodDelete {
				handler.GlobalWebhookHandler.HandleDeleteSubscription(w, r, id)
				return
			}
		} else if len(parts) == 2 {
			if parts[1] == "ping" && r.Method == http.MethodPost {
				handler.GlobalWebhookHandler.HandlePingSubscription(w, r, id)
				return
			}
			if parts[1] == "deliveries" && r.Method == http.MethodGet {
				handler.GlobalWebhookHandler.HandleListDeliveries(w, r, id)
				return
			}
			if parts[1] == "stats" && r.Method == http.MethodGet {
				handler.GlobalWebhookHandler.HandleGetStats(w, r, id)
				return
			}
		}
	}

	// Sprints API (/v2/sprints)
	if r.URL.Path == "/v2/sprints" {
		if r.Method == http.MethodPost {
			handler.GlobalSprintHandler.HandleCreate(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalSprintHandler.HandleList(w, r)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/v2/sprints/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/sprints/")
		parts := strings.Split(trimmed, "/")

		if len(parts) == 1 {
			id, err := strconv.ParseInt(parts[0], 10, 64)
			if err == nil {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalSprintHandler.HandleGet(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalSprintHandler.HandleUpdate(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalSprintHandler.HandleDelete(w, r, id)
					return
				}
			}
		}

		if len(parts) == 2 {
			id, err := strconv.ParseInt(parts[0], 10, 64)
			if err == nil {
				switch parts[1] {
				case "start":
					if r.Method == http.MethodPost {
						handler.GlobalSprintHandler.HandleStart(w, r, id)
						return
					}
				case "complete":
					if r.Method == http.MethodPost {
						handler.GlobalSprintHandler.HandleComplete(w, r, id)
						return
					}
				case "close":
					if r.Method == http.MethodPost {
						handler.GlobalSprintHandler.HandleClose(w, r, id)
						return
					}
				case "tasks":
					if r.Method == http.MethodGet {
						handler.GlobalSprintHandler.HandleGetTasks(w, r, id)
						return
					}
					if r.Method == http.MethodPost {
						handler.GlobalSprintHandler.HandleAddTask(w, r, id)
						return
					}
				case "metrics":
					if r.Method == http.MethodGet {
						handler.GlobalSprintHandler.HandleGetMetrics(w, r, id)
						return
					}
				}
			}
		}

		if len(parts) == 3 && parts[1] == "tasks" {
			sprintID, err1 := strconv.ParseInt(parts[0], 10, 64)
			taskID, err2 := strconv.ParseInt(parts[2], 10, 64)
			if err1 == nil && err2 == nil {
				if r.Method == http.MethodDelete {
					handler.GlobalSprintHandler.HandleRemoveTask(w, r, sprintID, taskID)
					return
				}
				if r.Method == http.MethodPut || r.Method == http.MethodPatch {
					handler.GlobalSprintHandler.HandleUpdateStoryPoints(w, r, sprintID, taskID)
					return
				}
			}
		}
	}

	// Task Custom Fields API (/v2/tasks/{id}/custom-fields)
	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/custom-fields") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[1] == "custom-fields" {
			taskID, err := strconv.ParseInt(parts[0], 10, 64)
			if err == nil {
				if len(parts) == 2 {
					if r.Method == http.MethodGet {
						handler.GlobalCustomFieldHandler.HandleGetTaskCustomFields(w, r, taskID)
						return
					}
					if r.Method == http.MethodPost || r.Method == http.MethodPut {
						handler.GlobalCustomFieldHandler.HandleSetTaskCustomField(w, r, taskID)
						return
					}
				}
				if len(parts) == 3 && r.Method == http.MethodDelete {
					fieldID, err := strconv.ParseInt(parts[2], 10, 64)
					if err == nil {
						handler.GlobalCustomFieldHandler.HandleDeleteTaskCustomField(w, r, taskID, fieldID)
						return
					}
				}
			}
		}
	}

	// Custom Field Definitions API (/v2/custom-fields)
	if r.URL.Path == "/v2/custom-fields" {
		if r.Method == http.MethodPost {
			handler.GlobalCustomFieldHandler.HandleCreateDefinition(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalCustomFieldHandler.HandleListDefinitions(w, r)
			return
		}
	}
	if r.URL.Path == "/v2/custom-fields/bulk" && r.Method == http.MethodPost {
		handler.GlobalCustomFieldHandler.HandleBulkSet(w, r)
		return
	}
	if r.URL.Path == "/v2/custom-fields/search" && r.Method == http.MethodGet {
		handler.GlobalCustomFieldHandler.HandleFindTasksByValue(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/custom-fields/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/custom-fields/")
		id, err := strconv.ParseInt(trimmed, 10, 64)
		if err == nil {
			switch r.Method {
			case http.MethodGet:
				handler.GlobalCustomFieldHandler.HandleGetDefinition(w, r, id)
				return
			case http.MethodPut, http.MethodPatch:
				handler.GlobalCustomFieldHandler.HandleUpdateDefinition(w, r, id)
				return
			case http.MethodDelete:
				handler.GlobalCustomFieldHandler.HandleDeleteDefinition(w, r, id)
				return
			}
		}
	}

	// Task Attachments API (/v2/tasks/{id}/attachments)
	if strings.HasPrefix(r.URL.Path, "/v2/tasks/") && strings.Contains(r.URL.Path, "/attachments") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/tasks/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[1] == "attachments" {
			taskID, err := strconv.ParseInt(parts[0], 10, 64)
			if err == nil {
				if r.Method == http.MethodPost {
					handler.GlobalAttachmentHandler.HandleUploadAttachment(w, r, taskID)
					return
				}
				if r.Method == http.MethodGet {
					handler.GlobalAttachmentHandler.HandleListAttachments(w, r, &taskID)
					return
				}
			}
		}
	}

	// File Assets & Attachments API (/v2/attachments)
	if r.URL.Path == "/v2/attachments" && r.Method == http.MethodGet {
		handler.GlobalAttachmentHandler.HandleListAttachments(w, r, nil)
		return
	}
	if r.URL.Path == "/v2/attachments/metrics" && r.Method == http.MethodGet {
		handler.GlobalAttachmentHandler.HandleGetStorageMetrics(w, r, 0)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/attachments/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/attachments/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 2 && parts[1] == "download" && r.Method == http.MethodGet {
				handler.GlobalAttachmentHandler.HandleDownloadAttachment(w, r, id)
				return
			}
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalAttachmentHandler.HandleGetAttachment(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalAttachmentHandler.HandleUpdateAttachment(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalAttachmentHandler.HandleDeleteAttachment(w, r, id)
					return
				}
			}
		}
	}

	// Task Templates & Blueprints API (/v2/templates)
	if r.URL.Path == "/v2/templates" {
		if r.Method == http.MethodPost {
			handler.GlobalTemplateHandler.HandleCreateTemplate(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalTemplateHandler.HandleListTemplates(w, r)
			return
		}
	}
	if r.URL.Path == "/v2/templates/stats" && r.Method == http.MethodGet {
		handler.GlobalTemplateHandler.HandleGetTemplateStats(w, r, 0)
		return
	}
	if r.URL.Path == "/v2/templates/import" && r.Method == http.MethodPost {
		handler.GlobalTemplateHandler.HandleImportTemplate(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/templates/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/templates/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 2 {
				switch parts[1] {
				case "instantiate":
					if r.Method == http.MethodPost {
						handler.GlobalTemplateHandler.HandleInstantiateTemplate(w, r, id)
						return
					}
				case "duplicate":
					if r.Method == http.MethodPost {
						handler.GlobalTemplateHandler.HandleDuplicateTemplate(w, r, id)
						return
					}
				case "export":
					if r.Method == http.MethodGet {
						handler.GlobalTemplateHandler.HandleExportTemplate(w, r, id)
						return
					}
				}
			}
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalTemplateHandler.HandleGetTemplate(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalTemplateHandler.HandleUpdateTemplate(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalTemplateHandler.HandleDeleteTemplate(w, r, id)
					return
				}
			}
		}
	}

	// Saved Views & Custom Filter Presets API (/v2/views)
	if r.URL.Path == "/v2/views" {
		if r.Method == http.MethodPost {
			handler.GlobalSavedViewHandler.HandleCreate(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalSavedViewHandler.HandleList(w, r)
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/v2/views/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/views/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 2 {
				switch parts[1] {
				case "execute":
					if r.Method == http.MethodGet || r.Method == http.MethodPost {
						handler.GlobalSavedViewHandler.HandleExecute(w, r, id)
						return
					}
				case "pin":
					if r.Method == http.MethodPost || r.Method == http.MethodPatch {
						handler.GlobalSavedViewHandler.HandleTogglePin(w, r, id)
						return
					}
				case "duplicate":
					if r.Method == http.MethodPost {
						handler.GlobalSavedViewHandler.HandleDuplicate(w, r, id)
						return
					}
				}
			}
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalSavedViewHandler.HandleGetByID(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalSavedViewHandler.HandleUpdate(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalSavedViewHandler.HandleDelete(w, r, id)
					return
				}
			}
		}
	}

	// Task Automations & Workflow Engine API (/v2/automations)
	if r.URL.Path == "/v2/automations" {
		if r.Method == http.MethodPost {
			handler.GlobalAutomationHandler.HandleCreateRule(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handler.GlobalAutomationHandler.HandleListRules(w, r)
			return
		}
	}
	if r.URL.Path == "/v2/automations/metrics" && r.Method == http.MethodGet {
		handler.GlobalAutomationHandler.HandleGetMetrics(w, r)
		return
	}
	if r.URL.Path == "/v2/automations/logs" && r.Method == http.MethodGet {
		handler.GlobalAutomationHandler.HandleListLogs(w, r)
		return
	}
	if r.URL.Path == "/v2/automations/dispatch" && r.Method == http.MethodPost {
		handler.GlobalAutomationHandler.HandleDispatchEvent(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/automations/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/automations/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 2 {
				switch parts[1] {
				case "toggle":
					if r.Method == http.MethodPost || r.Method == http.MethodPatch {
						handler.GlobalAutomationHandler.HandleToggleRule(w, r, id)
						return
					}
				case "duplicate":
					if r.Method == http.MethodPost {
						handler.GlobalAutomationHandler.HandleDuplicateRule(w, r, id)
						return
					}
				case "dry-run":
					if r.Method == http.MethodPost {
						handler.GlobalAutomationHandler.HandleDryRunRule(w, r, id)
						return
					}
				case "logs":
					if r.Method == http.MethodGet {
						handler.GlobalAutomationHandler.HandleGetRuleLogs(w, r, id)
						return
					}
				}
			}
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalAutomationHandler.HandleGetRule(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalAutomationHandler.HandleUpdateRule(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalAutomationHandler.HandleDeleteRule(w, r, id)
					return
				}
			}
		}
	}

	// Service Level Agreement (SLA) & Escalation Engine API (/v2/slas)
	if r.URL.Path == "/v2/slas" {
		handler.GlobalSlaHandler.HandleSlasRoot(w, r)
		return
	}
	if r.URL.Path == "/v2/slas/breaches" {
		handler.GlobalSlaHandler.HandleListBreaches(w, r)
		return
	}
	if r.URL.Path == "/v2/slas/metrics" {
		handler.GlobalSlaHandler.HandleSlaMetrics(w, r)
		return
	}
	if r.URL.Path == "/v2/slas/tasks/apply" {
		handler.GlobalSlaHandler.HandleApplySla(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/slas/tasks/") {
		handler.GlobalSlaHandler.HandleTaskSla(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/slas/escalations/") {
		handler.GlobalSlaHandler.HandleDeleteEscalationRule(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/slas/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/slas/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			switch parts[1] {
			case "toggle":
				handler.GlobalSlaHandler.HandleTogglePolicy(w, r)
				return
			case "escalations":
				handler.GlobalSlaHandler.HandlePolicyEscalations(w, r)
				return
			}
		}
		handler.GlobalSlaHandler.HandlePolicyByID(w, r)
		return
	}

	// Releases & Milestones Management API (/v2/releases)
	if r.URL.Path == "/v2/releases" {
		handler.GlobalReleaseHandler.HandleReleasesRoot(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/releases/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/releases/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalReleaseHandler.HandleGetRelease(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalReleaseHandler.HandleUpdateRelease(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalReleaseHandler.HandleDeleteRelease(w, r, id)
					return
				}
			} else if len(parts) == 2 {
				switch parts[1] {
				case "status":
					handler.GlobalReleaseHandler.HandleUpdateReleaseStatus(w, r)
					return
				case "tasks":
					handler.GlobalReleaseHandler.HandleReleaseTasks(w, r)
					return
				case "changelog", "notes":
					handler.GlobalReleaseHandler.HandleReleaseChangelog(w, r)
					return
				case "metrics":
					handler.GlobalReleaseHandler.HandleReleaseMetrics(w, r)
					return
				case "clone":
					handler.GlobalReleaseHandler.HandleCloneRelease(w, r)
					return
				}
			} else if len(parts) == 3 && parts[1] == "tasks" {
				handler.GlobalReleaseHandler.HandleReleaseTaskDetail(w, r)
				return
			}
		}
	}

	// Public Forms & Task Request Intake Engine (/v2/forms)
	if r.URL.Path == "/v2/forms" {
		handler.GlobalFormHandler.HandleFormsRoot(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/forms/public/") {
		if strings.HasSuffix(r.URL.Path, "/submit") {
			handler.GlobalFormHandler.HandlePublicFormSubmit(w, r)
			return
		}
		handler.GlobalFormHandler.HandlePublicFormView(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/forms/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/v2/forms/")
		parts := strings.Split(trimmed, "/")
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err == nil {
			if len(parts) == 1 {
				switch r.Method {
				case http.MethodGet:
					handler.GlobalFormHandler.HandleGetForm(w, r, id)
					return
				case http.MethodPut, http.MethodPatch:
					handler.GlobalFormHandler.HandleUpdateForm(w, r, id)
					return
				case http.MethodDelete:
					handler.GlobalFormHandler.HandleDeleteForm(w, r, id)
					return
				}
			} else if len(parts) == 2 {
				switch parts[1] {
				case "publish":
					handler.GlobalFormHandler.HandlePublishForm(w, r)
					return
				case "fields":
					handler.GlobalFormHandler.HandleFormFields(w, r)
					return
				case "submissions":
					handler.GlobalFormHandler.HandleFormSubmissions(w, r)
					return
				case "analytics":
					handler.GlobalFormHandler.HandleFormAnalytics(w, r)
					return
				}
			}
		}
	}

	// Goals & Key Results (OKR) Engine (/v2/goals)
	if r.URL.Path == "/v2/goals" {
		handler.GlobalGoalHandler.HandleGoalsRoot(w, r)
		return
	}
	if r.URL.Path == "/v2/goals/metrics" {
		handler.GlobalGoalHandler.HandleGoalMetrics(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/goals/key-results/") {
		handler.GlobalGoalHandler.HandleKeyResultsRoot(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/goals/") {
		handler.GlobalGoalHandler.HandleGoalByID(w, r)
		return
	}

	// Project Portfolios & Strategic Initiatives Engine (/v2/portfolios)
	if r.URL.Path == "/v2/portfolios" {
		handler.GlobalPortfolioHandler.HandlePortfoliosRoot(w, r)
		return
	}
	if r.URL.Path == "/v2/portfolios/metrics" {
		handler.GlobalPortfolioHandler.HandleWorkspacePortfolioMetrics(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v2/portfolios/") {
		handler.GlobalPortfolioHandler.HandlePortfolioSubroutes(w, r)
		return
	}

	if r.URL.Path == "/tasks/summary" {

		handler.HandleTaskSummary(w, r)
		return
	}
	if r.URL.Path == "/tasks/ready" {
		handler.HandleReadyTasks(w, r)
		return
	}
	if r.URL.Path == "/tasks/blocked" {
		handler.HandleBlockedTasks(w, r)
		return
	}
	if r.URL.Path == "/tasks/upcoming" {
		handler.HandleUpcomingTasks(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/checklist/order") {
		handler.HandleChecklistOrder(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/checklist/complete") {
		handler.HandleBulkChecklistCompletion(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/checklist/progress") {
		handler.HandleChecklistProgress(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.Contains(r.URL.Path, "/checklist") {
		handler.HandleTaskChecklist(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/dependencies") {
		handler.HandleTaskDependencies(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.HasSuffix(r.URL.Path, "/dependents") {
		handler.HandleTaskDependents(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tasks/") && strings.Contains(r.URL.Path, "/dependencies/") {
		handler.HandleTaskDependency(w, r)
		return
	}

	if r.URL.Path == "/tasks/bulk/complete" {
		handler.HandleBulkComplete(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/delete" {
		handler.HandleBulkDelete(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/priority" {
		handler.HandleBulkPriority(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/due-date" {
		handler.HandleBulkDueDate(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/tags" {
		handler.HandleBulkTags(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/status" {
		handler.HandleBulkStatus(w, r)
		return
	}
	if r.URL.Path == "/tasks/bulk/estimate" {
		handler.HandleBulkEstimate(w, r)
		return
	}

	if strings.HasSuffix(r.URL.Path, "/complete") && strings.HasPrefix(r.URL.Path, "/tasks/") {
		handler.HandleTaskComplete(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reopen") && strings.HasPrefix(r.URL.Path, "/tasks/") {
		handler.HandleReopenCanceledTask(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/tasks/") {
		handler.HandleTaskByID(w, r)
		return
	}

	// Route not found
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Route not found"})
}
