package tui

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/kirre02/net-cli/internal/domain"
	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/kirre02/net-cli/internal/storage"
)

type collectionsLoadedMsg struct {
	collections []domain.Collection
	err         error
}

type requestsLoadedMsg struct {
	collectionID string
	requests     []domain.Request
	err          error
}

type requestSavedMsg struct {
	request *domain.Request
	err     error
}

type requestSentMsg struct {
	response *httpclient.Response
	err      error
}

var supportedMethods = []domain.HTTPMethod{
	"GET",
	"POST",
	"PUT",
	"DELETE",
}

func (m *model) Init() tea.Cmd {
	return loadCollections(m.store)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case collectionsLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}

		m.collections = msg.collections
		m.selectedCollection = 0
		m.err = nil

	case requestsLoadedMsg:
		m.loading = false

		// Ignore results if the selected collection has changed.
		if len(m.collections) == 0 ||
			m.collections[m.selectedCollection].ID != msg.collectionID {
			return m, nil
		}

		m.err = msg.err
		if msg.err != nil {
			return m, nil
		}

		m.requests = msg.requests
		m.selectedRequestIndex = 0
		m.selectedField = fieldMethod
		m.sidebarMode = sidebarRequests
		m.updateActiveRequest()

	case requestSavedMsg:
		m.saving = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}

		for i := range m.requests {
			if m.requests[i].ID == msg.request.ID {
				m.requests[i] = *msg.request
				break
			}
		}

		m.updateActiveRequest()

		m.editingURL = false
		m.urlDraft = ""
		m.urlCursor = 0

		m.editingHeader = false
		m.editingHeaders = false
		m.headerDraftKey = ""
		m.headerDraftValue = ""
		m.headerOriginalKey = ""
		m.headerCursor = 0

		m.editingMethod = false
		m.methodDraft = ""
		m.methodIndex = 0

		m.editingBody = false
		m.bodyDraft = ""
		m.bodyCursor = 0

		m.err = nil

	case requestSentMsg:
		m.sending = false
		m.response = msg.response
		m.responseErr = msg.err
		m.activeResponseTab = responseTabBody

	case tea.PasteMsg:
		if m.saving || !m.editingBody {
			return m, nil
		}

		// Normalize Windows-style line endings.
		content := strings.ReplaceAll(msg.Content, "\r\n", "\n")
		content = strings.ReplaceAll(content, "\r", "\n")

		m.insertBodyText(content)
		return m, nil

	case tea.KeyPressMsg:
		if m.saving {
			return m, nil
		}

		if m.sending {
			return m, nil
		}

		if m.editingMethod {
			return m, m.handleMethodInput(msg)
		}

		if m.editingURL {
			return m, m.handleURLInput(msg)
		}

		if m.editingBody {
			return m, m.handleBodyInput(msg)
		}

		if m.editingHeader {
			return m, m.handleHeaderInput(msg)
		}

		if m.editingHeaders {
			return m, m.handleHeaderNavigation(msg)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "esc":
			if m.sidebarMode == sidebarRequests {
				m.sidebarMode = sidebarCollections
				m.requests = nil
				m.selectedRequestIndex = 0
				m.activeRequest = nil
				m.selectedField = fieldMethod
				m.err = nil
			}

		case "j":
			if m.focusedPanel == focusResponse {
				if m.activeResponseTab < responseTabHeaders {
					m.activeResponseTab++
				}
			} else if m.focusedPanel == focusSidebar {
				m.moveSelection(1)
			} else if m.focusedPanel == focusRequest {
				m.moveRequestField(1)
			}

		case "k":
			if m.focusedPanel == focusResponse {
				if m.activeResponseTab > responseTabBody {
					m.activeResponseTab--
				}
			} else if m.focusedPanel == focusSidebar {
				m.moveSelection(-1)
			} else if m.focusedPanel == focusRequest {
				m.moveRequestField(-1)
			}

		case "h":
			if m.focusedPanel > focusSidebar {
				m.focusedPanel--
			}

		case "l":
			if m.focusedPanel < focusResponse {
				m.focusedPanel++
			}

		case "left":
			if m.focusedPanel == focusResponse {
				if m.activeResponseTab > responseTabBody {
					m.activeResponseTab--
				}
			} else if m.focusedPanel > focusSidebar {
				m.focusedPanel--
			}

		case "right":
			if m.focusedPanel == focusResponse {
				if m.activeResponseTab < responseTabHeaders {
					m.activeResponseTab++
				}
			} else if m.focusedPanel < focusResponse {
				m.focusedPanel++
			}

		case "enter":
			if m.focusedPanel == focusSidebar {
				if m.sidebarMode == sidebarCollections {
					if len(m.collections) == 0 || m.loading {
						return m, nil
					}

					collectionID := m.collections[m.selectedCollection].ID
					m.loading = true
					m.err = nil
					return m, loadRequests(m.store, collectionID)
				}
			}

			if m.focusedPanel == focusRequest &&
				m.activeRequest != nil {
				switch m.selectedField {
				case fieldURL:
					m.startURLEditing()
				case fieldHeaders:
					m.startHeaderEditing()
				case fieldBody:
					m.startBodyEditing()
				case fieldMethod:
					m.startMethodEditing()
				}
			}
		case "s":
			if m.focusedPanel == focusRequest &&
				m.sidebarMode == sidebarRequests &&
				m.activeRequest != nil &&
				!m.sending {

				request := *m.activeRequest

				// Copy headers so the command uses a stable snapshot.
				request.Headers = cloneHeaders(request.Headers)

				m.sending = true
				m.response = nil
				m.responseErr = nil
				m.activeResponseTab = responseTabBody

				return m, sendRequest(m.client, &request)
			}
		}
	}

	return m, nil
}

