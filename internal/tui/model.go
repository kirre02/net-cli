package tui

import (
	"sort"
	"time"

	"github.com/kirre02/net-cli/internal/domain"
	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/kirre02/net-cli/internal/storage"
)

type focus int

const (
	focusSidebar focus = iota
	focusRequest
	focusResponse
)

type sidebarMode int

const (
	sidebarCollections sidebarMode = iota
	sidebarRequests
)

type requestField int

const (
	fieldMethod requestField = iota
	fieldURL
	fieldHeaders
	fieldBody
)

type responseTab int

const (
	responseTabBody responseTab = iota
	responseTabHeaders
)

type headerEditField int

const (
	headerKeyField headerEditField = iota
	headerValueField
)

const requestFieldCount = fieldBody + 1

type model struct {
	store *storage.SQLite

	client *httpclient.Client

	sending     bool
	response    *httpclient.Response
	responseErr error

	collections        []domain.Collection
	selectedCollection int

	requests             []domain.Request
	selectedRequestIndex int
	activeRequest        *domain.Request

	activeResponseTab responseTab

	selectedField requestField

	editingURL bool
	urlDraft   string
	urlCursor  int
	saving     bool

	editingHeaders bool
	editingHeader  bool

	selectedHeader int

	editingMethod bool
	methodDraft   domain.HTTPMethod
	methodIndex   int

	headerDraftKey    string
	headerDraftValue  string
	headerOriginalKey string

	headerEditField headerEditField
	headerCursor    int

	editingBody bool
	bodyDraft   string
	bodyCursor  int

	sidebarMode  sidebarMode
	focusedPanel focus

	width   int
	height  int
	loading bool
	err     error
}

func initialModel(store *storage.SQLite) *model {
	return &model{
		store:         store,
		client:        httpclient.NewClient(10 * time.Second),
		focusedPanel:  focusSidebar,
		sidebarMode:   sidebarCollections,
		selectedField: fieldMethod,
	}
}

func sortedHeaderKeys(headers map[string]string) []string {
	keys := make([]string, 0, len(headers))

	for key := range headers {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}
