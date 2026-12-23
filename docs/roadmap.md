# Roadmap

Work not yet done.

## Recordings of the real API

`api/interactions.json` holds no call: the specification and the types come
from what was known of ConvertKit's v3 API without calling it, and nothing has
checked them against what the API answers. Record each operation once, with an
account's `CONVERTKIT_API_SECRET`: `ListSubscribers`, `ListSubscriberTags`,
`CreateBroadcast` and `UpdateBroadcast`, the broadcasts as drafts that are
deleted again by hand, since the library has no call to delete one.

Write `pkg/convertkit/record_test.go` as
[devtool's guide](https://github.com/MarkRosemaker/devtool/blob/main/docs/new-api-library.md)
says, starting with `apitest.Recording`, which gives the library
`make record`. Run it, read the recording, and fix what it shows the
specification got wrong. Once the recordings are committed and the tests
replay them, delete the test: it is needed again only to record something
new, and can be written again then.
