package collegehub

import "errors"

const RadarPassSeconds = 30 * 60

// App IDs for the four integrated tools and the central hub.
const (
	AppHub           = "college-hub"
	AppCitationCheck = "citation-check"
	AppNSFCRadar     = "nsfc-radar"
	AppFigureStudio  = "figure-studio"
	AppPosterStudio  = "poster-studio"
)

// Action types for pricing_rules.
const (
	ActionVerify      = "verify"
	ActionQuery       = "query"
	ActionDecodeGrant = "decode_grant"
	ActionGenerate    = "generate"
	ActionRevise      = "revise"
)

// User statuses.
const (
	UserStatusActive      = "active"
	UserStatusDeactivated = "deactivated"
	UserStatusDeleted     = "deleted"
)

// Standard API error codes.
const (
	ErrCodeAuthRequired        = "AUTH_REQUIRED"
	ErrCodeInsufficientCredits = "INSUFFICIENT_CREDITS"
	ErrCodeTrialLimit          = "DAILY_TRIAL_LIMIT"
	ErrCodePriceChanged        = "PRICE_CHANGED"
	ErrCodeUserDeactivated     = "USER_DEACTIVATED"
	ErrCodeUserDeleted         = "USER_DELETED"
	ErrCodeCodeCooldown        = "CODE_COOLDOWN"
	ErrCodeInvalidCode         = "INVALID_CODE"
	ErrCodeInvalidTicket       = "INVALID_TICKET"
	ErrCodeHubUnavailable      = "HUB_UNAVAILABLE"
)

var (
	ErrHubUnavailable = errors.New("college-hub unavailable")
)

// APIError represents a structured error returned by college-hub internal APIs.
type APIError struct {
	HTTPStatus   int    `json:"-"`
	Code         string `json:"code"`
	Message      string `json:"error"`
	Required     int    `json:"required,omitempty"`
	Available    int    `json:"available,omitempty"`
	CurrentPrice int    `json:"currentPrice,omitempty"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

type UserSummary struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	MaskedEmail    string `json:"maskedEmail"`
	Status         string `json:"status"`
	TrialClaimed   bool   `json:"trialClaimed"`
	DeactivatedAt  int64  `json:"deactivatedAt,omitempty"`
	RecoveredAt    int64  `json:"recoveredAt,omitempty"`
	CreatedAtUnix  int64  `json:"createdAtUnix"`
	LastSeenAtUnix int64  `json:"lastSeenAtUnix"`
}

type CreditBalance struct {
	TrialLimited         int    `json:"trialLimited,omitempty"`
	Available            int    `json:"available"`
	MonthlyAvailable     int    `json:"monthlyAvailable"`
	PermanentAvailable   int    `json:"permanentAvailable"`
	CompensateAvailable  int    `json:"compensateAvailable"`
	Frozen               int    `json:"frozen"`
	TotalSpent           int    `json:"totalSpent"`
	NearestExpiryUnix    int64  `json:"nearestExpiryUnix,omitempty"`
	NearestExpiryBJ      string `json:"nearestExpiryBj,omitempty"`
	NearestExpiryCredits int    `json:"nearestExpiryCredits,omitempty"`
}

// GuestRadarRequest is only sent by the radar service over the internal hub API.
// DeviceID comes from ResolveActor, never from browser-provided identifiers.
type GuestRadarRequest struct {
	DeviceID  string `json:"deviceId"`
	QueryHash string `json:"queryHash"`
	Check     bool   `json:"check"`
	Commit    bool   `json:"commit"`
}

type GuestRadarResult struct {
	FreeUntil int64 `json:"freeUntil"`
	Used      int   `json:"used"`
	Remaining int   `json:"remaining"`
}

type SubscriptionSummary struct {
	ID                  string `json:"id"`
	ProductID           string `json:"productId"`
	Status              string `json:"status"`
	AutoRenew           bool   `json:"autoRenew"`
	AnchorDay           int    `json:"anchorDay"`
	CurrentPeriodStart  int64  `json:"currentPeriodStart"`
	CurrentPeriodEnd    int64  `json:"currentPeriodEnd"`
	CurrentPeriodEndBJ  string `json:"currentPeriodEndBj"`
	ChannelAgreementNo  string `json:"channelAgreementNo,omitempty"`
	MonthlyCreditsQuota int    `json:"monthlyCreditsQuota"`
}

type PricingRule struct {
	AppID      string `json:"appId"`
	ActionType string `json:"actionType"`
	Credits    int    `json:"credits"`
	Label      string `json:"label"`
	Version    int    `json:"version"`
}

type Actor struct {
	LoggedIn           bool                   `json:"loggedIn"`
	DeviceID           string                 `json:"deviceId"`
	DeviceToken        string                 `json:"deviceToken,omitempty"`
	DeviceTrialClaimed bool                   `json:"deviceTrialClaimed"`
	TrialGiftCredits   int                    `json:"trialGiftCredits"`
	GuestTrialNotice   string                 `json:"guestTrialNotice,omitempty"`
	User               *UserSummary           `json:"user,omitempty"`
	Balance            CreditBalance          `json:"balance"`
	Subscription       *SubscriptionSummary   `json:"subscription,omitempty"`
	AppPricing         map[string]PricingRule `json:"appPricing,omitempty"`
	HubBaseURL         string                 `json:"hubBaseUrl"`
}

type ResolveActorRequest struct {
	SessionToken string `json:"sessionToken,omitempty"`
	DeviceToken  string `json:"deviceToken,omitempty"`
	FPHash       string `json:"fpHash,omitempty"`
	HWHash       string `json:"hwHash,omitempty"`
	IP           string `json:"ip,omitempty"`
	UserAgent    string `json:"userAgent,omitempty"`
	AppID        string `json:"appId,omitempty"`
}

type SendCodeRequest struct {
	Email       string `json:"email"`
	Purpose     string `json:"purpose,omitempty"` // login | register | deactivate | delete
	DeviceToken string `json:"deviceToken,omitempty"`
	FPHash      string `json:"fpHash,omitempty"`
	IP          string `json:"ip,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
}

