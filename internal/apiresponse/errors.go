package apiresponse

// ErrorCode is a stable client-facing identifier. Never reuse a released number.
type ErrorCode int

const (
	CodeSessionExpired          ErrorCode = 1001
	CodeMissingAuthorization    ErrorCode = 1002
	CodeInvalidToken            ErrorCode = 1003
	CodeInvalidClaims           ErrorCode = 1004
	CodeInvalidIdentity         ErrorCode = 1005
	CodeSignInFailed            ErrorCode = 1006
	CodeEmailUnverified         ErrorCode = 1007
	CodeInvalidRequest          ErrorCode = 1010
	CodeRouteNotFound           ErrorCode = 1011
	CodeMethodNotAllowed        ErrorCode = 1012
	CodeNotImplemented          ErrorCode = 1013
	CodeDatabaseUnavailable     ErrorCode = 1019
	CodeInternalFailure         ErrorCode = 1014
	CodeInvalidUserID           ErrorCode = 1015
	CodeProfileForbidden        ErrorCode = 1016
	CodeAccessForbidden         ErrorCode = 1017
	CodeResourceNotFound        ErrorCode = 1018
	CodeInvalidThemeID          ErrorCode = 1020
	CodeThemeIDRequired         ErrorCode = 1021
	CodeThemeNotFound           ErrorCode = 1022
	CodeInvalidRoomID           ErrorCode = 1030
	CodeRoomForbidden           ErrorCode = 1031
	CodeRoomNotFound            ErrorCode = 1032
	CodeInvalidInviteeID        ErrorCode = 1033
	CodeInvalidInvitationID     ErrorCode = 1034
	CodeInvalidOwnerID          ErrorCode = 1035
	CodeInvitationNotFound      ErrorCode = 1036
	CodeAlreadyInRoom           ErrorCode = 1041
	CodePendingInvitationExists ErrorCode = 1042
	CodeInvitationNotPending    ErrorCode = 1043
	CodeOwnerCannotLeave        ErrorCode = 1044
	CodeCannotTransferToSelf    ErrorCode = 1045
	CodeTargetNotActiveMember   ErrorCode = 1046
	CodeNotActiveRoomMember     ErrorCode = 1047
	CodeImageRequired           ErrorCode = 1050
	CodeImageTooLarge           ErrorCode = 1051
	CodeImageUnreadable         ErrorCode = 1052
	CodeImageFormat             ErrorCode = 1053
	CodeStorageUnavailable      ErrorCode = 1054
	CodeImageUploadFailed       ErrorCode = 1055
	CodeInvalidBillID           ErrorCode = 1060
	CodeBillNotFound            ErrorCode = 1061
	CodeInvalidReceipt          ErrorCode = 1062
	CodeShareForbidden          ErrorCode = 1063
	CodeShareTotalMismatch      ErrorCode = 1064
	CodeInvalidShares           ErrorCode = 1065
	CodeSharesAlreadyAssigned   ErrorCode = 1066
	CodeInvalidPaymentID        ErrorCode = 1084
	CodePaymentNotFound         ErrorCode = 1085
	CodeReviewForbidden         ErrorCode = 1086
	CodeInvalidPaymentAmount    ErrorCode = 1087
	CodePaymentAlreadyReviewed  ErrorCode = 1088
	CodeInvalidTaskID           ErrorCode = 1100
	CodeInvalidLimit            ErrorCode = 1101
	CodeInvalidOffset           ErrorCode = 1102
	CodeTaskInvalid             ErrorCode = 1103
	CodeTaskForbidden           ErrorCode = 1104
	CodeTaskNotFound            ErrorCode = 1105
	CodeTaskConflict            ErrorCode = 1106
	CodeInvalidOccurrenceID     ErrorCode = 1107
	CodeInvalidCompletion       ErrorCode = 1108
	CodeInvalidTaskStatus       ErrorCode = 1109
	CodeInvalidRoster           ErrorCode = 1110
)

type errorDefinition struct {
	status  int
	message string
}