func (m *model) startURLEditing() {
	if m.activeRequest == nil {
		return
	}

	m.urlDraft = m.activeRequest.URL
	m.urlCursor = len([]rune(m.urlDraft))
	m.editingURL = true
	m.err = nil
}

func (m *model) startMethodEditing() {
	if m.activeRequest == nil {
		return
	}

	m.methodIndex = 0

	for i, method := range supportedMethods {
		if method == m.activeRequest.Method {
			m.methodIndex = i
			break
		}
	}

	m.methodDraft = supportedMethods[m.methodIndex]
	m.editingMethod = true
	m.err = nil
}

func (m *model) handleMethodInput(msg tea.KeyPressMsg) tea.Cmd {
	saveKey, _ := saveShortcut()

	switch msg.String() {
	case "esc":
		m.editingMethod = false
		m.methodDraft = ""
		m.methodIndex = 0
		m.err = nil

	case "j", "down":
		m.methodIndex = (m.methodIndex + 1) % len(supportedMethods)
		m.methodDraft = supportedMethods[m.methodIndex]

	case "k", "up":
		m.methodIndex--

		if m.methodIndex < 0 {
			m.methodIndex = len(supportedMethods) - 1
		}

		m.methodDraft = supportedMethods[m.methodIndex]

	case saveKey:
		if m.activeRequest == nil {
			return nil
		}

		request := *m.activeRequest
		request.Method = m.methodDraft

		m.saving = true
		m.err = nil

		return saveRequest(m.store, request)
	}

	return nil
}

func (m *model) handleURLInput(msg tea.KeyPressMsg) tea.Cmd {
	saveKey, _ := saveShortcut()

	switch msg.String() {
	case "esc":
		m.editingURL = false
		m.urlDraft = ""
		m.urlCursor = 0
		m.err = nil

	case saveKey:
		if m.activeRequest == nil {
			return nil
		}

		request := *m.activeRequest
		request.URL = m.urlDraft

		m.saving = true
		m.err = nil
		return saveRequest(m.store, request)

	case "left":
		if m.urlCursor > 0 {
			m.urlCursor--
		}

	case "right":
		if m.urlCursor < len([]rune(m.urlDraft)) {
			m.urlCursor++
		}

	case "home":
		m.urlCursor = 0

	case "end":
		m.urlCursor = len([]rune(m.urlDraft))

	case "backspace":
		if m.urlCursor > 0 {
			runes := []rune(m.urlDraft)
			runes = append(runes[:m.urlCursor-1], runes[m.urlCursor:]...)
			m.urlDraft = string(runes)
			m.urlCursor--
		}

	case "delete":
		runes := []rune(m.urlDraft)
		if m.urlCursor < len(runes) {
			runes = append(runes[:m.urlCursor], runes[m.urlCursor+1:]...)
			m.urlDraft = string(runes)
		}

	case "enter":
		// Keep editing until the user saves or cancels.
		return nil

	default:
		// Insert typed characters at the cursor position.
		if msg.Text != "" {
			runes := []rune(m.urlDraft)
			insert := []rune(msg.Text)

			updated := make([]rune, 0, len(runes)+len(insert))
			updated = append(updated, runes[:m.urlCursor]...)
			updated = append(updated, insert...)
			updated = append(updated, runes[m.urlCursor:]...)

			m.urlDraft = string(updated)
			m.urlCursor += len(insert)
		}
	}

	return nil
}

