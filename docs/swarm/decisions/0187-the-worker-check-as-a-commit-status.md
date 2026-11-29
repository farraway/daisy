# 0187. The worker run's check as a commit status

From Step T6 of the plan implementing the 2026-11-19 swarm roadmap (the
maintainer's request of 2026-11-29, item 3, and the maintainer's choice
of option O2 the same day). Built in `docs/swarm.md` sections 7.6
(step 5), 10 (the forge seam and its Gitea mapping) and 12 (The
checks).

**Why.** On a repository whose CI runs the declared check unchanged in
the swarm's image, the forge's CI on a swarm pull request repeats the
check the worker run already ran on the same head (7.6, step 4): 15 to
19 minutes of the machine per head, measured on a live swarm from
2026-11-27 to 2026-11-29, that tell the merge nothing new. The merge
step waits for the forge's statuses (section 12, The checks), so a
maintainer could not let the workflow skip the swarm's pull requests
while `base` required a check, and without a required check nothing
on the forge showed that Daisy's check had passed.

**The rule.** After a worker run's check passes and its head is pushed,
Daisy posts the commit status context `swarm/check`, state `success`,
on that head, its description naming the run (`#<n> worker run <k>:
<check> passed`) and no target URL. A check that fails posts nothing,
nor does a repository without a check. The maintainer may require
`swarm/check` on `base` and let the repository's workflow skip the
swarm's pull requests; Daisy decides nothing about the workflow. The
merge reads the forge's statuses as before, `swarm/check` among them:
`pending` holds, a required context not reported holds, `failure` or
`error` is T26, and a workflow that skips the pull request holds
nothing unless `base` requires a context it would report.

**An observability write.** The status records what Daisy already
decided; nothing in Daisy reads it back to decide. A refused post (a
token without write access to the repository's statuses, a forge
error) is a warning on stderr naming the repository, the branch, the
head and the error, and the run goes on: its pull request is opened or
commented on as before, and the post is not tried again. A maintainer
who requires `swarm/check` sees the missing status hold the merge as
any unreported required context does, and the warning says why.

**Access.** The swarm's account needs write access to each declared
repository to post a status (Gitea's `POST
/repos/{owner}/{repo}/statuses/{sha}`); it has it already, since it
pushes the swarm's branches there. A token scoped narrower than the
repository (a Gitea token without `write:repository`) is refused, and
the refusal is the warning above.

**Alternatives.** A setting by which the merge step ignores the forge's
CI for the swarm's pull requests (the request's other option) puts a
second rule beside the forge's own branch protection, which would still
refuse the merge the step allowed; the status keeps the forge's
protection the one rule, and the maintainer sets it there. Posting
`failure` for a failed check would make the merge step's T26 send back
a head the pair has not reviewed, a second path for the same failure,
which the worker's report already carries. Posting the status when the
pull request opens, rather than after the push, would miss a revision
pushed to an open pull request. Failing the run on a refused post
would stop the swarm's work over a write nothing in Daisy reads.
