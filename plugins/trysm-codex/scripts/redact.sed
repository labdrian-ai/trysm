# Covers what looks like a secret with [redacted] in one line of JSON
# (review-5-8-1). Run as: LC_ALL=C sed -E -f redact.sed
# Shared by hooks/capture.sh and scripts/import-dialogs.sh. Best-effort: a
# secret of a shape not listed here is kept.
#
# Only token characters are replaced, never a quote or a backslash, so a JSON
# line stays valid JSON. A token prefix must start after a character that is not
# a letter, a digit, or "_" (or after a JSON escape \n, \r, \t), so "task-" and
# "skill" do not match "sk-".

# Private key blocks. In JSON their newlines are \n escapes on one line. The
# body stops at a quote or a backslash that is not \n, \r, \t, so the string
# around it is kept. The second rule takes a block with no END line.
s/-----BEGIN [A-Z ]*PRIVATE KEY-----(\\[nrt]|[^\\"-]|-[^\\"-])*-----END [A-Z ]*PRIVATE KEY-----/[redacted]/g
s/-----BEGIN [A-Z ]*PRIVATE KEY-----(\\[nrt]|[^\\"-]|-[^\\"-])*/[redacted]/g

# Token prefixes: sk- (OpenAI, Anthropic), ghp_ gho_ ghu_ ghs_ ghr_ (GitHub),
# github_pat_, AKIA and ASIA (AWS access key ids), xoxb- xoxp- xoxa- xoxr- xoxs-
# (Slack).
s/(^|[^A-Za-z0-9_]|\\[nrt])sk-[A-Za-z0-9_-]{20,}/\1[redacted]/g
s/(^|[^A-Za-z0-9_]|\\[nrt])gh[pousr]_[A-Za-z0-9]{20,}/\1[redacted]/g
s/(^|[^A-Za-z0-9_]|\\[nrt])github_pat_[A-Za-z0-9_]{20,}/\1[redacted]/g
s/(^|[^A-Za-z0-9_]|\\[nrt])A[SK]IA[0-9A-Z]{16}/\1[redacted]/g
s/(^|[^A-Za-z0-9_]|\\[nrt])xox[a-z]-[A-Za-z0-9-]{10,}/\1[redacted]/g

# The value after password=, token=, secret=, api_key= (also api-key=), in any
# case. An opening quote (\" in JSON, or ') stays; a bare " is never taken,
# since in one line of JSON it ends the string; the value ends at a quote,
# a backslash, a space, or one of , ; &.
s/([Pp][Aa][Ss][Ss][Ww][Oo][Rr][Dd]|[Tt][Oo][Kk][Ee][Nn]|[Ss][Ee][Cc][Rr][Ee][Tt]|[Aa][Pp][Ii][_-][Kk][Ee][Yy])=(\\"|')?[^\\" ',;&]+/\1=\2[redacted]/g
