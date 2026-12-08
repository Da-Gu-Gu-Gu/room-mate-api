Sign in with a provider ID token. In **Authorize**, enter `Bearer <access token>`. Success uses code 0. Application errors return null data.

### Application error codes

| Code | HTTP | Message |
|---|---|---|
| 1001 | 401 | Session expired |
| 1002 | 401 | Missing or invalid authorization header |
| 1003 | 401 | Invalid token |
| 1004 | 401 | Invalid token claims |
| 1005 | 401 | Invalid authenticated user |
| 1006 | 401 | Sign-in failed |
| 1007 | 401 | A verified email is required |
| 1010 | 400 | Invalid request |
| 1011 | 404 | Route not found |
| 1012 | 405 | Method not allowed |
| 1013 | 501 | Not implemented |
| 1019 | 503 | Database unavailable |
| 1014 | 500 | Internal Server Error |
| 1015 | 400 | Invalid user ID |
| 1016 | 403 | You can only access your own profile |
| 1017 | 403 | Access forbidden |
| 1018 | 404 | Resource not found |
| 1020 | 400 | Invalid theme ID |
| 1021 | 400 | Theme ID is required |
| 1022 | 404 | Theme not found |
| 1030 | 400 | Invalid room ID |
| 1031 | 403 | You do not have permission to access this room |
| 1032 | 404 | Room not found |
| 1033 | 400 | Invalid invitee ID |
| 1034 | 400 | Invalid invitation ID |
| 1035 | 400 | Invalid new owner ID |
| 1036 | 404 | Invitation not found |
| 1041 | 409 | You already belong to an active room |
| 1042 | 409 | A pending invitation already exists |
| 1043 | 409 | Invitation is no longer pending |
| 1044 | 409 | Transfer ownership before leaving |
| 1045 | 409 | Cannot transfer ownership to yourself |
| 1046 | 409 | The new owner must be an active room member |
| 1047 | 400 | User is not an active member of this room |
| 1050 | 400 | Image file is required |
| 1051 | 413 | Image must be 5 MB or smaller |
| 1052 | 400 | Unable to read image |
| 1053 | 400 | Only JPEG, PNG, and WebP images are allowed |
| 1054 | 503 | Image storage is unavailable |
| 1055 | 500 | Unable to upload image |
| 1060 | 400 | Invalid bill ID |
| 1061 | 404 | Room bill not found |
| 1062 | 400 | Invalid receipt image URL |
| 1063 | 403 | An active room membership is required for bill shares |
| 1064 | 400 | Assigned shares must add up to the bill total |
| 1065 | 400 | Invalid bill shares |
| 1066 | 409 | Shares have already been assigned |
| 1084 | 400 | Invalid payment ID |
| 1085 | 404 | Payment not found |
| 1086 | 403 | Only the bill creator can review payments |
| 1087 | 400 | Payment amount exceeds the available balance or is not positive |
| 1088 | 409 | This payment has already been reviewed. |
| 1100 | 400 | Invalid task ID |
| 1101 | 400 | Limit must be between 1 and 100 |
| 1102 | 400 | Offset must be nonnegative |
| 1103 | 400 | Invalid task request |
| 1104 | 403 | Task access forbidden |
| 1105 | 404 | Task or occurrence not found |
| 1106 | 409 | The task or occurrence no longer permits this action |
| 1107 | 400 | Invalid occurrence ID |
| 1108 | 400 | Invalid completion payload |
| 1109 | 400 | Status must be active, paused, or archived |
| 1110 | 400 | Invalid members payload |
