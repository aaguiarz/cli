package storetest

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/openfga/go-sdk/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errRelationNotFound = errors.New("relation 'doc#nope' not found")

func resultsWith(err error) TestResults {
	tuples := []client.ClientContextualTupleKey{{User: "user:anne", Relation: "viewer", Object: "doc:1"}}
	got := true

	return TestResults{Results: []TestResult{{
		Name: "t1",
		CheckResults: []ModelTestCheckSingleResult{{
			Request:  client.ClientCheckRequest{User: "user:anne", ContextualTuples: tuples},
			Expected: true, Got: &got, Error: err, TestResult: err == nil,
		}},
		ListObjectsResults: []ModelTestListObjectsSingleResult{{
			Request:  client.ClientListObjectsRequest{User: "user:anne", ContextualTuples: tuples},
			Expected: []string{"doc:1"}, Got: []string{"doc:1"}, Error: err, TestResult: err == nil,
		}},
		ListUsersResults: []ModelTestListUsersSingleResult{{
			Request:  client.ClientListUsersRequest{Relation: "viewer", ContextualTuples: tuples},
			Expected: ModelTestListUsersAssertion{Users: []string{"user:anne"}},
			Got:      ModelTestListUsersAssertion{Users: []string{"user:anne"}}, Error: err, TestResult: err == nil,
		}},
	}}}
}

// toJSON returns the single check, list objects and list users results as they are printed.
func toJSON(t *testing.T, results TestResults) []map[string]any {
	t.Helper()

	data, err := json.Marshal(results.Results)
	require.NoError(t, err)

	var decoded []struct {
		Check       []map[string]any `json:"check_results"`
		ListObjects []map[string]any `json:"list_objects_results"` //nolint:tagliatelle
		ListUsers   []map[string]any `json:"list_users_results"`   //nolint:tagliatelle
	}

	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Len(t, decoded, 1)

	return append(append(decoded[0].Check, decoded[0].ListObjects...), decoded[0].ListUsers...)
}

func TestResultsMarshalErrorMessage(t *testing.T) {
	t.Parallel()

	failed := toJSON(t, resultsWith(errRelationNotFound))
	require.Len(t, failed, 3)

	for _, result := range failed {
		assert.Equal(t, errRelationNotFound.Error(), result["error"])
		assert.Equal(t, false, result["test_result"])
	}

	passed := toJSON(t, resultsWith(nil))
	require.Len(t, passed, 3)

	for _, result := range passed {
		assert.Contains(t, result, "error")
		assert.Nil(t, result["error"])
		assert.Equal(t, true, result["test_result"])
		assert.NotNil(t, result["expected"])
		assert.NotNil(t, result["got"])
	}
}

func TestResultsOmitTuples(t *testing.T) {
	t.Parallel()

	results := resultsWith(nil)

	for _, result := range toJSON(t, results) {
		assert.Contains(t, result["request"], "contextual_tuples")
	}

	results.OmitTuples()

	for _, result := range toJSON(t, results) {
		assert.NotContains(t, result["request"], "contextual_tuples")
	}
}
