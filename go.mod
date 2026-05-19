module github.com/getpoststack/go-sdk

go 1.22

// toolchain directive: when built with Go 1.22+ and GOTOOLCHAIN=auto
// (the default), Go transparently downloads this toolchain so the build
// gets the secure stdlib (closes GO-2026-4870 KeyUpdate DoS, GO-2026-4947
// x509 chain build, GO-2026-4602 os.Root escape, GO-2026-4601 IPv6 url
// parse, and 14 other stdlib advisories).
toolchain go1.25.9
