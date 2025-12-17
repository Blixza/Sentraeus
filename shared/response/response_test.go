package response_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	resp := response.Ok("123", nil)
	require.Equal(t, resp.Status, 200)
}

func TestCreated(t *testing.T) {
	t.Parallel()

	resp := response.Created("123", nil)
	require.Equal(t, resp.Status, 201)
}