type SendCodeResponse struct {
	OK                   bool   `json:"ok"`
	Email                string `json:"email"`
	UserStatus           string `json:"userStatus"` // active | new | deactivated
	DeviceTrialAvailable bool   `json:"deviceTrialAvailable"`
	TrialGiftCredits     int    `json:"trialGiftCredits"`
	CooldownSec          int    `json:"cooldownSec"`
	DevCode              string `json:"devCode,omitempty"`
}

type VerifyCodeRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	DeviceToken string `json:"deviceToken,omitempty"`
	FPHash      string `json:"fpHash,omitempty"`
	HWHash      string `json:"hwHash,omitempty"`
	IP          string `json:"ip,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	ReturnTo    string `json:"returnTo,omitempty"`
	AppID       string `json:"appId,omitempty"`
}

type VerifyCodeResponse struct {
	OK                   bool   `json:"ok"`
	Action               string `json:"action"` // logged_in | need_register | need_recover
	SessionToken         string `json:"sessionToken,omitempty"`
	DeviceToken          string `json:"deviceToken,omitempty"`
	Ticket               string `json:"ticket,omitempty"`
	RedirectURL          string `json:"redirectUrl,omitempty"`
	DeviceTrialAvailable bool   `json:"deviceTrialAvailable"`
	TrialGiftCredits     int    `json:"trialGiftCredits"`
	Actor                *Actor `json:"actor,omitempty"`
}

type LogoutRequest struct {
	SessionToken string `json:"sessionToken"`
}

type ReserveRequest struct {
	AppID           string `json:"appId"`
	TaskID          string `json:"taskId"`
	UserID          string `json:"userId"`
	ActionType      string `json:"actionType"`
	ExpectedCredits int    `json:"expectedCredits,omitempty"`
	Note            string `json:"note,omitempty"`
}

type ReserveResponse struct {
	OK              bool          `json:"ok"`
	TaskID          string        `json:"taskId"`
	ReservationID   string        `json:"reservationId"`
	ChargedCredits  int           `json:"chargedCredits"`
	AlreadyReserved bool          `json:"alreadyReserved"`
	Balance         CreditBalance `json:"balance"`
}

type SettleRequest struct {
	AppID  string `json:"appId"`
	TaskID string `json:"taskId"`
	Note   string `json:"note,omitempty"`
}

type SettleResponse struct {
	OK             bool          `json:"ok"`
	TaskID         string        `json:"taskId"`
	SettledCredits int           `json:"settledCredits"`
	AlreadySettled bool          `json:"alreadySettled"`
	Balance        CreditBalance `json:"balance"`
}

type ReleaseRequest struct {
	AppID  string `json:"appId"`
	TaskID string `json:"taskId"`
	Reason string `json:"reason,omitempty"`
}

type ReleaseResponse struct {
	OK                 bool          `json:"ok"`
	TaskID             string        `json:"taskId"`
	ReleasedCredits    int           `json:"releasedCredits"`
	CompensatedCredits int           `json:"compensatedCredits"`
	AlreadyReleased    bool          `json:"alreadyReleased"`
	Balance            CreditBalance `json:"balance"`
}
