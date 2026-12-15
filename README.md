# Room Mate API

Go backend for **Room Mate**, a household cost-sharing app. The API supports social sign-in, user profiles, shared rooms, room invitations and membership, household bills, bill-share allocation, themes, and reusable image uploads.

This README describes the implementation currently registered in the API router. The source code is authoritative; functionality that has handlers or DTOs but no registered route is identified as not exposed.

## Interactive API reference

Start the API with `make run` and open [Swagger UI](http://localhost:8080/docs/). On staging or production, open `/docs/` on the API host. The [Swagger 2.0 specification](docs/swagger.json) is also served at `/docs/doc.json`.

Document each endpoint above its Go handler with Swaggo annotations. Reference the Go request and response types and include the HTTP method and path in `@Router`. Run `make docs` from the repository root (requires Go), then commit the generated Swagger file with the handler. CI regenerates the file, validates it, and checks it against the Gin route table.

For authenticated requests, sign in with a provider ID token and enter `Bearer <data.AccessToken>` in **Authorize**. **Try it out** sends real requests to the current API environment.

## Contents

- [Technology stack](#technology-stack)
- [Architecture](#architecture)
- [Getting started](#getting-started)
- [Configuration](#configuration)
- [Database and migrations](#database-and-migrations)
- [API conventions](#api-conventions)
- [Endpoint reference](#endpoint-reference)
- [Application flows](#application-flows)
- [Image uploads and S3](#image-uploads-and-s3)
- [Room membership rules](#room-membership-rules)
- [Tasks](#tasks)
- [Development commands](#development-commands)

## Technology stack

- Go 1.26
- Gin HTTP framework
- PostgreSQL with GORM
- Google and Apple identity-token verification
- JWT access tokens signed with HS256
- AWS S3 using AWS SDK for Go v2
- godotenv for local environment-file loading
- golang-migrate for SQL migrations
- MIME detection with github.com/gabriel-vasile/mimetype

## Architecture

The request flow for protected API operations is:

~~~text
HTTP request
    -> Gin router
    -> JWT authentication middleware
    -> Handler (parse and validate input)
    -> Service (application/business rules)
    -> Repository (database operations through GORM)
    -> PostgreSQL
~~~

Image upload flow:

~~~text
multipart/form-data request
    -> UploadHandler (size and MIME validation)
    -> UploadService (generate unique object key)
    -> S3 storage
    -> public imageUrl returned to client
~~~

Main source directories:

| Path | Responsibility |
| --- | --- |
| cmd/server | Application entry point |
| internal/config | Loads environment configuration |
| internal/database | Opens the PostgreSQL connection |
| internal/router | Builds dependencies and registers routes |
| internal/handler | HTTP handlers |
| internal/middleware | JWT authentication |
| internal/dto | Request and response structures |
| internal/service | Application rules and orchestration |
| internal/repository | Database access and transactions |
| internal/model | GORM models |
| internal/storage | S3 implementation |
| migrations | Versioned up/down SQL migrations |

## Getting started

### Prerequisites

- Go 1.26 or a compatible newer toolchain
- Docker Compose and Docker, or a local PostgreSQL server
- Go toolchain for the bundled migration runner
- AWS credentials and an S3 bucket if testing image upload functionality

### 1. Configure environment

For local development, create a .env file in the repository root. See [Configuration](#configuration) for all environment keys read by the application.

### 2. Start PostgreSQL

~~~bash
make up
~~~

The Docker Compose file starts PostgreSQL 18 with these local development defaults:

| Setting | Value |
| --- | --- |
| Database | roommate |
| Username | user |
| Password | password |
| Port | 5432 |

For this local Compose database, set `DATABASE_URL=postgresql://user:password@localhost:5432/roommate?sslmode=disable`.

### 3. Apply migrations

~~~bash
make migrate-up
~~~

### 4. Run the API

~~~bash
go mod download
make run
~~~

The server listens on PORT, falling back to SERVER_PORT and then 8080. API routes are grouped under /api/v1, except for the /hello smoke-test endpoint.

## Configuration

Process environment variables take priority over an optional local .env file.

| Variable | Purpose |
| --- | --- |
| PORT / SERVER_PORT | HTTP port / local fallback |
| DATABASE_URL | PostgreSQL connection URL used by the API and migrations |
| SERVER_ENV | Environment label (currently loaded into config) |
| DATABASE_NAME | PostgreSQL database name |
| DATABASE_USER | PostgreSQL username |
| DATABASE_PASSWORD | PostgreSQL password |
| DATABASE_PORT | PostgreSQL port |
| JWT_SECRET | Secret used to sign and verify API JWTs |
| GOOGLE_CLIENT_ID | Expected Google token audience/client ID |
| APPLE_CLIENT_ID | Expected Apple token audience/client ID |
| AWS_REGION | AWS region used for S3 |
| AWS_S3_BUCKET | S3 bucket used for image uploads |

Existing local setups using DATABASE_NAME, DATABASE_USER, DATABASE_PASSWORD and DATABASE_PORT continue to work. Set DATABASE_URL explicitly for stag and prod.

When AWS_REGION and AWS_S3_BUCKET are both configured, the router initializes S3 storage. Without them, the API can start, but image upload and receipt URL validation operations that require storage will not work.

AWS credentials are loaded through the AWS SDK's default credential chain. For local development, use an AWS CLI profile or the standard AWS credential environment variables. In deployed environments, prefer an IAM role.

## Deploying dev, stag and prod

- **dev** runs on your Mac. Set SERVER_ENV=dev, DATABASE_URL, JWT_SECRET and GOOGLE_CLIENT_ID in .env. Run `make up`, `make migrate-up`, then `make run`.
- **stag** uses its own always-on Render Docker web service, PostgreSQL database, JWT secret and S3 bucket. Connect main, enable deploy after CI checks pass, set SERVER_ENV=stag and DATABASE_URL to the staging connection URL. Set the OAuth and upload variables below for this installation. Configure the pre-deploy command as `db-migrate up` and the health check as `/health/ready`. The image starts the API and scheduler by default.
- **prod** uses a separate service, database, credentials and bucket. Set SERVER_ENV=prod. Disable automatic deploy and promote the commit tested on staging. Use the same pre-deploy and readiness settings. Back up the database and verify restore before the first production rollout. For app rollback, deploy the previous schema-compatible release.
- **Verify** GET /health/live returns 200 while the process serves requests. GET /health/ready returns 200 when PostgreSQL responds or 503 with application code 1019 when unavailable. Point each Expo build's EXPO_PUBLIC_API_URL at its environment's URL including /api/v1. Test sign-in, an upload and scheduler activity on staging before promotion.

## Database and migrations

SQL migrations are stored in migrations/ and applied in version order. Use make migrate-up to apply pending migrations and make migrate-down to roll back one migration step.

Current schema concepts include:

- Users and provider identities for Google and Apple sign-in.
- Rooms and room membership history.
- Room invitations with pending/accepted/rejected states.
- Shared bill categories.
- Room bills and individually stored member shares.
- Receipt image object-key compatibility and the newer receipt image URL column.
- Recurring and one-time household tasks with scheduled occurrences, completion proof, and rotation membership.

Notable migrations include:

- 000011: room membership lifecycle constraints, including at most one active room per user and unique room codes/pending invitations.
- 000012: bill categories, room bills, member shares, and room bill payments.
- 000013: legacy room bill receipt image object-key column.
- 000014: room bill receipt image URL column for new records.
- 000015–000016: task scheduling, task members, and task occurrences.

Do not edit migrations that have already been applied to a database. Add a new paired up/down migration for future schema changes.

## API conventions

Every JSON response contains `code`, `data`, and `message`. Successful requests use code 0 and preserve their HTTP success status. The examples of resource payloads below describe the contents of `data`. Clients should read the token from `data.AccessToken` and profile data from `data` on GET /me.

```json
{"code":0,"data":{"tasks":[]},"message":"OK"}
```

Application error numbers are stable across endpoints. Use HTTP status for the request outcome and the JSON code for the specific reason. Every error returns null data. New errors require a new number and a catalog entry in `internal/apiresponse/errors.go`.

| Application code | HTTP | Public message |
| --- | --- | --- |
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
| 1014 | 500 | Internal Server Error |
| 1015 | 400 | Invalid user ID |
| 1016 | 403 | You can only access your own profile |
| 1017 | 403 | Access forbidden |
| 1019 | 503 | Database unavailable |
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

Message-only successes return HTTP 200 with code 0 and null data, including task status and roster updates.


- Base path: /api/v1.
- All routes under /api/v1 require Authorization: Bearer <access-token>, except POST /auth/google and POST /auth/apple.
- GET /health/live and GET /health/ready are public and are outside the /api/v1 group.
- GET /hello is also public and is outside the /api/v1 group.
- UUIDs are used for user, room, bill, category, and invitation identifiers unless a response DTO specifies otherwise.
- JSON request fields use camelCase.
- Image upload uses multipart/form-data with the field name image.
- Most validation errors return HTTP 400; unauthenticated requests return HTTP 401. Exact status codes vary by handler and are described below where useful.

Example request header:

~~~http
Authorization: Bearer <access-token>
Content-Type: application/json
~~~

## Endpoint reference

The following list reflects routes registered in internal/router/router.go.

### Public endpoints

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | /health/live | Liveness check; returns `Alive` |
| GET | /health/ready | Readiness check; pings PostgreSQL and returns 503/code 1019 when unavailable |
| GET | /hello | Basic server smoke test; returns a Hello, World! message |
| POST | /api/v1/auth/google | Verify a Google ID token and issue a Room Mate JWT |
| POST | /api/v1/auth/apple | Verify an Apple ID token and issue a Room Mate JWT |
| GET | /hello | Basic server smoke test; returns a Hello, World! message |
| POST | /api/v1/auth/google | Verify a Google ID token and issue a Room Mate JWT |
| POST | /api/v1/auth/apple | Verify an Apple ID token and issue a Room Mate JWT |

Social login request body for either provider:

~~~json
{
  "idToken": "<provider-id-token>"
}
~~~

The API requires a verified email from the provider. For a new provider identity, it creates a user and auth identity in a database transaction. Existing provider identities resolve to their linked user. A successful login returns an access token, Bearer token type, and user data. The JWT is signed with HS256 and expires after 24 hours.

The current `AuthResponse` DTO does not define JSON tags for its top-level fields, so the response keys are `AccessToken`, `TokenType`, and `User` (not camelCase). The nested user fields use their `UserResponse` JSON tags. Google login includes `createdAt` and `updatedAt`; the Apple handler currently omits those two fields.

Example response shape:

~~~json
{
  "AccessToken": "<room-mate-jwt>",
  "TokenType": "Bearer",
  "User": {
    "id": "<user-uuid>",
    "name": "Alex",
    "email": "alex@example.com",
    "profileUrl": "https://example.com/profile.jpg"
  }
}
~~~

### Current user and profile

All endpoints in this subsection require authentication.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | /api/v1/me | Return the current user's profile, room if they have one, and selected theme if present |
| PUT | /api/v1/users | Update the current user's profile |
| GET | /api/v1/users/:id | Get the current user's profile; access to another user's ID is forbidden |
| DELETE | /api/v1/users | Delete the current user's account |
| POST | /api/v1/users/theme | Select a theme for the current user |
| GET | /api/v1/users/theme | Get the current user's selected theme |

User update accepts optional fields:

~~~json
{
  "name": "New display name",
  "email": "person@example.com",
  "profileUrl": "https://example.com/profile.jpg"
}
~~~

Theme selection request:

~~~json
{
  "themeId": "<theme-uuid>"
}
~~~

### Themes

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | /api/v1/themes | List available themes |

### Image upload

| Method | Endpoint | Purpose |
| --- | --- | --- |
| POST | /api/v1/uploads/images | Upload one authenticated JPEG, PNG, or WebP image and receive its public `imageUrl` |

Send `multipart/form-data` with the field name `image`. The upload is authenticated, limited to 5 MB, and validated by detected MIME type. The route depends on configured S3 storage; without `AWS_REGION` and `AWS_S3_BUCKET`, it returns the storage-unavailable error.

Theme create, update, and delete handlers exist in the code, but they are **not currently registered as HTTP routes**. A theme detail handler also exists but is not exposed by the current router. The available theme routes are listing themes and reading/updating the authenticated user's selected theme through the user endpoints above.

### Rooms

| Method | Endpoint | Purpose |
| --- | --- | --- |
| POST | /api/v1/rooms | Create a room; the authenticated user is set as creator |
| GET | /api/v1/rooms/:id | Get a room by UUID |
| PUT | /api/v1/rooms/:id | Update room name and/or room number |
| DELETE | /api/v1/rooms/:id | Delete a room |

Create room request:

~~~json
{
  "roomName": "Samrong Apartment",
  "roomNumber": "A-1204"
}
~~~

Both roomName and roomNumber are required. The creator ID is taken from the authenticated user, not from the request body.

Room update accepts optional roomName and roomNumber fields.

### Room members and invitations

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | /api/v1/rooms/:id/members | Get room detail and its member information |
| POST | /api/v1/rooms/:id/invitations | Invite a user to the room |
| GET | /api/v1/invitations | Get invitations for the authenticated user |
| POST | /api/v1/invitations/:invitationId/accept | Accept an invitation |
| POST | /api/v1/invitations/:invitationId/decline | Decline an invitation |
| POST | /api/v1/rooms/:id/transfer-ownership | Transfer room ownership |
| POST | /api/v1/rooms/:id/leave | Leave the room |

Invite request:

~~~json
{
  "inviteeId": "<user-uuid>"
}
~~~

Ownership transfer request:

~~~json
{
  "newOwnerId": "<active-member-user-uuid>"
}
~~~

The authenticated user is used as the inviter/requester; clients should not submit an inviter ID.

### Bill categories and room bills

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | /api/v1/bill-categories | List bill categories |
| POST | /api/v1/rooms/:id/bills | Create a bill in a room |
| GET | /api/v1/rooms/:id/bills | List bills in a room |
| GET | /api/v1/rooms/:id/bills/:billId | Get one bill |
| POST | /api/v1/rooms/:id/bills/:billId/shares | Assign member share amounts for a bill |
| GET | /api/v1/rooms/:id/bills/:billId/shares | List member shares with payment summaries |
| POST | /api/v1/rooms/:id/bills/:billId/payments | Submit a partial or full payment with proof | 
| POST | /api/v1/rooms/:id/bills/:billId/payments/:paymentId/approve | Approve a pending payment (bill creator only) |
| POST | /api/v1/rooms/:id/bills/:billId/payments/:paymentId/reject | Reject a pending payment (bill creator only) |

Create bill request:

~~~json
{
  "categoryId": "<category-uuid>",
  "name": "Electricity bill",
  "description": "October electricity",
  "total": 1200,
  "dueDate": "2026-11-15T00:00:00Z",
  "receiptImageUrl": "https://your-bucket.s3.ap-southeast-1.amazonaws.com/uploads/images/<uuid>.jpg"
}
~~~

categoryId and name are required; total must be greater than zero. The room ID is taken from the URL and the creator is taken from the authenticated user. The service initializes the bill status as pending. The request DTO has a status field, but the current service does not use the submitted value when creating a bill.

Assign bill shares request:

~~~json
{
  "members": [
    {
      "userId": "<member-one-uuid>",
      "amount": 700
    },
    {
      "userId": "<member-two-uuid>",
      "amount": 500
    }
  ]
}
~~~

The members array must contain at least one item. Each item requires a userId and a positive amount. Share amounts may differ between members, but the sum must equal the bill total (compared in cents). Each user must be an active member of the room; duplicate users are rejected. Shares can only be assigned once per bill. The repository inserts all share rows in one transaction, so the operation succeeds or rolls back as a unit. A successful response is wrapped as `{ "members": [...] }`.

Get member shares:

~~~http
GET /api/v1/rooms/:id/bills/:billId/shares
~~~

The bill must belong to the room in :id, and the authenticated requester must be an active member of that room. The response contains a members array. Each member includes shareAmount, approvedAmount, pendingAmount, remainingAmount, and paymentStatus alongside the existing share and user fields. approvedAmount sums approved payments only; pendingAmount sums pending submissions separately. remainingAmount is shareAmount minus approvedAmount, so pending and rejected payments never reduce the outstanding balance. paymentStatus is unpaid when no payment has been approved, partially_paid when some but not all of the share is approved, and paid when the full share is approved.

## Application flows

### 1. Sign in

1. The client signs in with Google or Apple and obtains the provider ID token.
2. It sends the token to POST /api/v1/auth/google or POST /api/v1/auth/apple.
3. The API verifies the token and requires a verified email.
4. A new user and provider identity are created transactionally; returning users are loaded by provider identity.
5. The API returns a 24-hour JWT. The client includes it as a Bearer token on protected requests.

### 2. Create a room and invite housemates

1. An authenticated user creates a room with roomName and roomNumber.
2. The API uses the authenticated user as the creator/owner and creates the initial active membership with the admin/owner role.
3. The room owner invites an existing user using the room invitation endpoint.
4. The invitee checks their invitations.
5. The invitee accepts or declines the invitation.
6. On acceptance, the invitee joins the room if they do not already have an active room membership.

### 3. Create a bill, assign shares, and submit payments

1. If the bill has a receipt image, the client uploads it through POST /api/v1/uploads/images and receives a permanent imageUrl.
2. The client creates the bill and may pass that URL as receiptImageUrl. The API verifies that the requester is an active room member and validates that the URL belongs to the configured S3 bucket and uploads/images/ prefix. The bill is created with pending status; the request DTO's optional status field is currently ignored by the service.
3. The client assigns member shares through POST /api/v1/rooms/:id/bills/:billId/shares. Each selected user must be an active member, amounts must be positive and unique per user, and the sum must equal the bill total. Assignment is one-time per bill.
4. A member submits a payment against their own share through POST /api/v1/rooms/:id/bills/:billId/payments. The request includes billShareId, a positive amount, proofUrl, and an optional note. The authenticated user is used as the payer. Partial payments are supported, and the amount cannot exceed the remaining share amount calculated from existing pending and approved payments.

   Payment review flow:

1. A member submits a payment against their own bill share through POST /api/v1/rooms/:id/bills/:billId/payments. The authenticated user is used as the payer; clients cannot choose the payer or initial status.
2. The request includes billShareId, a positive amount, proofUrl, and an optional note. Partial payments are supported.
3. The payment is created with pending status. Pending and approved amounts count toward the share's committed amount; rejected payments do not.
4. The bill creator reviews the payment using the approve or reject endpoint. A room owner who did not create the bill cannot review it.
5. A review records reviewedBy and reviewedAt. Only pending payments can be reviewed; attempts to review an already approved or rejected payment return HTTP 409.
6. Review is transactional and locks the bill and payment rows so concurrent review requests cannot both change the same pending payment.

Payment submission currently validates the bill-share ownership and available balance, but the implementation does not serialize concurrent payment submissions with a lock. The bill/share read endpoint returns aggregate payment summaries; there is no dedicated GET/list/detail endpoint for individual payment records.

## Image uploads and S3

The generic image endpoint can be reused by features that need an image URL. It requires authentication but does not require the user to belong to a room.

### Upload contract

| Method | Endpoint | Content type | Multipart field |
| --- | --- | --- | --- |
| POST | /api/v1/uploads/images | multipart/form-data | image |

Example:

~~~bash
curl -X POST "http://localhost:8080/api/v1/uploads/images" \
  -H "Authorization: Bearer <access-token>" \
  -F "image=@./receipt.jpg"
~~~

The endpoint:
- Accepts JPEG, PNG, and WebP image bytes.
- Enforces a maximum file size of 5 MB.
- Detects MIME type from the file contents; it does not rely only on the supplied filename or Content-Type header.
- Stores the file under uploads/images/ with a generated UUID filename.
- Returns HTTP 201 with an imageUrl field.

Example response:

~~~json
{
  "imageUrl": "https://your-bucket.s3.ap-southeast-1.amazonaws.com/uploads/images/<uuid>.jpg"
}
~~~

### Receipt URL storage

New room bills store the complete public URL in room_bills.receipt_image_url rather than storing only the S3 object key. The service validates the URL against the configured bucket/region host and requires the key to use the uploads/images/ prefix. Existing rows that contain receipt_image_key are still mapped to public URLs when returned, for backward compatibility.

The URL is a stable direct S3 URL, not a presigned URL. Anyone who can access the URL may view the object if the bucket policy permits public reads. Do not upload sensitive/private images under a publicly readable prefix.

### S3 setup

Set AWS_REGION and AWS_S3_BUCKET and configure AWS credentials through the AWS SDK default credential chain. The application uploads objects using PutObject. Configure S3 permissions for the application identity and public-read access only if permanent public image URLs are intended.

A bucket policy for public reads can be scoped to uploads/images/* (replace the bucket name):

~~~json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "PublicReadUploadedImages",
      "Effect": "Allow",
      "Principal": "*",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::your-bucket/uploads/images/*"
    }
  ]
}
~~~

S3 Block Public Access settings must permit the policy if public reads are required. Keep object writes restricted to the application identity; do not grant public PutObject or DeleteObject.

## Room membership rules

- A user can have only one active room membership at a time.
- An active membership is represented by leave_at being NULL.
- Leaving closes the membership record rather than deleting its history.
- A user with an active room membership cannot accept another room invitation.
- Only the invitee can accept or decline their invitation.
- An invitation must be pending to be accepted or declined.
- Only the room owner can invite users or transfer ownership.
- The owner must transfer ownership to another active member before leaving.
- The new owner must already be an active member of the same room.
- Database partial unique indexes enforce one active room per user and prevent duplicate pending invitations for the same room and invitee.

## Development commands

| Command | Description |
| --- | --- |
| make up | Start PostgreSQL using docker/compose.yml |
| make down | Stop the Compose services |
| make run | Run the API server |
| make dev | Run the API server (same as make run) |
| make migrate-up | Apply all pending SQL migrations |
| make migrate-down | Roll back one migration step |
| make tidy | Run go mod tidy |


## Tasks

Apply migrations through `000016_monthly_tasks` before starting the updated server. Tasks use
`tasks`, `task_members`, and `task_occurrences`. Each occurrence stores a single
completion with an optional HTTPS `proofUrl`.

All task endpoints require the existing bearer token and active room membership.
The task creator or room owner can change status and replace the rotation roster.

| Method | Path under `/api/v1` | Purpose |
| --- | --- | --- |
| POST | `/rooms/:id/tasks` | Create a task and its first occurrence |
| GET | `/rooms/:id/tasks` | List tasks |
| GET | `/rooms/:id/tasks/:taskId` | Get a task and ordered rotation members |
| GET | `/rooms/:id/tasks/:taskId/occurrences` | Get scheduled turns and completion history |
| POST | `/rooms/:id/tasks/:taskId/occurrences/:occurrenceId/complete` | Complete or cover a pending turn |
| PATCH | `/rooms/:id/tasks/:taskId/status` | Set active, paused, or archived |
| PUT | `/rooms/:id/tasks/:taskId/members` | Replace a recurring task's ordered roster |

List endpoints accept `limit` (1–100, default 50) and `offset` (default 0).
Occurrence history is returned newest deadline first.

Example recurring task request, using real room membership IDs from the room's
members endpoint and a future deadline:

```json
{
  "name": "Clean the kitchen",
  "description": "Wipe counters and mop the floor",
  "scheduleType": "recurring",
  "firstDueAt": "2027-01-03T20:00:00+07:00",
  "frequency": "weekly",
  "timezone": "Asia/Bangkok",
  "repeatUntil": null,
  "gracePeriodMinutes": 1440,
  "memberIds": ["<first-room-member-id>", "<second-room-member-id>"]
}
```

For a one-time task, use `scheduleType: "one_time"`, exactly one member, and omit
`frequency` and `repeatUntil`. Monthly recurrence uses the original local day and time. Short months use their last day, then the original day resumes (January 31, February 28 or 29, March 31). Send `"frequency": "monthly"` for this schedule. Daily and weekly recurrence follow calendar days
in the supplied IANA time zone. The cutoff includes a turn due at `repeatUntil`.
The grace period defaults to 24 hours and accepts 0–10080 minutes.

The server runs the scheduler immediately at startup and every minute. It creates
turns up to seven days ahead in bounded batches, skipping departed members when
assigning new turns. Each task's cursor and new occurrences are committed together
under a row lock. Rotation advances per scheduled turn, including missed turns.
A task with no eligible members is paused. Its creator or room owner can replace
the roster and reactivate it.

Complete a turn with `{}` or `{"proofUrl":"https://example.com/proof.jpg"}`.
Any active roommate may cover a pending turn. The original assignee and actual
completing member are recorded separately. Retrying completion as the same member
returns the original result. Another completion receives HTTP 409.
At `expiresAt`, the turn becomes missed and completion receives HTTP 409. The UI
can show overdue when a pending turn has passed `dueAt`. Scheduler status updates
can lag by one tick, while completion checks expiry immediately.

Pausing stops new occurrence generation. Existing turns keep their deadlines.
Resuming skips elapsed dates that were never generated during the pause.
Archiving cancels all pending turns and is terminal. Replacing the roster starts
newly generated assignments from the first selected member. Already generated
turns retain their assigned member, including when that member leaves the room.
An active roommate can cover those turns during the grace period.

Run `go test ./...`. To also run the PostgreSQL migration and lifecycle tests,
set `TASK_TEST_DATABASE_URL` to a PostgreSQL keyword DSN such as
`host=localhost port=5432 user=user password=password dbname=roommate sslmode=disable`.
Tests create and remove an isolated schema and require schema creation permission.