func (m *model) startHeaderEditing() {
	if m.activeRequest == nil {
		return
	}

	m.editingHeaders = true
	m.selectedHeader = 0
	m.err = nil
}

func (m *model) handleHeaderNavigation(msg tea.KeyPressMsg) tea.Cmd {
	keys := sortedHeaderKeys(m.activeRequest.Headers)

	switch msg.String() {
	case "esc":
		m.editingHeaders = false
		m.selectedHeader = 0
		m.err = nil

	case "j", "down":
		if m.selectedHeader < len(keys)-1 {
			m.selectedHeader++
		}

	case "k", "up":
		if m.selectedHeader > 0 {
			m.selectedHeader--
		}

	case "a":
		m.startHeaderInput(true)

	case "e":
		if len(keys) > 0 {
			m.startHeaderInput(false)
		}

	case "d":
		if len(keys) == 0 {
			return nil
		}

		request := *m.activeRequest
		request.Headers = cloneHeaders(request.Headers)
		delete(request.Headers, keys[m.selectedHeader])

		m.saving = true
		m.err = nil
		return saveRequest(m.store, request)
	}

	return nil
}

func (m *model) startHeaderInput(isNew bool) {
	m.headerDraftKey = ""
	m.headerDraftValue = ""
	m.headerOriginalKey = ""
	m.headerEditField = headerKeyField

	if !isNew {
		keys := sortedHeaderKeys(m.activeRequest.Headers)
		if m.selectedHeader < 0 || m.selectedHeader >= len(keys) {
			return
		}

		key := keys[m.selectedHeader]
		m.headerDraftKey = key
		m.headerDraftValue = m.activeRequest.Headers[key]
		m.headerOriginalKey = key
	}

	m.headerCursor = len([]rune(m.headerDraftKey))
	m.editingHeader = true
	m.err = nil
}

func (m *model) handleHeaderInput(msg tea.KeyPressMsg) tea.Cmd {
	saveKey, _ := saveShortcut()

	switch msg.String() {
	case "esc":
		m.editingHeader = false
		m.headerDraftKey = ""
		m.headerDraftValue = ""
		m.headerOriginalKey = ""
		m.headerCursor = 0
		m.err = nil

	case "tab":
		if m.headerEditField == headerKeyField {
			m.headerEditField = headerValueField
			m.headerCursor = len([]rune(m.headerDraftValue))
		} else {
			m.headerEditField = headerKeyField
			m.headerCursor = len([]rune(m.headerDraftKey))
		}

	case saveKey:
		key := strings.TrimSpace(m.headerDraftKey)
		if key == "" {
			m.err = errors.New("header name cannot be empty")
			return nil
		}

		if m.activeRequest == nil {
			return nil
		}

		request := *m.activeRequest
		request.Headers = cloneHeaders(request.Headers)

		if m.headerOriginalKey != "" {
			delete(request.Headers, m.headerOriginalKey)
		}

		for existingKey := range request.Headers {
			if strings.EqualFold(existingKey, key) {
				m.err = errors.New("header already exists")
				return nil
			}
		}

		request.Headers[key] = m.headerDraftValue

		m.saving = true
		m.err = nil
		return saveRequest(m.store, request)

	case "left":
		if m.headerCursor > 0 {
			m.headerCursor--
		}

	case "right":
		if m.headerCursor < len([]rune(m.currentHeaderDraft())) {
			m.headerCursor++
		}

	case "home":
		m.headerCursor = 0

	case "end":
		m.headerCursor = len([]rune(m.currentHeaderDraft()))

	case "backspace":
		if m.headerCursor > 0 {
			runes := []rune(m.currentHeaderDraft())
			runes = append(runes[:m.headerCursor-1], runes[m.headerCursor:]...)
			m.setCurrentHeaderDraft(string(runes))
			m.headerCursor--
		}

	case "delete":
		runes := []rune(m.currentHeaderDraft())
		if m.headerCursor < len(runes) {
			runes = append(runes[:m.headerCursor], runes[m.headerCursor+1:]...)
			m.setCurrentHeaderDraft(string(runes))
		}

	case "enter":
		return nil

	default:
		if msg.Text != "" {
			runes := []rune(m.currentHeaderDraft())
			insert := []rune(msg.Text)

			updated := make([]rune, 0, len(runes)+len(insert))
			updated = append(updated, runes[:m.headerCursor]...)
			updated = append(updated, insert...)
			updated = append(updated, runes[m.headerCursor:]...)

			m.setCurrentHeaderDraft(string(updated))
			m.headerCursor += len(insert)
		}
	}

	return nil
}

