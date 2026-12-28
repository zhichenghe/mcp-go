package server

import (
	"encoding/json"
	"sync/atomic"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const largeIDSamplingResult = `{"role":"assistant","model":"test","stopReason":"toolUse","content":[{"type":"tool_use","id":"call","name":"lookup","input":{"id":9007199254740993,"count":2}}]}`

func TestStdioSamplingResponsePreservesToolUseInputNumbers(t *testing.T) {
	session := &stdioSession{pendingRequests: make(map[int64]chan *samplingResponse)}
	responseChan := make(chan *samplingResponse, 1)
	session.pendingRequests[1] = responseChan
	handled := session.handleSamplingResponse(json.RawMessage(`{"jsonrpc":"2.0","id":1,"result":` + largeIDSamplingResult + `}`))
	require.True(t, handled)
	response := <-responseChan
	require.NoError(t, response.err)
	assertSamplingToolInputNumbers(t, response.result)
}

func TestStreamableHTTPSamplingResponsePreservesToolUseInputNumbers(t *testing.T) {
	session := newStreamableHttpSession("test-session", nil, nil, nil, nil, new(atomic.Int64))
	go func() {
		item := <-session.samplingRequestChan
		item.response <- samplingResponseItem{requestID: item.requestID, result: json.RawMessage(largeIDSamplingResult)}
	}()
	result, err := session.RequestSampling(t.Context(), mcp.CreateMessageRequest{})
	require.NoError(t, err)
	assertSamplingToolInputNumbers(t, result)
}

func assertSamplingToolInputNumbers(t *testing.T, result *mcp.CreateMessageResult) {
	t.Helper()
	blocks, ok := result.Content.([]mcp.Content)
	require.True(t, ok)
	require.Len(t, blocks, 1)
	tool, ok := blocks[0].(mcp.ToolUseContent)
	require.True(t, ok)
	bytes, err := json.Marshal(tool.Input)
	require.NoError(t, err)
	var args struct {
		ID    int64 `json:"id"`
		Count int   `json:"count"`
	}
	require.NoError(t, json.Unmarshal(bytes, &args))
	assert.Equal(t, int64(9007199254740993), args.ID)
	assert.Equal(t, 2, args.Count)
}
