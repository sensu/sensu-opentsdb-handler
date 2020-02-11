package main

import (
	"testing"

	corev2 "github.com/sensu/sensu-go/api/core/v2"
)

func TestMetricPointToOpenTSDBString(t *testing.T) {
	tests := []struct {
		name       string
		point      *corev2.MetricPoint
		entityName string
		expected   string
	}{
		{
			name:     "nil point gives empty string",
			point:    nil,
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := MetricPointToOpenTSDBString(test.point, test.entityName)

			if result != test.expected {
				t.Errorf("got %s, expected %s", result, test.expected)
			}
		})
	}
}