func (m *model) currentHeaderDraft() string {
	if m.headerEditField == headerKeyField {
		return m.headerDraftKey
	}

	return m.headerDraftValue
}

func (m *model) setCurrentHeaderDraft(value string) {
	if m.headerEditField == headerKeyField {
		m.headerDraftKey = value
		return
	}

	m.headerDraftValue = value
}

func cloneHeaders(headers map[string]string) map[string]string {
	cloned := make(map[string]string, len(headers))

	for key, value := range headers {
		cloned[key] = value
	}

	return cloned
}

func (m *model) startBodyEditing() {
	if m.activeRequest == nil {
		return
	}

	m.bodyDraft = m.activeRequest.Body
	m.bodyCursor = len([]rune(m.bodyDraft))
	m.editingBody = true
	m.err = nil
}

func (m *model) handleBodyInput(msg tea.KeyPressMsg) tea.Cmd {
	saveKey, _ := saveShortcut()

	switch msg.String() {
	case "esc":
		m.editingBody = false
		m.bodyDraft = ""
		m.bodyCursor = 0
		m.err = nil

	case saveKey:
		if m.activeRequest == nil {
			return nil
		}

		request := *m.activeRequest
		request.Body = m.bodyDraft

		m.saving = true
		m.err = nil
		return saveRequest(m.store, request)

	case "left":
		if m.bodyCursor > 0 {
			m.bodyCursor--
		}

	case "right":
		if m.bodyCursor < len([]rune(m.bodyDraft)) {
			m.bodyCursor++
		}

	case "up":
		m.moveBodyCursorVertical(-1)

	case "down":
		m.moveBodyCursorVertical(1)

	case "home":
		m.moveBodyCursorToLineStart()

	case "end":
		m.moveBodyCursorToLineEnd()

	case "backspace":
		if m.bodyCursor > 0 {
			runes := []rune(m.bodyDraft)
			runes = append(runes[:m.bodyCursor-1], runes[m.bodyCursor:]...)
			m.bodyDraft = string(runes)
			m.bodyCursor--
		}

	case "delete":
		runes := []rune(m.bodyDraft)
		if m.bodyCursor < len(runes) {
			runes = append(runes[:m.bodyCursor], runes[m.bodyCursor+1:]...)
			m.bodyDraft = string(runes)
		}

	case "enter":
		m.insertBodyText("\n")

	default:
		if msg.Text != "" {
			m.insertBodyText(msg.Text)
		}
	}

	return nil
}

func (m *model) insertBodyText(value string) {
	runes := []rune(m.bodyDraft)
	insert := []rune(value)

	updated := make([]rune, 0, len(runes)+len(insert))
	updated = append(updated, runes[:m.bodyCursor]...)
	updated = append(updated, insert...)
	updated = append(updated, runes[m.bodyCursor:]...)

	m.bodyDraft = string(updated)
	m.bodyCursor += len(insert)
}

