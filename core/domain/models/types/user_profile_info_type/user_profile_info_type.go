package user_profile_info_type

type UserProfileInfoType string

const (
	FIRST_NAME    = "F_NM"
	LAST_NAME     = "L_NM"
	USER_NAME     = "U_NM"
	DATE_OF_BIRTH = "DOB"
	MOBILE_NUMBER = "M_NM"
	AVATAR_IMAGE  = "A_IMG"
	TIME_ZONE     = "TM_ZN"
	UNKNOWN       = "UNKWN"
)

func Values() []UserProfileInfoType {
	return []UserProfileInfoType{
		FIRST_NAME,
		LAST_NAME,
		USER_NAME,
		DATE_OF_BIRTH,
		MOBILE_NUMBER,
		AVATAR_IMAGE,
		TIME_ZONE,
	}
}

func Of(profileInfoTypeCd string) UserProfileInfoType {
	switch profileInfoTypeCd {
	case string(FIRST_NAME):
		return FIRST_NAME
	case string(LAST_NAME):
		return LAST_NAME
	case string(USER_NAME):
		return USER_NAME
	case string(DATE_OF_BIRTH):
		return DATE_OF_BIRTH
	case string(MOBILE_NUMBER):
		return MOBILE_NUMBER
	case string(AVATAR_IMAGE):
		return AVATAR_IMAGE
	case string(TIME_ZONE):
		return TIME_ZONE
	default:
		return UNKNOWN
	}
}
