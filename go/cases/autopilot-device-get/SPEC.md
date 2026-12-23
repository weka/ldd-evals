# Look up one device

## Why

Support engineers ask "what does the service know about device X right now?"
many times a day. Today they read the whole `GET /devices` list and search it.

## What we want

- Add `GET /devices/{tenant}/{id}` to the HTTP API. It returns `200`,
  `application/json`, and the device as JSON, in the same shape one element of
  `GET /devices` has today.
- When the store has no such device, answer `404`.
- When the store cannot be read (for example, its file is missing or not valid
  JSON), answer `503`. The operator must be able to find the cause in the
  service log.
- A support engineer sees the response body, so it must make sense to them.
- The endpoint is read-only and needs no write grant.
