package user

import (
	"fmt"
	"strings"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/user_profile_info_type"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_master"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_profile_info"
)

type User struct {
	UserID          *int32       `json:"userId,omitempty"`
	UserEmailID     *string      `json:"userEmailId,omitempty"`
	UserPassword    *string      `json:"userPassword,omitempty"`
	IsActive        bool         `json:"isActive,omitempty"`
	IsLdapUser      bool         `json:"isLdapUser,omitempty"`
	UserProfileInfo *UserProfile `json:"userProfileInfo,omitempty"`
	UserName        *string      `json:"userName,omitempty"`
}

func (u *User) String() string {
	return fmt.Sprintf("{UserID: %d, UserEmailID: %s, UserPassword: %s, IsActive: %t, IsLdapUser: %t, UserProfileInfo: %s, UserName: %s}", *u.UserID, *u.UserEmailID, *u.UserPassword, u.IsActive, u.IsLdapUser, u.UserProfileInfo, *u.UserName)
}

type UserProfile struct {
	UserName     *string `json:"userName,omitempty"`
	FirstName    *string `json:"firstName,omitempty"`
	LastName     *string `json:"lastName,omitempty"`
	MobileNumber *string `json:"mobile,omitempty"`
	AvatarImage  *string `json:"avatar,omitempty"`
	TimeZone     *string `json:"timeZone,omitempty"`
}

func (up *UserProfile) String() string {
	return fmt.Sprintf("{UserName: %s, FirstName: %s, LastName: %s, MobileNumber: %s, AvatarImage: %s, TimeZone: %s}", *up.UserName, *up.FirstName, *up.LastName, *up.MobileNumber, *up.AvatarImage, *up.TimeZone)
}

func FromUserDB(userDB *user_master.UserMaster) *User {
	user := &User{
		UserID:      &userDB.UserID,
		UserEmailID: &userDB.UserEmail.String,
	}

	if userDB.IsActive == "" || strings.EqualFold(userDB.IsActive, "Y") {
		user.IsActive = true
	} else {
		user.IsActive = false
	}

	if userDB.IsLdapUser == "" || strings.EqualFold(userDB.IsLdapUser, "Y") {
		user.IsLdapUser = true
	} else {
		user.IsLdapUser = false
	}

	return user
}

func FromUserDBAndUserProfileDB(userDB *user_master.UserMaster, userProfiles []*user_profile_info.UserProfileInfo) *User {
	user := &User{
		UserID:      &userDB.UserID,
		UserEmailID: &userDB.UserEmail.String,
	}

	if userDB.IsActive == "" || strings.EqualFold(userDB.IsActive, "Y") {
		user.IsActive = true
	} else {
		user.IsActive = false
	}

	if userDB.IsLdapUser == "" || strings.EqualFold(userDB.IsLdapUser, "Y") {
		user.IsLdapUser = true
	} else {
		user.IsLdapUser = false
	}

	userProfile := &UserProfile{}
	for _, up := range userProfiles {
		switch user_profile_info_type.Of(up.ProfileInfoTypeCd) {
		case user_profile_info_type.FIRST_NAME:
			userProfile.FirstName = &up.UserProfileInfoValue.String
		case user_profile_info_type.LAST_NAME:
			userProfile.LastName = &up.UserProfileInfoValue.String
		case user_profile_info_type.USER_NAME:
			userProfile.UserName = &up.UserProfileInfoValue.String
		case user_profile_info_type.AVATAR_IMAGE:
			userProfile.AvatarImage = &up.UserProfileInfoValue.String
		case user_profile_info_type.TIME_ZONE:
			userProfile.TimeZone = &up.UserProfileInfoValue.String
		case user_profile_info_type.MOBILE_NUMBER:
			userProfile.MobileNumber = &up.UserProfileInfoValue.String
		}
	}

	user.UserProfileInfo = userProfile

	return user
}
