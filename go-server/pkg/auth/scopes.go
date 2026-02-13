package auth

// Individual OAuth Scope Constants
const (
	UserInfoEmailScope   = "https://www.googleapis.com/auth/userinfo.email"
	UserInfoProfileScope = "https://www.googleapis.com/auth/userinfo.profile"
	OpenIDScope          = "openid"

	CalendarScope          = "https://www.googleapis.com/auth/calendar"
	CalendarReadonlyScope  = "https://www.googleapis.com/auth/calendar.readonly"
	CalendarEventsScope    = "https://www.googleapis.com/auth/calendar.events"

	DriveScope          = "https://www.googleapis.com/auth/drive"
	DriveReadonlyScope  = "https://www.googleapis.com/auth/drive.readonly"
	DriveFileScope      = "https://www.googleapis.com/auth/drive.file"

	DocsReadonlyScope = "https://www.googleapis.com/auth/documents.readonly"
	DocsWriteScope    = "https://www.googleapis.com/auth/documents"

	GmailReadonlyScope      = "https://www.googleapis.com/auth/gmail.readonly"
	GmailSendScope          = "https://www.googleapis.com/auth/gmail.send"
	GmailComposeScope       = "https://www.googleapis.com/auth/gmail.compose"
	GmailModifyScope        = "https://www.googleapis.com/auth/gmail.modify"
	GmailLabelsScope        = "https://www.googleapis.com/auth/gmail.labels"
	GmailSettingsBasicScope = "https://www.googleapis.com/auth/gmail.settings.basic"

	ChatReadonlyScope = "https://www.googleapis.com/auth/chat.messages.readonly"
	ChatWriteScope    = "https://www.googleapis.com/auth/chat.messages"
	ChatSpacesScope   = "https://www.googleapis.com/auth/chat.spaces"

	SheetsReadonlyScope = "https://www.googleapis.com/auth/spreadsheets.readonly"
	SheetsWriteScope    = "https://www.googleapis.com/auth/spreadsheets"

	FormsBodyScope              = "https://www.googleapis.com/auth/forms.body"
	FormsBodyReadonlyScope      = "https://www.googleapis.com/auth/forms.body.readonly"
	FormsResponsesReadonlyScope = "https://www.googleapis.com/auth/forms.responses.readonly"

	SlidesScope         = "https://www.googleapis.com/auth/presentations"
	SlidesReadonlyScope = "https://www.googleapis.com/auth/presentations.readonly"

	TasksScope         = "https://www.googleapis.com/auth/tasks"
	TasksReadonlyScope = "https://www.googleapis.com/auth/tasks.readonly"

	CustomSearchScope = "https://www.googleapis.com/auth/cse"

	ScriptProjectsScope            = "https://www.googleapis.com/auth/script.projects"
	ScriptProjectsReadonlyScope    = "https://www.googleapis.com/auth/script.projects.readonly"
	ScriptDeploymentsScope         = "https://www.googleapis.com/auth/script.deployments"
	ScriptDeploymentsReadonlyScope = "https://www.googleapis.com/auth/script.deployments.readonly"
	ScriptProcessesReadonlyScope   = "https://www.googleapis.com/auth/script.processes"
	ScriptMetricsScope             = "https://www.googleapis.com/auth/script.metrics"
)

var BaseScopes = []string{UserInfoEmailScope, UserInfoProfileScope, OpenIDScope}

var ToolScopesMap = map[string][]string{
	"gmail":     {GmailReadonlyScope, GmailSendScope, GmailComposeScope, GmailModifyScope, GmailLabelsScope, GmailSettingsBasicScope},
	"drive":     {DriveScope, DriveReadonlyScope, DriveFileScope},
	"calendar":  {CalendarScope, CalendarReadonlyScope, CalendarEventsScope},
	"docs":      {DocsReadonlyScope, DocsWriteScope},
	"sheets":    {SheetsReadonlyScope, SheetsWriteScope},
	"chat":      {ChatReadonlyScope, ChatWriteScope, ChatSpacesScope},
	"forms":     {FormsBodyScope, FormsBodyReadonlyScope, FormsResponsesReadonlyScope},
	"slides":    {SlidesScope, SlidesReadonlyScope},
	"tasks":     {TasksScope, TasksReadonlyScope},
	"search":    {CustomSearchScope},
	"appscript": {ScriptProjectsScope, ScriptProjectsReadonlyScope, ScriptDeploymentsScope, ScriptDeploymentsReadonlyScope, ScriptProcessesReadonlyScope, ScriptMetricsScope, DriveFileScope},
}

// GetScopesForTools returns unique scopes for the enabled tools plus base scopes.
func GetScopesForTools(enabledTools []string) []string {
	scopeSet := make(map[string]bool)
	for _, s := range BaseScopes {
		scopeSet[s] = true
	}

	if len(enabledTools) == 0 {
		// Default: all tools
		for _, scopes := range ToolScopesMap {
			for _, s := range scopes {
				scopeSet[s] = true
			}
		}
	} else {
		for _, tool := range enabledTools {
			if scopes, ok := ToolScopesMap[tool]; ok {
				for _, s := range scopes {
					scopeSet[s] = true
				}
			}
		}
	}

	var result []string
	for s := range scopeSet {
		result = append(result, s)
	}
	return result
}
