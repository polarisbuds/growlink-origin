package cache

import (
	"testing"

	"growlink/internal/domain/entity"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStripUserSecrets_DropsPassword(t *testing.T) {
	password := "secret-password"
	image := "base64-image"
	nestedPassword := "nested-password"
	nestedImage := "nested-image"

	users := []entity.User{
		{
			Name:        "owner",
			Email:       "owner@example.com",
			Password:    &password,
			ImageBase64: &image,
			DepartmentMembers: []entity.DepartmentMember{
				{
					User: &entity.User{
						Name:        "dept-user",
						Password:    &nestedPassword,
						ImageBase64: &nestedImage,
					},
				},
			},
			TeamMembers: []entity.TeamMember{
				{
					Member: &entity.User{
						Name:        "team-user",
						Password:    &nestedPassword,
						ImageBase64: &nestedImage,
					},
				},
			},
		},
	}

	got := StripUserSecrets(users)
	require.Len(t, got, 1)
	assert.Nil(t, got[0].Password)
	assert.Nil(t, got[0].ImageBase64)
	assert.Equal(t, "owner", got[0].Name)
	require.NotNil(t, got[0].DepartmentMembers[0].User)
	assert.Nil(t, got[0].DepartmentMembers[0].User.Password)
	assert.Nil(t, got[0].DepartmentMembers[0].User.ImageBase64)
	require.NotNil(t, got[0].TeamMembers[0].Member)
	assert.Nil(t, got[0].TeamMembers[0].Member.Password)
	assert.Nil(t, got[0].TeamMembers[0].Member.ImageBase64)

	require.NotNil(t, users[0].Password)
	assert.Equal(t, password, *users[0].Password)
}
