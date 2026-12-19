package member

type MemberRegisterRequest struct{ Name, Phone, Birthday, Remark string }

type MemberUpdateRequest struct {
	MemberRegisterRequest
	ID, Version int
}
