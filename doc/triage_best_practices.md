# Triage Best Practices

[TOC]

## Bug Fields

### Type
Philosophical discussions about ‘type’ [are](http://www.geekinterview.com/question_details/44253)
[numerous](http://stackoverflow.com/questions/5179658/what-are-the-differences-among-bugs-issues-and-tasks-in-tfs).
To keep it simple for both engineers and managers, there are two types of
issues: bugs and features. There are currently a number of
[open issues](https://bugs.chromium.org/p/chromium/issues/list?can=2&q=component%3AInfra+-component%3DInfra%3EClient%3EChromeOS+-has%3Atype&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified&x=m&y=releaseblock&cells=ids)
without a type within all components below (and including) “Infra”. Because
of this, we cannot determine what can be considered project work, suitable
for OKRs, and which are defects.

#### Bug
A bug is a defect in the product or codebase. The product can be in development
or used by billions of people. Labeling bugs is helpful so that we know how many
defects we have in our products and it can help us understand if and how users
use our products.

#### Feature
A feature, or feature request is a record of requests for new behaviors or
products. Feature requests are useful for planning project work, can be
prioritized against others depending on perceived user benefit, or business
value.

### Status
Status reflects the state the bug is in through the default workflow. The
preferred stable bug workflow is: Untriaged -> Assigned -> Started -> Fixed. The
options are to have the original bug filer move Fixed bugs to Verified once
they’ve verified the fix, and to use Available as per the description below.

#### Open (recommended)
**Untriaged**
Communicates that no one has spent the time to look at this bug enough to know
what to do with it. The goal of any triage rotation is to drive the number of
these to 0.

**Available**
Communicates that the team agrees it is a bug (or feature request), but that
they will not be working on it in the immediate future. Since bugs are not
contracts, for an inspired bug reporter, they should feel free to negotiate with
an engineer, team organizer or TPM to reconsider an available bug by making a
case that the priority is higher than other bugs that are Assigned or Started.
By monitoring Available bugs, the team organizers and TPMs can assess which
areas need more help.

**Assigned**
This communicates that the owner of the bug intends to fix the bug (or deliver
the feature) in a reasonable amount of time (see [Bug
SLO](https://goto.google.com/cit-slo)). Bugs that are
Assigned but not updated within the SLO period are the worst kind because no one
is incentivised to find Assigned bugs of high priority to work on and only the
reporter and owner of the bug are aware of the fact that the bug owner has
claimed a bug and is sitting on it. Be honest about what you can work on.

**Started**
This communicates that it is the bug or feature you are **actively** working on.
This status is good to use to help team organizers and TPMs understand what is
getting attention right now so that they can prioritize Assigned work if need
be.

#### Closed (recommended)
**Fixed**
The best status for everyone. Do not be afraid to use this status when you think
something is closed. It’s better to mark the bug fixed with a note asking the
filer to re-open if it’s still an issue, than to have 100s of issues that are
open waiting for the verifier to respond and close the bug themselves. The
“verified” status is used in the former case if the reporter decides to
follow-up. Fixed is not an end state, it’s a statement made by you that given
everything you know about the world, the bug is resolved.

**Won't Fix**
Also, don’t be afraid to use this state. This is perceived as a negative state
along the lines of “Do not care”. What it really says is “this is not something
that can be done”, “This is not a valid bug report, please file something
actionable”, etc. If you want to be less harsh, use “Archived”.

**Duplicate**
One of these bugs looks like another one of these bugs...change the status to
“Duplicate” and enter the “project:bug_number” in the field that appears.

#### Open (rarely used)
**Unconfirmed**
This is used heavily by the Test Engineering team and is the default state non
project committers get when they file a bug against /p/chromium. The Infra team
shouldn’t be using this status, and should default to Untriaged.

**External Dependency**
This is used rarely. It means that we’re blocked on something not tracked in
the bug tracker. That something could be ordering more machines for the lab,
setting up machines, or waiting for an open source project to land a feature
we really really really need and can’t do ourselves.

#### Closed (rarely used)
**Verified**
Sadly, the “Verified” state is rarely used. We could encourage our bug filers to
switch the state from “Fixed” to “Verified” once that is the case, but in
practice this will never work 100% of the time, so it’s only a recommendation as
a best practice. This is the noble gas column of the crbug.com periodic table of
bug status’. One should not reopen bugs from this state, but instead file a new
bug with a reference to the Verified bug if applicable.

**Archived**
This state is used when a bug has been around for a long time with no activity.
It can also be used when a bug or feature concerns a product or service that has
since been deprecated. This is used only on rare occasions.

### Owner
States where an owner is **required**: Assigned, Started

States where an owner is *recommended*: Fixed, Verified

States where an owner is _confusing_: Untriaged, Available

### Components
Here is a list of components, their owners and what things they cover:
TODO(benhenry): Insert table

### Pri(ority)
Except for Troopers, here are the type=bug SLOs for CIT:
TODO(benhenry): Insert table

### Blocked On/Blocking
Use these to let other bug owners know their bugs are blocking you from getting
your work done. Blocking graphs are something we will have in the next
few quarters. A graph can help determine which bugs to prioritize that
aren’t high priority today, meaning which will unblock other bugs downstream
that are in other team’s backlogs, etc.

### Labels
The two labels that are important are: Restrict-View-Google and Infra-DX. Use
Infra-DX if the feature or bug smells of anything with UI, UX or DX.
Restrict-View-Google (R-V-G) as a label disallows anyone who isn’t a Googler
from viewing the content of the bug. Use this if a bug has sensitive
information. R-V-G is like sunscreen when you want a tan: apply to be safe, but
be aware that it jeopardizes our openness (tanned-ness?) as a project.

## Bug Triage Rotations
There are a few key questions to ask of each issue when triaging bugs:
* Is this bug a duplicate?
* Does this issue have the right priority?
* Is this issue in the right component?
* If the issue isn’t assigned, why not?
* Is the bug very old? If so, should it be archived?
* Would this bug be better served as a feature request?
* Should there be an owner? If so, update the status to “Assigned”
* Is this issue a lower priority or something no one the team can work on in the
next 1-2 months? Consider lowering the priority and/or changing the status to
“Available”. Bugs with Pri=0 or Pri=1 should have an owner and be either
“Assigned” or “Started” if open. Bugs that are Pri=2 or Pri=3 may be “Available”
if an owner cannot be found.
* Has someone pushed a proposed fix and is just waiting for the reporter to
validate? Change its status to “Fixed”.
* while (bug_cnt > 0) { triage_bug(++iter); }

## Trooper Queue
Troopers have a unique job in that the goal is to both have 0 bugs in the triage
queue. There is one additional point to consider when working through the
Trooper Queue:
* Is the issue of a type described on go/bugatrooper? If not, change the component
to “Infra”, remove “Infra-Troopers” label and keep “status=Untriaged”. Also
include a note why it’s not something a Trooper can help with. They grey area
here is for things Troopers should be handling, but which need to be documented
in go/bugatrooper. In that case, file a bug under “Infra>Documentation” and fix
the bug if it’s something you know how to do.

## Personal Bug Management
As the Infra team, managing our bugs is something the Chromium universe expects
us to do frequently. Using Monorail for bug management is required as it is what
is used by our users, partners and clients. Keeping track of bugs assigned to
you is one of the best ways to communicate with the rest of the team.

**Guidelines** for personal bug management:
* Know your components - this means the components that bugs you own, as well as
all dependent components.
* Understand the Priority-based SLO - if you have a Pri-2 in your “owner:me” queue
that you haven’t touched in four months, it’s time to take a look and
re-evaluate if it’s something you will get done within the following two months.
* Know your velocity - look at how many bugs you’ve been closing per month or per
quarter and use that to figure out roughly when bugs assigned to you will be
closed.
* Estimate project work and bugs (where it makes sense), even if it’s thinking
through the implementation and using past experience. Estimation can come in
many forms, from mental math to using the “EstDays” field.
* Be honest about what you will work on - don’t be afraid to unassign bugs and
mark them “Available”. It’s better for everyone involved to know that you will
actually be getting around to working on that old bug in your queue sometime in
the next month.
* Don’t keep more than a quarter’s worth of bugs assigned to you - use
“status=Available”
* If you’re looking for work, take a peek at the “status=Available” bugs. Do this
at least once per quarter to fulfill your quota of technical debt.

