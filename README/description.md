---
tagline: Newsletter subscribers and emails in Kit, in Go
---
A Go client for [Kit](https://kit.com), the newsletter service that used to be called ConvertKit. It lists the subscribers of an account and their tags, and writes emails to them, as drafts or for a set time.

It has four calls of [version 3 of the API](https://developers.kit.com/v3):

- `ListSubscribers` (`GET /v3/subscribers`): a page of the account's subscribers, 50 at most, with `page` from 1 to `total_pages`.
- `ListSubscriberTags` (`GET /v3/subscribers/{subscriber_id}/tags`): a subscriber's tags.
- `CreateBroadcast` (`POST /v3/broadcasts`): a broadcast, as a draft or scheduled for `send_at`.
- `UpdateBroadcast` (`PUT /v3/broadcasts/{broadcast_id}`): a broadcast's subject, content, sending time and other attributes.

The specification in `api/openapi.json` is written by hand from ConvertKit's documentation and the specification of `faetools/go-convertkit`, the client the legacy `faesite` used. No call is recorded: the types follow the documentation's examples.