func (m *model) moveBodyCursorVertical(delta int) {
	runes := []rune(m.bodyDraft)

	lineStart := m.bodyCursor
	for lineStart > 0 && runes[lineStart-1] != '\n' {
		lineStart--
	}

	column := m.bodyCursor - lineStart

	if delta < 0 {
		if lineStart == 0 {
			return
		}

		previousEnd := lineStart - 1
		previousStart := previousEnd

		for previousStart > 0 && runes[previousStart-1] != '\n' {
			previousStart--
		}

		previousLength := previousEnd - previousStart
		if column > previousLength {
			column = previousLength
		}

		m.bodyCursor = previousStart + column
		return
	}

	lineEnd := m.bodyCursor
	for lineEnd < len(runes) && runes[lineEnd] != '\n' {
		lineEnd++
	}

	if lineEnd == len(runes) {
		return
	}

	nextStart := lineEnd + 1
	nextEnd := nextStart

	for nextEnd < len(runes) && runes[nextEnd] != '\n' {
		nextEnd++
	}

	nextLength := nextEnd - nextStart
	if column > nextLength {
		column = nextLength
	}

	m.bodyCursor = nextStart + column
}

func (m *model) moveBodyCursorToLineStart() {
	runes := []rune(m.bodyDraft)

	for m.bodyCursor > 0 && runes[m.bodyCursor-1] != '\n' {
		m.bodyCursor--
	}
}

func (m *model) moveBodyCursorToLineEnd() {
	runes := []rune(m.bodyDraft)

	for m.bodyCursor < len(runes) && runes[m.bodyCursor] != '\n' {
		m.bodyCursor++
	}
}

func loadCollections(store *storage.SQLite) tea.Cmd {
	return func() tea.Msg {
		collections, err := store.GetCollections(context.Background())
		return collectionsLoadedMsg{
			collections: collections,
			err:         err,
		}
	}
}

func loadRequests(store *storage.SQLite, collectionID string) tea.Cmd {
	return func() tea.Msg {
		requests, err := store.GetRequestsByCollection(
			context.Background(),
			collectionID,
		)

		return requestsLoadedMsg{
			collectionID: collectionID,
			requests:     requests,
			err:          err,
		}
	}
}

func saveRequest(
	store *storage.SQLite,
	request domain.Request,
) tea.Cmd {
	return func() tea.Msg {
		err := store.UpdateRequest(context.Background(), request)
		return requestSavedMsg{
			request: &request,
			err:     err,
		}
	}
}

func (m *model) updateActiveRequest() {
	if len(m.requests) == 0 ||
		m.selectedRequestIndex < 0 ||
		m.selectedRequestIndex >= len(m.requests) {
		m.activeRequest = nil
		return
	}

	m.activeRequest = &m.requests[m.selectedRequestIndex]
}

func sendRequest(
	client *httpclient.Client,
	request *domain.Request,
) tea.Cmd {
	return func() tea.Msg {
		headers := make(http.Header, len(request.Headers))

		for key, value := range request.Headers {
			headers.Set(key, value)
		}

		response, err := client.DoRequest(
			context.Background(),
			string(request.Method),
			request.URL,
			[]byte(request.Body),
			headers,
		)

		return requestSentMsg{
			response: response,
			err:      err,
		}
	}
}

func (m *model) moveSelection(delta int) {
	var count int

	if m.sidebarMode == sidebarCollections {
		count = len(m.collections)
	} else {
		count = len(m.requests)
	}

	if count == 0 {
		return
	}

	if m.sidebarMode == sidebarCollections {
		m.selectedCollection += delta

		if m.selectedCollection < 0 {
			m.selectedCollection = 0
		}

		if m.selectedCollection >= count {
			m.selectedCollection = count - 1
		}

		return
	}

	m.selectedRequestIndex += delta

	if m.selectedRequestIndex < 0 {
		m.selectedRequestIndex = 0
	}

	if m.selectedRequestIndex >= count {
		m.selectedRequestIndex = count - 1
	}

	m.updateActiveRequest()
}

func (m *model) moveRequestField(delta int) {
	m.selectedField += requestField(delta)

	if m.selectedField < fieldMethod {
		m.selectedField = fieldMethod
	}

	if m.selectedField >= requestFieldCount {
		m.selectedField = requestFieldCount - 1
	}
}

func saveShortcut() (key, label string) {
	switch runtime.GOOS {
	case "darwin":
		return "super+s", "⌘+S"
	case "linux":
		return "super+s", "Super+S"
	case "windows":
		return "ctrl+s", "Ctrl+S"
	default:
		return "ctrl+s", "Ctrl+S"
	}
}
