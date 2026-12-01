package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAvatarVersionFromHeader(t *testing.T) {
	assert.Equal(t, "0123456789abcdef0123456789abcdef",
		AvatarVersionFromHeader("data:image/png;v=0123456789abcdef0123456789abcdef;base64,"))
	assert.Empty(t, AvatarVersionFromHeader(""))
	assert.Empty(t, AvatarVersionFromHeader("data:image/png;base64,"))
}

// TestFormatLogsAttachAvatarVersions verifies the admin log views expose the
// avatar version (never the image) so the table can render uploaded avatars.
func TestFormatLogsAttachAvatarVersions(t *testing.T) {
	oldDB := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	DB = db
	defer func() { DB = oldDB }()

	require.NoError(t, db.AutoMigrate(&User{}))
	withAvatar := User{Username: "withavatar", Password: "password123", Role: common.RoleAdminUser, AffCode: "a1"}
	withoutAvatar := User{Username: "noavatar", Password: "password123", Role: common.RoleCommonUser, AffCode: "a2"}
	require.NoError(t, db.Create(&withAvatar).Error)
	require.NoError(t, db.Create(&withoutAvatar).Error)
	version := "0123456789abcdef0123456789abcdef"
	require.NoError(t, SetUserAvatar(withAvatar.Id, "data:image/png;v="+version+";base64,AAAA"))

	newLogs := func() []*Log {
		return []*Log{{UserId: withAvatar.Id}, {UserId: withoutAvatar.Id}, {UserId: 0}}
	}

	logs := newLogs()
	FormatAdminLogs(logs)
	assert.Equal(t, version, logs[0].AvatarVersion)
	assert.Empty(t, logs[1].AvatarVersion)
	assert.Empty(t, logs[2].AvatarVersion)

	logs = newLogs()
	FormatRootLogs(logs)
	assert.Equal(t, version, logs[0].AvatarVersion)
	assert.Empty(t, logs[1].AvatarVersion)
}
