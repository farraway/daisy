# 0193. A declared variable over an env credential refuses the file

From Step Q41 of the plan implementing the 2026-11-19 swarm roadmap, on the maintainer's answer of 2026-12-04 to its Open Question 41. Built in that step: `docs/swarm.md` sections 3 (`repos[].services`) and 7.2 (the member's argv). Amends decision [166](0166-the-services-file-protected-and-the-credential-last.md), reversing its leaving out a member's declared line that names its `env` credential's variable.

**The gap.** Decision 166 put a slot's `--env <home>=/credential`
after every declared variable. An `env` credential reaches Docker by
`--env-file /dev/stdin`, which Docker ranks below every `--env`, so
ordering cannot protect it; 166 left a member's declared line naming
that variable out of the argv, silently. A declaration that never
takes effect stays wrong where it is written, and nothing tells its
author.

**The ruling** (the maintainer's, 2026-12-04): such a declaration is
refused, loudly, so it gets fixed. Of the three places a variable is
declared, two already give no member a credential's variable:
`repos[].env` refuses every secret's variable when `swarm.json` is
read (section 3, Secret values), and `deps.env` is given to the
dependency step and the check alone, which hold no credential. The
third is the product's test services file, read at a commit, never
from `swarm.json`: its `x-daisy-env` naming an env credential's
variable (any `keys` `env`, whichever persona runs) refuses the file,
as a file outside the subset is refused, with
`<file>: x-daisy-env.<VAR>: the variable of the credential
keys.<provider>.env; a secret's variable is never declared`. So does
one naming the swarm's token's variable (`forge.token_env`, `the
swarm's token forge.token_env` in the message) or the maintainer's
(`DAISY_MAINTAINER_TOKEN`, `the maintainer's token`), the maintainer's
second answer, of 2026-12-06: the file refuses the same names
`repos[].env` refuses, read from one list (`Config.Secrets`). Those
tokens are never given to a container, so a declaration of either
would take effect but name a secret's variable in a product's file. A
refused file is what section 3 and 7.6 already make of one: the
worker and the reviewers are launched without it, warned of it, and
the check does not run, its result the refusal, posted for the
reviewers; the comparison with CI names the file not compared. The
runner gives every declared line it is handed.

**Where.** The refusal sits where the file is read
(`reconcile.Git.TestServices`, the one reader behind the worker's,
the reviewers', the check's and the comparison with CI's), the
earliest point that holds both the file and the secrets' names:
`swarm.json`'s validation has the names but not the file, which is
read at each commit run. Refusing at the launch, in the runner, was
the alternative: it would fail one member's container and not the
file, leave the check given the variable, and tell the file's author
only through a run's fault. Refusing only the variable of the
persona that runs, not every env credential's, was the other: the
same file would then be refused for one role and run for another.
Refusing the env credentials' variables alone, not the two tokens',
was the first build's, before the second answer: a file would then
declare a name `repos[].env` refuses.

**As built: a slots provider's variables (Step OQ-F of the plan
implementing the 2026-11-19 swarm roadmap; the maintainer's ruling of
2026-12-06, a rule question asked alone).** The list held a `keys`
`env`'s variable, so a provider on slots added none, and a member on
a slot could be declared the very variable its CLI reads a credential
from (`OPENAI_API_KEY` beside a `codex` slot). `Config.Secrets` now
also holds, for each `keys` provider on `slots`, every variable section
9's table gives its CLI's credential (`provider.Providers`' `Env`, the
names a `keys` `env` may take, so no second list), as `<provider>'s
CLI's credential (keys.<provider>.slots)`, after that provider's place
in the providers' name order; `repos[].env` and `x-daisy-env` refuse
them as any secret's. They hold no value of the swarm's: `swarm init`
writes no `<state>/env` line for them and `check-secrets` reports none
(`Config.ValueNames`), as before. Tests: `TestOverSecret`, and the
`repos[].env` refusal in `TestValidateNamesTheField`.
