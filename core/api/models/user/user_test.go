package user_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/user"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/user_profile_info_type"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_master"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_profile_info"
)

func TestUser_String(t *testing.T) {
	// Test User.String() method
	userID := int32(1)
	userEmailID := "test@example.com"
	userPassword := "password"
	userName := "testuser"

	user := user.User{
		UserID:       &userID,
		UserEmailID:  &userEmailID,
		UserPassword: &userPassword,
		IsActive:     true,
		IsLdapUser:   false,
		UserName:     &userName,
	}

	// We're just checking that the method doesn't panic and returns a string
	actual := user.String()
	if actual == "" {
		t.Error("Expected User.String() to return a non-empty string")
	}
}

func TestUserProfile_String(t *testing.T) {
	// Test UserProfile.String() method
	userName := "testuser"
	firstName := "Test"
	lastName := "User"
	mobileNumber := "1234567890"
	avatarImage := "avatar.png"
	timeZone := "UTC"

	userProfile := user.UserProfile{
		UserName:     &userName,
		FirstName:    &firstName,
		LastName:     &lastName,
		MobileNumber: &mobileNumber,
		AvatarImage:  &avatarImage,
		TimeZone:     &timeZone,
	}

	// We're just checking that the method doesn't panic and returns a string
	actual := userProfile.String()
	if actual == "" {
		t.Error("Expected UserProfile.String() to return a non-empty string")
	}
}

func TestFromUserDB(t *testing.T) {
	// Test converting from UserMaster to User
	userID := int32(1)
	userEmail := "test@example.com"
	userPassword := "password"

	userDB := &user_master.UserMaster{
		UserID:       userID,
		UserEmail:    pgtype.Text{String: userEmail, Valid: true},
		UserPassword: userPassword,
		IsActive:     "Y",
		IsLdapUser:   "N",
	}

	userDTO := user.FromUserDB(userDB)

	if userDTO.UserID == nil || *userDTO.UserID != userID {
		t.Errorf("Expected UserID to be %d, got %v", userID, userDTO.UserID)
	}

	if userDTO.UserEmailID == nil || *userDTO.UserEmailID != userEmail {
		t.Errorf("Expected UserEmailID to be %s, got %v", userEmail, userDTO.UserEmailID)
	}

	if !userDTO.IsActive {
		t.Error("Expected IsActive to be true")
	}

	if userDTO.IsLdapUser {
		t.Error("Expected IsLdapUser to be false")
	}

	// Test with inactive user
	userDBInactive := &user_master.UserMaster{
		UserID:       userID,
		UserEmail:    pgtype.Text{String: userEmail, Valid: true},
		UserPassword: userPassword,
		IsActive:     "N",
		IsLdapUser:   "Y",
	}

	userInactive := user.FromUserDB(userDBInactive)

	if userInactive.IsActive {
		t.Error("Expected IsActive to be false")
	}

	if !userInactive.IsLdapUser {
		t.Error("Expected IsLdapUser to be true")
	}
}

