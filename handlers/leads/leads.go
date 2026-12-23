package leads

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/models"
)

const leadsPerPage = 25

type leadListItem struct {
	ID               int64                     `json:"id"`
	FirstName        string                    `json:"first_name"`
	LastName         string                    `json:"last_name"`
	Email            *string                   `json:"email"`
	Company          *string                   `json:"company"`
	Source           *string                   `json:"source"`
	LifecycleStage   models.LeadLifecycleStage `json:"lifecycle_stage"`
	EngagementScore  int64                     `json:"engagement_score"`
	CampaignEligible bool                      `json:"campaign_eligible"`
	CreatedAt        string                    `json:"created_at"`
}

type leadDetails struct {
	ID               int64                     `json:"id"`
	FirstName        string                    `json:"first_name"`
	LastName         string                    `json:"last_name"`
	Email            *string                   `json:"email"`
	Phone            *string                   `json:"phone"`
	Company          *string                   `json:"company"`
	JobTitle         *string                   `json:"job_title"`
	Source           *string                   `json:"source"`
	LifecycleStage   models.LeadLifecycleStage `json:"lifecycle_stage"`
	EngagementScore  int64                     `json:"engagement_score"`
	CampaignEligible bool                      `json:"campaign_eligible"`
	CreatedAt        string                    `json:"created_at"`
	UpdatedAt        string                    `json:"updated_at"`
}

type customFieldView struct {
	Key       string                 `json:"key"`
	Label     string                 `json:"label"`
	FieldType models.CustomFieldType `json:"field_type"`
	Value     string                 `json:"value"`
}

func Index(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}

	filters := LeadFilters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	search := strings.TrimSpace(filters.Search)
	if filters.Page < 1 {
		filters.Page = 1
	}

	query := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereNull("archived_at")
	if search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("first_name", pattern, false).
				OrWhereLike("last_name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("company", pattern, false)
		})
	}

	total, err := query.Count(r)
	if err != nil {
		return queryFailure(r, "leads.Index count failed", err)
	}
	lastPage := int((total + leadsPerPage - 1) / leadsPerPage)
	if lastPage < 1 {
		lastPage = 1
	}
	if filters.Page > lastPage {
		filters.Page = lastPage
	}

	leads, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		ForPage(filters.Page, leadsPerPage).
		Get[models.Lead](r)
	if err != nil {
		return queryFailure(r, "leads.Index list query failed", err)
	}

	items := make([]leadListItem, 0, len(leads))
	for _, lead := range leads {
		items = append(items, listItem(lead))
	}

	return inertia.Render("Leads/Index", inertia.Props{
		"leads":    items,
		"search":   search,
		"page":     filters.Page,
		"lastPage": lastPage,
		"total":    total,
	})
}

func Create(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}

	fields, err := customFieldInputs(r, workspaceID, 0)
	if err != nil {
		return queryFailure(r, "leads.Create custom fields query failed", err)
	}

	return inertia.Render("Leads/Create", inertia.Props{"customFields": fields})
}

func Store(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[LeadForm]()
	if err != nil {
		return web.Fail(err)
	}

	lead, err := actions.CreateLead(r, workspaceID, models.CurrentUser(r).ID, form.input())
	if err != nil {
		return leadActionFailure(r, err)
	}

	inertia.Flash(r, "toast", "Lead created.")
	return web.Redirect(fmt.Sprintf("/leads/%d", lead.ID))
}

func Show(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}
	lead, response := findLead(r, workspaceID)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ViewLead(&lead)); err != nil {
		return web.Fail(err)
	}

	fields, err := customFieldInputs(r, workspaceID, lead.ID)
	if err != nil {
		return queryFailure(r, "leads.Show custom fields query failed", err)
	}

	return inertia.Render("Leads/Show", inertia.Props{
		"lead":             details(lead),
		"customFields":     fields,
		"scoreExplanation": "Engagement details will appear as campaign interactions are tracked.",
	})
}

func Edit(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}
	lead, response := findLead(r, workspaceID)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ManageLead(&lead)); err != nil {
		return web.Fail(err)
	}

	fields, err := customFieldInputs(r, workspaceID, lead.ID)
	if err != nil {
		return queryFailure(r, "leads.Edit custom fields query failed", err)
	}

	return inertia.Render("Leads/Edit", inertia.Props{
		"lead":         details(lead),
		"customFields": fields,
	})
}

