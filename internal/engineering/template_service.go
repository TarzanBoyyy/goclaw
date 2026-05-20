package engineering

// SubtaskTemplate defines a default subtask to create when initialising
// an engineering-enabled task.
type SubtaskTemplate struct {
	SubtaskType   string
	Title         string
	SortOrder     int
	InitialStatus string // DRAFT or READY
}

// defaultTemplates maps task_type → ordered list of subtask templates.
// The first subtask (pm_analysis) is initialised to READY so the PM agent
// can begin work immediately.
var defaultTemplates = map[string][]SubtaskTemplate{
	"fullstack": {
		{SubtaskType: SubtaskTypePMAnalysis, Title: "PM Analysis", SortOrder: 10, InitialStatus: SubtaskStatusReady},
		{SubtaskType: SubtaskTypeArchitecture, Title: "Architecture Design", SortOrder: 20, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeBackendImplementation, Title: "Backend Implementation", SortOrder: 30, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeFrontendImplementation, Title: "Frontend Implementation", SortOrder: 40, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeCodeReview, Title: "Code Review", SortOrder: 50, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeQATesting, Title: "QA Testing", SortOrder: 60, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeDeploy, Title: "Deploy", SortOrder: 70, InitialStatus: SubtaskStatusDraft},
	},
	"backend": {
		{SubtaskType: SubtaskTypePMAnalysis, Title: "PM Analysis", SortOrder: 10, InitialStatus: SubtaskStatusReady},
		{SubtaskType: SubtaskTypeArchitecture, Title: "Architecture Design", SortOrder: 20, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeBackendImplementation, Title: "Backend Implementation", SortOrder: 30, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeCodeReview, Title: "Code Review", SortOrder: 40, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeQATesting, Title: "QA Testing", SortOrder: 50, InitialStatus: SubtaskStatusDraft},
	},
	"frontend": {
		{SubtaskType: SubtaskTypePMAnalysis, Title: "PM Analysis", SortOrder: 10, InitialStatus: SubtaskStatusReady},
		{SubtaskType: SubtaskTypeArchitecture, Title: "Architecture Design", SortOrder: 20, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeFrontendImplementation, Title: "Frontend Implementation", SortOrder: 30, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeCodeReview, Title: "Code Review", SortOrder: 40, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeQATesting, Title: "QA Testing", SortOrder: 50, InitialStatus: SubtaskStatusDraft},
	},
	"general": {
		{SubtaskType: SubtaskTypePMAnalysis, Title: "PM Analysis", SortOrder: 10, InitialStatus: SubtaskStatusReady},
		{SubtaskType: SubtaskTypeImplementation, Title: "Implementation", SortOrder: 20, InitialStatus: SubtaskStatusDraft},
		{SubtaskType: SubtaskTypeCodeReview, Title: "Code Review", SortOrder: 30, InitialStatus: SubtaskStatusDraft},
	},
}

// TemplatesForTaskType returns the default subtask templates for a given task_type.
// Falls back to "general" if the type is unknown.
func TemplatesForTaskType(taskType string) []SubtaskTemplate {
	if tmpl, ok := defaultTemplates[taskType]; ok {
		return tmpl
	}
	return defaultTemplates["general"]
}
