# Simplified `Listen` grammar (B0)

This is **not** a general Apache parser. It reads a small, documented subset of configuration text and reports everything else it cannot model as `incomplete`.

## Accepted
```
line      = ws* ( comment | directive )? ws* EOL      ; CRLF or LF
comment   = "#" any*                                   ; whole-line only
directive = "Listen" ws+ endpoint
endpoint  = port | ipv4 ":" port | "[" ipv6 "]" ":" port
port      = 1..65535 (decimal digits only)
```
`Listen` is matched case-insensitively. `0.0.0.0` and `[::]` are per-family wildcards; a bare port is treated as an any-family wildcard (conservative). IPv4-mapped IPv6 addresses are normalized to IPv4.

## Reported as incomplete (typed issue, with line number only)
`Include`/`IncludeOptional`, `Define`/`Undefine`/`Use`, `${…}` inside a `Listen` argument, section openers `<…>` (conditionals, VirtualHost), `Listen *:port`, hostnames, a protocol argument (`Listen 443 https`), extra tokens, invalid port (0, >65535, non-numeric), malformed IPv4/IPv6, trailing inline comments after a directive, any line ending in `\` (Apache joins it with the next line, comments included), directive names with anything but ASCII letters, digits and `_` (quoted names such as `"Include" x`, a byte order mark, non-breaking spaces), no `Listen` found, and any exceeded limit.

## Ignored (not interpreted)
All other directives (including ones containing `${…}`) are skipped without meaning being assigned; they do not make coverage incomplete on their own. Control characters (other than tab) on any line are a syntax issue. They still count toward the directive limit.

## Limits
| Limit | Value |
|---|---|
| Input size | 64 KiB |
| Line length | 1024 bytes |
| Directives (non-blank, non-comment lines) | 256 |
| Listeners | 64 |

Exceeding a limit stops parsing and yields an incomplete result; no partial all-clear is produced.

## Resulting state
| Parse result | State |
|---|---|
| At least one valid `Listen`, no issue | complete |
| Any issue, including no `Listen` and a limit reached part-way | partial; valid `Listen` lines are kept |
| Input larger than the size limit | unavailable; nothing is read |
| Never parsed | unknown |

Contradictory values built by other code are invalid. Only *complete* can lead to an all-clear (ADR-0005).

## Known gaps
Quoted values, backslash escapes, `Listen` inside conditional sections, per-platform default bindings, and intra-config overlap other than exact duplicates are not analysed.
