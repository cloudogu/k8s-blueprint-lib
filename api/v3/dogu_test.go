package v3

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

func TestDogu_DeepCopy(t *testing.T) {
	falsePtr := false
	version1234 := "1.2.3-4"
	tests := []struct {
		name  string
		given *Dogu
		want  *Dogu
	}{
		{
			name: "empty",
			given: &Dogu{
				Name:    "test",
				Version: &version1234,
				Absent:  &falsePtr,
			},
			want: &Dogu{
				Name:    "test",
				Version: &version1234,
				Absent:  &falsePtr,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, tt.given.DeepCopy(), "DeepCopy()")
		})
	}
}

func TestDogu_JSONRoundtrip(t *testing.T) {
	t.Run("v3 dogu keeps api version, nested values and mapped values", func(t *testing.T) {
		given := `{"name":"official/nexus","version":"1.0.0","doguApiVersion":"v3","values":{"resources":{"requests":{"memory":"2Gi"}},"replicas":2,"enabled":true,"list":["a","b"]},"mappedValues":{"logging/root":"WARN"}}`

		var dogu Dogu
		require.NoError(t, json.Unmarshal([]byte(given), &dogu))

		require.NotNil(t, dogu.DoguApiVersion)
		assert.Equal(t, DoguApiVersionV3, *dogu.DoguApiVersion)
		assert.Equal(t, map[string]string{"logging/root": "WARN"}, dogu.MappedValues)
		require.NotNil(t, dogu.Values)
		assert.JSONEq(t, `{"resources":{"requests":{"memory":"2Gi"}},"replicas":2,"enabled":true,"list":["a","b"]}`, string(dogu.Values.Raw))

		actual, err := json.Marshal(dogu)
		require.NoError(t, err)
		assert.JSONEq(t, given, string(actual))
	})
	t.Run("v2 dogu without new fields omits them", func(t *testing.T) {
		given := `{"name":"official/redmine","version":"6.0.6-1"}`

		var dogu Dogu
		require.NoError(t, json.Unmarshal([]byte(given), &dogu))

		assert.Nil(t, dogu.DoguApiVersion)
		assert.Nil(t, dogu.Values)
		assert.Nil(t, dogu.MappedValues)

		actual, err := json.Marshal(dogu)
		require.NoError(t, err)
		assert.JSONEq(t, given, string(actual))
	})
}

func TestDogu_DeepCopy_V3Fields(t *testing.T) {
	v3 := DoguApiVersionV3
	given := &Dogu{
		Name:           "official/nexus",
		DoguApiVersion: &v3,
		Values:         &apiextensionsv1.JSON{Raw: []byte(`{"resources":{"requests":{"memory":"2Gi"}}}`)},
		MappedValues:   map[string]string{"logging/root": "WARN"},
	}

	copied := given.DeepCopy()

	require.NotNil(t, copied.DoguApiVersion)
	assert.Equal(t, DoguApiVersionV3, *copied.DoguApiVersion)
	assert.JSONEq(t, `{"resources":{"requests":{"memory":"2Gi"}}}`, string(copied.Values.Raw))
	assert.Equal(t, map[string]string{"logging/root": "WARN"}, copied.MappedValues)

	copied.MappedValues["logging/root"] = "DEBUG"
	assert.Equal(t, "WARN", given.MappedValues["logging/root"])
}
