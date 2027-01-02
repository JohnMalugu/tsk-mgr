package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/handler"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/JohnMalugu/tsk-mgr-api/internal/routes"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

func main() {
	// Initialize database
	sqliteDB, err := db.InitDB("tasks.db")
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Initialize services
	userRepo := repository.NewUserRepository(sqliteDB)
	authSvc := service.NewAuthService(userRepo)
	handler.InitAuthHandler(authSvc)

	taskRepo := repository.NewTaskRepository(sqliteDB)
	taskDBSvc := service.NewTaskDBService(taskRepo)
	handler.InitTaskDBHandler(taskDBSvc)

	projectRepo := repository.NewProjectRepository(sqliteDB)
	projectSvc := service.NewProjectService(projectRepo)
	handler.InitProjectHandler(projectSvc)

	tagRepo := repository.NewTagRepository(sqliteDB)
	tagSvc := service.NewTagService(tagRepo, taskRepo)
	handler.InitTagHandler(tagSvc)

	subtaskRepo := repository.NewSubtaskRepository(sqliteDB)
	subtaskSvc := service.NewSubtaskService(subtaskRepo, taskRepo)
	handler.InitSubtaskHandler(subtaskSvc)

	commentRepo := repository.NewCommentRepository(sqliteDB)
	commentSvc := service.NewCommentService(commentRepo, taskRepo)
	handler.InitCommentHandler(commentSvc)

	timeRepo := repository.NewTimeEntryRepository(sqliteDB)
	timeSvc := service.NewTimeTrackingService(timeRepo, taskRepo)
	handler.InitTimeHandler(timeSvc)

	depRepo := repository.NewTaskDependencyRepository(sqliteDB)
	depSvc := service.NewTaskDependencyService(depRepo, taskRepo)
	handler.InitTaskDependencyHandler(depSvc)

	activityRepo := repository.NewActivityRepository(sqliteDB)
	activitySvc := service.NewActivityService(activityRepo, taskRepo)
	handler.InitActivityHandler(activitySvc)
	taskDBSvc.SetActivityService(activitySvc)

	workspaceRepo := repository.NewWorkspaceRepository(sqliteDB)
	workspaceSvc := service.NewWorkspaceDBService(workspaceRepo)
	handler.InitWorkspaceDBHandler(workspaceSvc)

	notificationRepo := repository.NewNotificationRepository(sqliteDB)
	notificationSvc := service.NewNotificationService(notificationRepo)
	handler.InitNotificationHandler(notificationSvc)

	webhookRepo := repository.NewWebhookRepository(sqliteDB)
	webhookSvc := service.NewWebhookService(webhookRepo, nil)
	handler.InitWebhookHandler(webhookSvc)

	sprintRepo := repository.NewSprintRepository(sqliteDB)
	sprintSvc := service.NewSprintService(sprintRepo)
	handler.InitSprintHandler(sprintSvc)

	customFieldRepo := repository.NewCustomFieldRepository(sqliteDB)
	customFieldSvc := service.NewCustomFieldService(customFieldRepo)
	handler.InitCustomFieldHandler(customFieldSvc)

	attachmentRepo := repository.NewAttachmentRepository(sqliteDB)
	attachmentSvc := service.NewAttachmentService(attachmentRepo, "data/uploads")
	handler.InitAttachmentHandler(attachmentSvc)

	templateRepo := repository.NewTemplateRepository(sqliteDB)
	templateSvc := service.NewTemplateService(templateRepo, taskRepo, subtaskRepo)
	handler.InitTemplateHandler(templateSvc)

	savedViewRepo := repository.NewSavedViewRepository(sqliteDB)
	savedViewSvc := service.NewSavedViewService(savedViewRepo, taskRepo)
	handler.InitSavedViewHandler(savedViewSvc)

	automationRepo := repository.NewAutomationRepository(sqliteDB)
	automationSvc := service.NewAutomationService(automationRepo, taskRepo, subtaskRepo, notificationRepo)
	handler.InitAutomationHandler(automationSvc)

	releaseRepo := repository.NewReleaseRepository(sqliteDB)
	releaseSvc := service.NewReleaseService(releaseRepo, taskRepo)
	handler.InitReleaseHandler(releaseSvc)

	formRepo := repository.NewFormRepository(sqliteDB)
	formSvc := service.NewFormService(formRepo, taskRepo)
	handler.InitFormHandler(formSvc)

	slaRepo := repository.NewSlaRepository(sqliteDB)
	slaSvc := service.NewSlaService(slaRepo, taskRepo)
	handler.InitSlaHandler(slaSvc)

	goalRepo := repository.NewGoalRepository(sqliteDB)
	goalSvc := service.NewGoalService(goalRepo, taskRepo)
	handler.InitGoalHandler(goalSvc)

	portfolioRepo := repository.NewPortfolioRepository(sqliteDB)
	portfolioSvc := service.NewPortfolioService(portfolioRepo, projectRepo)
	handler.InitPortfolioHandler(portfolioSvc)

	workloadRepo := repository.NewWorkloadRepository(sqliteDB)
	workloadSvc := service.NewWorkloadService(workloadRepo, projectRepo)
	handler.InitWorkloadHandler(workloadSvc)

	docRepo := repository.NewDocumentRepository(sqliteDB)
	docSvc := service.NewDocumentService(docRepo, projectRepo, taskRepo)
	handler.InitDocumentHandler(docSvc)

	incidentRepo := repository.NewIncidentRepository(sqliteDB)
	incidentSvc := service.NewIncidentService(incidentRepo, projectRepo, taskRepo, docRepo)
	handler.InitIncidentHandler(incidentSvc)

	riskRepo := repository.NewRiskRepository(sqliteDB)
	riskSvc := service.NewRiskService(riskRepo, projectRepo, taskRepo)
	handler.InitRiskHandler(riskSvc)

	timesheetRepo := repository.NewTimesheetRepository(sqliteDB)
	timesheetSvc := service.NewTimesheetService(timesheetRepo, timeRepo, taskRepo, projectRepo, workspaceRepo)
	handler.InitTimesheetHandler(timesheetSvc)

	invoiceRepo := repository.NewInvoiceRepository(sqliteDB)
	invoiceSvc := service.NewInvoiceService(invoiceRepo, workspaceRepo, projectRepo, timesheetRepo)
	handler.InitInvoiceHandler(invoiceSvc)

	auditRepo := repository.NewAuditRepository(sqliteDB)
	auditSvc := service.NewAuditService(auditRepo, workspaceRepo, userRepo)
	handler.InitAuditHandler(auditSvc)

	changeRepo := repository.NewChangeRepository(sqliteDB)
	changeSvc := service.NewChangeService(changeRepo, workspaceRepo, projectRepo, taskRepo, userRepo, auditSvc)
	handler.InitChangeHandler(changeSvc)

	cmdbRepo := repository.NewCMDBRepository(sqliteDB)
	cmdbSvc := service.NewCMDBService(cmdbRepo, workspaceRepo, projectRepo, taskRepo, auditSvc)
	handler.InitCMDBHandler(cmdbSvc)

	problemRepo := repository.NewProblemRepository(sqliteDB)
	problemSvc := service.NewProblemService(problemRepo, workspaceRepo, projectRepo, taskRepo, incidentRepo, cmdbRepo, changeRepo, auditSvc)
	handler.InitProblemHandler(problemSvc)

	oncallRepo := repository.NewOnCallRepository(sqliteDB)
	oncallSvc := service.NewOnCallService(oncallRepo, projectRepo, userRepo)
	handler.InitOnCallHandler(oncallSvc)

	statusPageRepo := repository.NewStatusPageRepository(sqliteDB)
	statusPageSvc := service.NewStatusPageService(statusPageRepo, projectRepo, cmdbRepo, incidentRepo)
	handler.InitStatusPageHandler(statusPageSvc)

	serviceCatalogRepo := repository.NewServiceCatalogRepository(sqliteDB)
	serviceCatalogSvc := service.NewServiceCatalogService(serviceCatalogRepo, taskRepo, projectRepo, cmdbRepo)
	handler.InitServiceCatalogHandler(serviceCatalogSvc)

	itAssetRepo := repository.NewITAssetRepository(sqliteDB)
	itAssetSvc := service.NewITAssetService(itAssetRepo)
	handler.InitITAssetHandler(itAssetSvc)

	vendorRepo := repository.NewVendorRepository(sqliteDB)
	vendorSvc := service.NewVendorService(vendorRepo)
	handler.InitVendorHandler(vendorSvc)

	vulnerabilityRepo := repository.NewVulnerabilityRepository(sqliteDB)
	vulnerabilitySvc := service.NewVulnerabilityService(vulnerabilityRepo)
	handler.InitVulnerabilityHandler(vulnerabilitySvc)

	continuityRepo := repository.NewContinuityRepository(sqliteDB)
	continuitySvc := service.NewContinuityService(continuityRepo)
	handler.InitContinuityHandler(continuitySvc)

	finopsRepo := repository.NewFinOpsRepository(sqliteDB)
	finopsSvc := service.NewFinOpsService(finopsRepo)
	handler.InitFinOpsHandler(finopsSvc)

	capacityRepo := repository.NewCapacityRepository(sqliteDB)
	capacitySvc := service.NewCapacityService(capacityRepo)
	handler.InitCapacityHandler(capacitySvc)

	availabilityRepo := repository.NewAvailabilityRepository(sqliteDB)
	availabilitySvc := service.NewAvailabilityService(availabilityRepo)
	handler.InitAvailabilityHandler(availabilitySvc)

	csiRepo := repository.NewCSIRepository(sqliteDB)
	csiSvc := service.NewCSIService(csiRepo)
	handler.InitCSIHandler(csiSvc)

	deploymentRepo := repository.NewDeploymentRepository(sqliteDB)
	deploymentSvc := service.NewDeploymentService(deploymentRepo)
	handler.InitDeploymentHandler(deploymentSvc)

	knowledgeRepo := repository.NewKnowledgeRepository(sqliteDB)
	knowledgeSvc := service.NewKnowledgeService(knowledgeRepo)
	handler.InitKnowledgeHandler(knowledgeSvc)

	eventRepo := repository.NewEventRepository(sqliteDB)
	eventSvc := service.NewEventService(eventRepo)
	handler.InitEventHandler(eventSvc)

	testingRepo := repository.NewTestingRepository(sqliteDB)
	testingSvc := service.NewTestingService(testingRepo)
	handler.InitTestingHandler(testingSvc)

	serviceDeskRepo := repository.NewServiceDeskRepository(sqliteDB)
	serviceDeskSvc := service.NewServiceDeskService(serviceDeskRepo)
	handler.InitServiceDeskHandler(serviceDeskSvc)

	complianceRepo := repository.NewComplianceRepository(sqliteDB)
	complianceSvc := service.NewComplianceService(complianceRepo)
	handler.InitComplianceHandler(complianceSvc)

	workforceRepo := repository.NewWorkforceRepository(sqliteDB)
	workforceSvc := service.NewWorkforceService(workforceRepo)
	handler.InitWorkforceHandler(workforceSvc)

	relationshipRepo := repository.NewRelationshipRepository(sqliteDB)
	relationshipSvc := service.NewRelationshipService(relationshipRepo)
	handler.InitRelationshipHandler(relationshipSvc)

	archRepo := repository.NewArchitectureRepository(sqliteDB)
	archSvc := service.NewArchitectureService(archRepo)
	handler.InitArchitectureHandler(archSvc)

	measurementRepo := repository.NewMeasurementRepository(sqliteDB)
	measurementSvc := service.NewMeasurementService(measurementRepo)
	handler.InitMeasurementHandler(measurementSvc)

	strategyRepo := repository.NewStrategyRepository(sqliteDB)
	strategySvc := service.NewStrategyService(strategyRepo)
	handler.InitStrategyHandler(strategySvc)

	ocmRepo := repository.NewOCMRepository(sqliteDB)
	ocmSvc := service.NewOCMService(ocmRepo)
	handler.InitOCMHandler(ocmSvc)

	designRepo := repository.NewDesignRepository(sqliteDB)
	designSvc := service.NewDesignService(designRepo)
	handler.InitDesignHandler(designSvc)

	infraRepo := repository.NewInfraRepository(sqliteDB)
	infraSvc := service.NewInfraService(infraRepo)
	handler.InitInfraHandler(infraSvc)

	sdlcRepo := repository.NewSDLCRepository(sqliteDB)
	sdlcSvc := service.NewSDLCService(sdlcRepo)
	handler.InitSDLCHandler(sdlcSvc)

	vsRepo := repository.NewValueStreamRepository(sqliteDB)
	vsSvc := service.NewValueStreamService(vsRepo)
	handler.InitValueStreamHandler(vsSvc)

	driftRepo := repository.NewDriftRepository(sqliteDB)
	driftSvc := service.NewDriftService(driftRepo)
	handler.InitDriftHandler(driftSvc)

	dataGovRepo := repository.NewDataGovRepository(sqliteDB)
	dataGovSvc := service.NewDataGovService(dataGovRepo)
	handler.InitDataGovHandler(dataGovSvc)

	featureFlagRepo := repository.NewFeatureFlagRepository(sqliteDB)
	featureFlagSvc := service.NewFeatureFlagService(featureFlagRepo)
	handler.InitFeatureFlagHandler(featureFlagSvc)

	apiGwRepo := repository.NewAPIGatewayRepository(sqliteDB)
	apiGwSvc := service.NewAPIGatewayService(apiGwRepo)
	handler.InitAPIGatewayHandler(apiGwSvc)

	secretsRepo := repository.NewSecretsRepository(sqliteDB)
	secretsSvc := service.NewSecretsService(secretsRepo)
	handler.InitSecretsHandler(secretsSvc)

	chaosRepo := repository.NewChaosRepository(sqliteDB)
	chaosSvc := service.NewChaosService(chaosRepo)
	handler.InitChaosHandler(chaosSvc)

	obsRepo := repository.NewObservabilityRepository(sqliteDB)
	obsSvc := service.NewObservabilityService(obsRepo)
	handler.InitObservabilityHandler(obsSvc)

	idpRepo := repository.NewIDPRepository(sqliteDB)
	idpSvc := service.NewIDPService(idpRepo)
	handler.InitIDPHandler(idpSvc)

	scRepo := repository.NewSupplyChainRepository(sqliteDB)
	scSvc := service.NewSupplyChainService(scRepo)
	handler.InitSupplyChainHandler(scSvc)

	drRepo := repository.NewDRRepository(sqliteDB)
	drSvc := service.NewDRService(drRepo)
	handler.InitDRHandler(drSvc)

	billingRepo := repository.NewBillingRepository(sqliteDB)
	billingSvc := service.NewBillingService(billingRepo)
	handler.InitBillingHandler(billingSvc)

	pmRepo := repository.NewPostmortemRepository(sqliteDB)
	pmSvc := service.NewPostmortemService(pmRepo)
	handler.InitPostmortemHandler(pmSvc)

	runbookRepo := repository.NewRunbookRepository(sqliteDB)
	runbookSvc := service.NewRunbookService(runbookRepo)
	handler.InitRunbookHandler(runbookSvc)

	pipelineRepo := repository.NewDataPipelineRepository(sqliteDB)
	pipelineSvc := service.NewDataPipelineService(pipelineRepo)
	handler.InitDataPipelineHandler(pipelineSvc)

	mlopsRepo := repository.NewMLOpsRepository(sqliteDB)
	mlopsSvc := service.NewMLOpsService(mlopsRepo)
	handler.InitMLOpsHandler(mlopsSvc)

	iamRepo := repository.NewIAMRepository(sqliteDB)
	iamSvc := service.NewIAMService(iamRepo)
	handler.InitIAMHandler(iamSvc)

	meshRepo := repository.NewMeshRepository(sqliteDB)
	meshSvc := service.NewMeshService(meshRepo)
	handler.InitMeshHandler(meshSvc)

	edgeRepo := repository.NewEdgeRepository(sqliteDB)
	edgeSvc := service.NewEdgeService(edgeRepo)
	handler.InitEdgeHandler(edgeSvc)

	streamingRepo := repository.NewStreamingRepository(sqliteDB)
	streamingSvc := service.NewStreamingService(streamingRepo)
	handler.InitStreamingHandler(streamingSvc)

	searchRepo := repository.NewSearchRepository(sqliteDB)
	searchSvc := service.NewSearchService(searchRepo)
	handler.InitSearchHandler(searchSvc)

	boardRepo := repository.NewBoardRepository(sqliteDB)
	boardSvc := service.NewBoardService(boardRepo)
	handler.InitBoardHandler(boardSvc)

	reminderRepo := repository.NewReminderRepository(sqliteDB)
	reminderSvc := service.NewReminderService(reminderRepo)
	handler.InitReminderHandler(reminderSvc)

	estimationRepo := repository.NewEstimationRepository(sqliteDB)
	estimationSvc := service.NewEstimationService(estimationRepo)
	handler.InitEstimationHandler(estimationSvc)

	habitRepo := repository.NewHabitRepository(sqliteDB)
	habitSvc := service.NewHabitService(habitRepo)
	handler.InitHabitHandler(habitSvc)

	focusRepo := repository.NewFocusRepository(sqliteDB)
	focusSvc := service.NewFocusService(focusRepo)
	handler.InitFocusHandler(focusSvc)

	retroRepo := repository.NewRetroRepository(sqliteDB)
	retroSvc := service.NewRetroService(retroRepo)
	handler.InitRetroHandler(retroSvc)

	handoffRepo := repository.NewHandoffRepository(sqliteDB)
	handoffSvc := service.NewHandoffService(handoffRepo)
	handler.InitHandoffHandler(handoffSvc)

	// Register the router for all requests
	http.HandleFunc("/", routes.Router)

	// Start the server
	port := ":8080"
	fmt.Printf("🚀 Server running on http://localhost:8080\n")
	fmt.Printf("📚 Endpoints:\n")
	fmt.Printf("   GET    http://localhost:8080/health\n")
	fmt.Printf("   GET    http://localhost:8080/activity?offset=0&limit=20&action={action}&from={timestamp}&to={timestamp}\n")
	fmt.Printf("   GET    http://localhost:8080/tags?offset=0&limit=20\n")
	fmt.Printf("   GET    http://localhost:8080/timer\n")
	fmt.Printf("   GET    http://localhost:8080/time/report?taskId={id}&from={timestamp}&to={timestamp}\n")
	fmt.Printf("   GET    http://localhost:8080/tasks\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/summary\n")
	fmt.Printf("   GET    http://localhost:8080/v2/oncall/schedules?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/oncall/policies?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/oncall/metrics?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/statuspages?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/statuspages/public/{slug}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/servicecatalog/categories?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/servicecatalog/items?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/servicecatalog/requests?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/assets?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/assets/licenses?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/assets/metrics?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/vendors?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/vendors/metrics?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/contracts?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/vulnerabilities?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/vulnerabilities/findings?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/vulnerabilities/metrics?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/patches?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/patches/campaigns?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/dr-plans?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/continuity/objectives?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/continuity/bias?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/continuity/drills?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/continuity/readiness?workspace_id={id}\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/ready\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/blocked\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/upcoming?days=7\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/occurrences\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/recurrence/next\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/recurrence/skip\n")
	fmt.Printf("   GET    http://localhost:8080/tasks?recurring=true|false\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/checklist\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/checklist\n")
	fmt.Printf("   PUT    http://localhost:8080/tasks/{id}/checklist/order\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/checklist/complete\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/checklist/progress\n")
	fmt.Printf("   PATCH  http://localhost:8080/tasks/{id}/checklist/{itemId}\n")
	fmt.Printf("   DELETE http://localhost:8080/tasks/{id}/checklist/{itemId}\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/dependencies\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/dependents\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/activity?offset=0&limit=20&action={action}\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/comments\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/comments\n")
	fmt.Printf("   DELETE http://localhost:8080/tasks/{id}/comments/{commentId}\n")
	fmt.Printf("   PATCH  http://localhost:8080/tasks/{id}/comments/{commentId}\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}/time\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/time\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/timer/start\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/timer/stop\n")
	fmt.Printf("   DELETE http://localhost:8080/tasks/{id}/time/{entryId}\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/dependencies\n")
	fmt.Printf("   DELETE http://localhost:8080/tasks/{id}/dependencies/{dependencyId}\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/complete\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/delete\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/duplicate\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/priority\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/due-date\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/tags\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/status\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/bulk/estimate\n")
	fmt.Printf("   POST   http://localhost:8080/tasks\n")
	fmt.Printf("   GET    http://localhost:8080/tasks/{id}\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/duplicate\n")
	fmt.Printf("   PUT    http://localhost:8080/tasks/{id}\n")
	fmt.Printf("   PATCH  http://localhost:8080/tasks/{id}\n")
	fmt.Printf("   DELETE http://localhost:8080/tasks/{id}\n")
	fmt.Printf("   PATCH  http://localhost:8080/tasks/{id}/complete\n")
	fmt.Printf("   POST   http://localhost:8080/tasks/{id}/reopen\n")
	fmt.Printf("   GET    http://localhost:8080/v2/workspaces\n")
	fmt.Printf("   POST   http://localhost:8080/v2/workspaces\n")
	fmt.Printf("   POST   http://localhost:8080/v2/invites/accept\n")
	fmt.Printf("   GET    http://localhost:8080/v2/notifications\n")
	fmt.Printf("   GET    http://localhost:8080/v2/notifications/unread-count\n")
	fmt.Printf("   GET    http://localhost:8080/v2/notifications/preferences\n")
	fmt.Printf("   GET    http://localhost:8080/v2/webhooks\n")
	fmt.Printf("   POST   http://localhost:8080/v2/webhooks\n")
	fmt.Printf("   GET    http://localhost:8080/v2/webhooks/{id}\n")
	fmt.Printf("   POST   http://localhost:8080/v2/webhooks/{id}/ping\n")
	fmt.Printf("   GET    http://localhost:8080/v2/webhooks/{id}/deliveries\n")
	fmt.Printf("   GET    http://localhost:8080/v2/webhooks/{id}/stats\n")
	fmt.Printf("   GET    http://localhost:8080/v2/sprints\n")
	fmt.Printf("   POST   http://localhost:8080/v2/sprints\n")
	fmt.Printf("   GET    http://localhost:8080/v2/sprints/{id}\n")
	fmt.Printf("   POST   http://localhost:8080/v2/sprints/{id}/start\n")
	fmt.Printf("   POST   http://localhost:8080/v2/sprints/{id}/complete\n")
	fmt.Printf("   GET    http://localhost:8080/v2/sprints/{id}/metrics\n")
	fmt.Printf("   GET    http://localhost:8080/v2/custom-fields\n")
	fmt.Printf("   POST   http://localhost:8080/v2/custom-fields\n")
	fmt.Printf("   GET    http://localhost:8080/v2/custom-fields/{id}\n")
	fmt.Printf("   GET    http://localhost:8080/v2/tasks/{id}/custom-fields\n")
	fmt.Printf("   POST   http://localhost:8080/v2/tasks/{id}/custom-fields\n")
	fmt.Printf("\n")

	server := &http.Server{
		Addr:              port,
		Handler:           nil,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(shutdownSignals)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-shutdownSignals:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
			if closeErr := server.Close(); closeErr != nil {
				log.Printf("forced shutdown failed: %v", closeErr)
			}
		}
	}
}