var catalog = map[ErrorCode]errorDefinition{
	CodeSessionExpired:          {401, "Session expired"},
	CodeMissingAuthorization:    {401, "Missing or invalid authorization header"},
	CodeInvalidToken:            {401, "Invalid token"},
	CodeInvalidClaims:           {401, "Invalid token claims"},
	CodeInvalidIdentity:         {401, "Invalid authenticated user"},
	CodeSignInFailed:            {401, "Sign-in failed"},
	CodeEmailUnverified:         {401, "A verified email is required"},
	CodeInvalidRequest:          {400, "Invalid request"},
	CodeRouteNotFound:           {404, "Route not found"},
	CodeMethodNotAllowed:        {405, "Method not allowed"},
	CodeNotImplemented:          {501, "Not implemented"},
	CodeDatabaseUnavailable:     {503, "Database unavailable"},
	CodeInternalFailure:         {500, "Internal Server Error"},
	CodeInvalidUserID:           {400, "Invalid user ID"},
	CodeProfileForbidden:        {403, "You can only access your own profile"},
	CodeAccessForbidden:         {403, "Access forbidden"},
	CodeResourceNotFound:        {404, "Resource not found"},
	CodeInvalidThemeID:          {400, "Invalid theme ID"},
	CodeThemeIDRequired:         {400, "Theme ID is required"},
	CodeThemeNotFound:           {404, "Theme not found"},
	CodeInvalidRoomID:           {400, "Invalid room ID"},
	CodeRoomForbidden:           {403, "You do not have permission to access this room"},
	CodeRoomNotFound:            {404, "Room not found"},
	CodeInvalidInviteeID:        {400, "Invalid invitee ID"},
	CodeInvalidInvitationID:     {400, "Invalid invitation ID"},
	CodeInvalidOwnerID:          {400, "Invalid new owner ID"},
	CodeInvitationNotFound:      {404, "Invitation not found"},
	CodeAlreadyInRoom:           {409, "You already belong to an active room"},
	CodePendingInvitationExists: {409, "A pending invitation already exists"},
	CodeInvitationNotPending:    {409, "Invitation is no longer pending"},
	CodeOwnerCannotLeave:        {409, "Transfer ownership before leaving"},
	CodeCannotTransferToSelf:    {409, "Cannot transfer ownership to yourself"},
	CodeTargetNotActiveMember:   {409, "The new owner must be an active room member"},
	CodeNotActiveRoomMember:     {400, "User is not an active member of this room"},
	CodeImageRequired:           {400, "Image file is required"},
	CodeImageTooLarge:           {413, "Image must be 5 MB or smaller"},
	CodeImageUnreadable:         {400, "Unable to read image"},
	CodeImageFormat:             {400, "Only JPEG, PNG, and WebP images are allowed"},
	CodeStorageUnavailable:      {503, "Image storage is unavailable"},
	CodeImageUploadFailed:       {500, "Unable to upload image"},
	CodeInvalidBillID:           {400, "Invalid bill ID"},
	CodeBillNotFound:            {404, "Room bill not found"},
	CodeInvalidReceipt:          {400, "Invalid receipt image URL"},
	CodeShareForbidden:          {403, "An active room membership is required for bill shares"},
	CodeShareTotalMismatch:      {400, "Assigned shares must add up to the bill total"},
	CodeInvalidShares:           {400, "Invalid bill shares"},
	CodeSharesAlreadyAssigned:   {409, "Shares have already been assigned"},
	CodeInvalidPaymentID:        {400, "Invalid payment ID"},
	CodePaymentNotFound:         {404, "Payment not found"},
	CodeReviewForbidden:         {403, "Only the bill creator can review payments"},
	CodeInvalidPaymentAmount:    {400, "Payment amount exceeds the available balance or is not positive"},
	CodePaymentAlreadyReviewed:  {409, "This payment has already been reviewed."},
	CodeInvalidTaskID:           {400, "Invalid task ID"},
	CodeInvalidLimit:            {400, "Limit must be between 1 and 100"},
	CodeInvalidOffset:           {400, "Offset must be nonnegative"},
	CodeTaskInvalid:             {400, "Invalid task request"},
	CodeTaskForbidden:           {403, "Task access forbidden"},
	CodeTaskNotFound:            {404, "Task or occurrence not found"},
	CodeTaskConflict:            {409, "The task or occurrence no longer permits this action"},
	CodeInvalidOccurrenceID:     {400, "Invalid occurrence ID"},
	CodeInvalidCompletion:       {400, "Invalid completion payload"},
	CodeInvalidTaskStatus:       {400, "Status must be active, paused, or archived"},
	CodeInvalidRoster:           {400, "Invalid members payload"},
}
