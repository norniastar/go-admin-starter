# API Overview

All application APIs are mounted under `/api/v1`. Responses are wrapped as:

```json
{
  "code": 0,
  "data": {},
  "msg": "ok"
}
```

`code = 0` means success. `40100` means the access token is missing, expired, or no longer whitelisted in Redis.

## Public

- `POST /api/v1/base/login`

## Authenticated Base

- `POST /api/v1/base/logout`
- `GET /api/v1/base/user-info`
- `GET /api/v1/base/menus`

## User And Authority

- Users: create, list, detail, update, delete, set authorities, change password, update status.
- Authorities: create, list, detail, update, delete, copy.
- Menus: create, list, tree, detail, update, delete, get/set authority menus.
- Casbin: get policy paths, update policies.

## System Foundation

- APIs: create, list, detail, all, update, delete, batch delete.
- Dictionaries: create, list, detail, update, delete.
- Dictionary details: create, list, detail, get by type, update, delete.
- Configs: create, list, detail, get by key, update, delete.
- Files: upload, list, detail, delete, batch delete.
- Operation records: list, detail, delete, batch delete.
- Login logs: list, detail, delete, batch delete.
- User preferences: get current, update current.

Protected endpoints require `Authorization: Bearer <accessToken>`. Casbin then checks the current authority against the request path and method.

