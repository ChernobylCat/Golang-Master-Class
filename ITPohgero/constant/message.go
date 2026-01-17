package constant

// response
const (
	NotFound            = "Data not found"
	RoleIsWrong         = "Role is wrong"
	TokenNotFound       = "Token not found, you mush assign token header"
	TokenNotVerify      = "Token not verify"
	TokenNotInValid     = "Token invalid"
	SeederSuccess       = "Seeder success added"
	NotSave             = "Failed to saving data, check your input data"
	Save                = "Success to saving data"
	Update              = "Success to update data"
	Delete              = "Success to delete data"
	ErrServer           = "Internal server error"
	EmailPhoneDuplicate = "I suspect an error has occurred because the email or phone has been used"
	Duplicate           = "Duplicate, data is ready"
)

// validation
const (
	Required    = "Required"
	Lte         = "Less Than or Equal"
	Gte         = "Greater than or equal"
	Min         = "Minimum"
	Max         = "Maximum"
	Numeric     = "Numeric"
	Email       = "Incorrect email format. Correct example itpohgero@gmail.com"
	PhoneNumber = "Incorrect phone number format. Correct example +6281331419339"
	Alpha       = "You are not allowed to enter anything other than alpha"
	Base64      = "Base64 validation failed. Ensure input data is properly encoded in base64 format."
)
