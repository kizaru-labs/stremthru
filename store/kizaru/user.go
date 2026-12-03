package kizaru

import (
	"net/http"

	"github.com/MunifTanjim/stremthru/store"
)

// GetUserData is Kizaru's account/info payload. The account is always returned;
// PlanStatus is null when it has no current pass.
type GetUserData struct {
	Id         string         `json:"id"`
	PlanStatus *GetPlanStatus `json:"planStatus"`
}

type GetPlanStatus struct {
	Plan   string `json:"plan"`
	Status string `json:"status"` // "active" | "expired"
}

type GetUserParams struct {
	Ctx
}

func (c APIClient) GetUser(params *GetUserParams) (APIResponse[*GetUserData], error) {
	response := &Response[*GetUserData]{}
	res, err := c.Request(http.MethodGet, "/api/v1/account/info", params, response)
	return newAPIResponse(res, response.Data), err
}

// subscriptionStatus maps Kizaru's access-pass status onto StremThru's.
//
// Kizaru reports a binary live/lapsed window, so anything that is not "active"
// maps to expired: answering premium without a live pass would hand out paid
// bandwidth for free.
func subscriptionStatus(account *GetUserData) store.UserSubscriptionStatus {
	if account != nil && account.PlanStatus != nil && account.PlanStatus.Status == "active" {
		return store.UserSubscriptionStatusPremium
	}
	return store.UserSubscriptionStatusExpired
}
