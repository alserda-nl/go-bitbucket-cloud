package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alserda-nl/go-bitbucket-cloud/models"
)

func TestFileETag_IsTheContentsMD5Quoted(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "an empty file",
			content:  "",
			expected: `"d41d8cd98f00b204e9800998ecf8427e"`,
		},
		{
			name:     "a line of text",
			content:  "hello\n",
			expected: `"b1946ac92492d2347c6235b4d2611184"`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := models.FileETag([]byte(testCase.content))

			assert.Equal(t, testCase.expected, actual, "FileETag(%q)", testCase.content)
		})
	}
}