func TestFromUserDBAndUserProfileDB(t *testing.T) {
	// Test converting from UserMaster and UserProfileInfo to User
	userID := int32(1)
	userEmail := "test@example.com"
	userPassword := "password"
	firstName := "Test"
	lastName := "User"
	userName := "testuser"
	mobileNumber := "1234567890"
	avatarImage := "avatar.png"
	timeZone := "UTC"

	userDB := &user_master.UserMaster{
		UserID:       userID,
		UserEmail:    pgtype.Text{String: userEmail, Valid: true},
		UserPassword: userPassword,
		IsActive:     "Y",
		IsLdapUser:   "N",
	}

	userProfiles := []*user_profile_info.UserProfileInfo{
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.FIRST_NAME),
			UserProfileInfoValue: pgtype.Text{String: firstName, Valid: true},
		},
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.LAST_NAME),
			UserProfileInfoValue: pgtype.Text{String: lastName, Valid: true},
		},
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.USER_NAME),
			UserProfileInfoValue: pgtype.Text{String: userName, Valid: true},
		},
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.MOBILE_NUMBER),
			UserProfileInfoValue: pgtype.Text{String: mobileNumber, Valid: true},
		},
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.AVATAR_IMAGE),
			UserProfileInfoValue: pgtype.Text{String: avatarImage, Valid: true},
		},
		{
			UserID:               userID,
			ProfileInfoTypeCd:    string(user_profile_info_type.TIME_ZONE),
			UserProfileInfoValue: pgtype.Text{String: timeZone, Valid: true},
		},
	}

	userDTO := user.FromUserDBAndUserProfileDB(userDB, userProfiles)

	if userDTO.UserID == nil || *userDTO.UserID != userID {
		t.Errorf("Expected UserID to be %d, got %v", userID, userDTO.UserID)
	}

	if userDTO.UserEmailID == nil || *userDTO.UserEmailID != userEmail {
		t.Errorf("Expected UserEmailID to be %s, got %v", userEmail, userDTO.UserEmailID)
	}

	if !userDTO.IsActive {
		t.Error("Expected IsActive to be true")
	}

	if userDTO.IsLdapUser {
		t.Error("Expected IsLdapUser to be false")
	}

	if userDTO.UserProfileInfo == nil {
		t.Fatal("Expected UserProfileInfo to be non-nil")
	}

	if userDTO.UserProfileInfo.FirstName == nil || *userDTO.UserProfileInfo.FirstName != firstName {
		t.Errorf("Expected FirstName to be %s, got %v", firstName, userDTO.UserProfileInfo.FirstName)
	}

	if userDTO.UserProfileInfo.LastName == nil || *userDTO.UserProfileInfo.LastName != lastName {
		t.Errorf("Expected LastName to be %s, got %v", lastName, userDTO.UserProfileInfo.LastName)
	}

	if userDTO.UserProfileInfo.UserName == nil || *userDTO.UserProfileInfo.UserName != userName {
		t.Errorf("Expected UserName to be %s, got %v", userName, userDTO.UserProfileInfo.UserName)
	}

	if userDTO.UserProfileInfo.MobileNumber == nil || *userDTO.UserProfileInfo.MobileNumber != mobileNumber {
		t.Errorf("Expected MobileNumber to be %s, got %v", mobileNumber, userDTO.UserProfileInfo.MobileNumber)
	}

	if userDTO.UserProfileInfo.AvatarImage == nil || *userDTO.UserProfileInfo.AvatarImage != avatarImage {
		t.Errorf("Expected AvatarImage to be %s, got %v", avatarImage, userDTO.UserProfileInfo.AvatarImage)
	}

	if userDTO.UserProfileInfo.TimeZone == nil || *userDTO.UserProfileInfo.TimeZone != timeZone {
		t.Errorf("Expected TimeZone to be %s, got %v", timeZone, userDTO.UserProfileInfo.TimeZone)
	}
}

func TestFromUserDBAndUserProfileDB_WithEmptyProfiles(t *testing.T) {
	// Test converting from UserMaster with no user profiles
	userID := int32(1)
	userEmail := "test@example.com"
	userPassword := "password"

	userDB := &user_master.UserMaster{
		UserID:       userID,
		UserEmail:    pgtype.Text{String: userEmail, Valid: true},
		UserPassword: userPassword,
		IsActive:     "Y",
		IsLdapUser:   "N",
	}

	var userProfiles []*user_profile_info.UserProfileInfo

	user := user.FromUserDBAndUserProfileDB(userDB, userProfiles)

	if user.UserID == nil || *user.UserID != userID {
		t.Errorf("Expected UserID to be %d, got %v", userID, user.UserID)
	}

	if user.UserEmailID == nil || *user.UserEmailID != userEmail {
		t.Errorf("Expected UserEmailID to be %s, got %v", userEmail, user.UserEmailID)
	}

	if user.UserProfileInfo == nil {
		t.Error("Expected UserProfileInfo to be non-nil even with no profiles")
	}
}