func Update(r *web.Request) *web.Response {
	workspaceID, response := ActiveWorkspace(r)
	if response != nil {
		return response
	}
	lead, response := findLead(r, workspaceID)
	if response != nil {
		return response
	}
	if err := auth.Authorize(r, models.ManageLead(&lead)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[LeadForm]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := actions.UpdateLead(r, workspaceID, lead.ID, form.input())
	if err != nil {
		return leadActionFailure(r, err)
	}

	inertia.Flash(r, "toast", "Lead updated.")
	return web.Redirect(fmt.Sprintf("/leads/%d", updated.ID))
}

func ActiveWorkspace(r *web.Request) (int64, *web.Response) {
	workspaceID, err := handlers.ActiveWorkspaceID(r)
	if err != nil {
		return 0, handlers.WorkspaceFailure(r, "leads: resolve active workspace failed", err)
	}
	if err := auth.Authorize(r, models.AccessWorkspace(workspaceID)); err != nil {
		return 0, web.Fail(err)
	}

	return workspaceID, nil
}

func FindForWorkspace(r *web.Request, workspaceID, id int64) (models.Lead, *web.Response) {
	leads, err := db.Table("leads").
		WhereEq("workspace_id", workspaceID).
		WhereEq("id", id).
		WhereNull("archived_at").
		Limit(1).
		Get[models.Lead](r)
	if err != nil {
		return models.Lead{}, queryFailure(r, "leads record query failed", err)
	}
	if len(leads) == 0 {
		return models.Lead{}, web.Abort(http.StatusNotFound)
	}

	return leads[0], nil
}

func findLead(r *web.Request, workspaceID int64) (models.Lead, *web.Response) {
	id, err := r.PathInt("id")
	if err != nil {
		return models.Lead{}, web.Abort(http.StatusBadRequest)
	}

	return FindForWorkspace(r, workspaceID, id)
}

func customFieldInputs(r *web.Request, workspaceID, leadID int64) ([]customFieldView, error) {
	definitions, err := db.Table("custom_field_definitions").
		WhereEq("workspace_id", workspaceID).
		OrderBy("id").
		Get[models.CustomFieldDefinition](r)
	if err != nil {
		return nil, fmt.Errorf("load workspace %d custom field definitions: %w", workspaceID, err)
	}

	values := make(map[int64]string)
	if leadID != 0 {
		stored, err := db.Table("lead_custom_values").
			WhereEq("workspace_id", workspaceID).
			WhereEq("lead_id", leadID).
			Get[models.LeadCustomValue](r)
		if err != nil {
			return nil, fmt.Errorf("load custom values for lead %d: %w", leadID, err)
		}
		for _, value := range stored {
			if value.Value.V != nil {
				values[value.CustomFieldDefinitionID] = fmt.Sprint(value.Value.V)
			}
		}
	}

	fields := make([]customFieldView, 0, len(definitions))
	for _, definition := range definitions {
		fields = append(fields, customFieldView{
			Key:       definition.Key,
			Label:     definition.Label,
			FieldType: definition.FieldType,
			Value:     values[definition.ID],
		})
	}

	return fields, nil
}

func listItem(lead models.Lead) leadListItem {
	return leadListItem{
		ID:               lead.ID,
		FirstName:        lead.FirstName,
		LastName:         lead.LastName,
		Email:            lead.Email,
		Company:          lead.Company,
		Source:           lead.Source,
		LifecycleStage:   lead.LifecycleStage,
		EngagementScore:  lead.EngagementScore,
		CampaignEligible: lead.CampaignEligible,
		CreatedAt:        lead.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func details(lead models.Lead) leadDetails {
	return leadDetails{
		ID:               lead.ID,
		FirstName:        lead.FirstName,
		LastName:         lead.LastName,
		Email:            lead.Email,
		Phone:            lead.Phone,
		Company:          lead.Company,
		JobTitle:         lead.JobTitle,
		Source:           lead.Source,
		LifecycleStage:   lead.LifecycleStage,
		EngagementScore:  lead.EngagementScore,
		CampaignEligible: lead.CampaignEligible,
		CreatedAt:        lead.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        lead.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func leadActionFailure(r *web.Request, err error) *web.Response {
	var inputError *actions.LeadInputError
	if errors.As(err, &inputError) {
		return web.Invalid(inputError.Field, inputError.Message)
	}
	if errors.Is(err, actions.ErrLeadNotFound) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}

func queryFailure(r *web.Request, message string, err error) *web.Response {
	slog.ErrorContext(r, message, "error", err)
	return web.Abort(http.StatusInternalServerError)
}
