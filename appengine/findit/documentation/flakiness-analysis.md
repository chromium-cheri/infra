# Improving Flake Analyzer's Statistical Soundness

_Or how to tweak the speed/accuracy balance with a single knob_

Currently Flake Analyzer relies on certain constants that have been established
by experience. E.g.
 - Require 400 passes to call a data point stable,
 - Initially, test a revision 30 times.

One of the proposals of this project is to derive these thresholds from single
setting so that the analysis only repeats tests the times needed to achieve a
certain level of confidence.

This single setting should be a variable with a clear meaning in statistical
analysis and that is applicable throughout the project. One example of a good
variable to use is a p-value. In general, a p-value can be tweaked to increase
the accuracy of the analyzer at the cost of more data, which implies more time.

Over the long run, we can adjust this value to achieve a faster flake analysis
process while keeping false positives acceptably low.

Note that this proposals consider the execution of a test as a [Bernoulli
Trial], that is, each run as independent from the others. This assumption is
probably flawed in that we run the tests several times in a row on machines that
ran other tests before and therefore may start with different initial
conditions; but since this is something we can address separately, we'll design
our approach assuming independence of the trials.

This proposal does not intend to change how flake analyzer chooses a
revision to evaluate next, instead, it only proposes to change how flake
analyzer decides how many times to repeat a test for a given data point.

[dtu@'s document] suggests that we can't know the true and exact probability
that a given test will fail (degree of flakiness)
what we *can* say based on the data, however, is that such flakiness
falls within a certain interval of probabilities, _with a certain
degree of confidence._ This is important, because the degree of confidence and
the breadth of the interval are directly related to how many times the test has
been run for the given datapoint.

### How many passes does it take to call a revision 'stable'?

The objective here is to find the lowest number of repetitions so that if all
pass, we can be _pretty sure_ that it will _almost always pass_.

There are two important variables here:
_pretty sure_: this should be related to the significance level, that is our
global knob.

_almost always pass_: This is a high threshold that we should make stable
revisions pass. This is not the same as the previous one, and should not be
changed when the global knob changes.

If we apply the [Wilson Score Interval] for common values of alpha with passing
thresholds of 99.5, 99.9, 99.95 and 99.99%  we get the following minimum
required repetitions.

| alpha | 0.99| 0.995| 0.999| 0.9995 |
| ----- | ----| ---- | ---- | ------ |
| 0.05  |  268|   539|  2703|   5409 |
| 0.01  |  536|  1077|  5407|  10819 |
| 0.005 |  657|  1321|  6629|  13264 |
| 0.001 |  946|  1901|  9540|  19090 |

This data can be interpreted (somewhat loosely) as, e.g. for the first value:
_It takes at least *268* successes in as many trials to be *95%* certain that
the revision passes over *99%* of the trials in the long run_.

## Finding the initial degree of flakiness

In flake analysis, the first revision we evaluate is not a stable revision, but
a flaky one.

My first thought was that knowing _whether_ the test is flaky was not enough,
but that we had to find _how flaky_ the test is. Upon review, it became clear
that since the analysis flow is based on decisions made not on the degree of
flakiness of a revision but only on whether it's flaky or not, the degree of
flakiness was not critical, only that we were reasonably confident that the
revision was indeed flaky.

Consider the following approach:

Make the test runner repeat the test until the first inconsistent result is
found i.e. a pass after a failure or a failure after a pass, *OR* the maximum
number of iterations is reached.

Assume that the maximum number of iterations is set to the value determined in
the previous section. i.e. the number of results that will indicate that the
revision is stable. e.g. 1077 repeats.

Consider this extreme scenario under these conditions:

After passing 1076 times, the test fails, and then we stop.

The WSI for 1076 successes in 1077 trials is 99.32% - 99.98% with p < 0.01
Note that this interval overlaps with what we would consider 'stable' above.

If we instead required more than one inconsistent result, we'd reduce this
overlap. Specifically, if we required 11 inconsistent results, the overlap would
no longer exist.

To generalize this idea, we could make the test runner keep testing until the
confidence interval of this binomial proportion no longer straddles the
threshold, or a maximum number of iterations is reached. Then, the flakiness
analysis algorithm can just treat the points as flaky or stable.

Note that the range may still be useful for display purposes, specifically, the
graph, where it can be treated as error bars or something akin to that.

![Wilson Score Formula](https://wikimedia.org/api/rest_v1/media/math/render/svg/c999019cc4f806d147bffb46158dc022b822f01a)

```python
from math import sqrt

from scipy.stats import norm

def wilson_interval(trials, successes, alpha):
  if trials == 0:
    return 0

  # How many standard deviations to the right of the mean so that the area
  # under the normal distro curve is 1-alpha.
  z = norm.ppf(alpha)

  pass_rate = float(successes) / trials
  return ((pass_rate + z*z/(2*trials)) /(1+z*z/trials),
          (z/(1+z*z/trials)) *
          sqrt((pass_rate*(1-pass_rate)+z*z/(4*trials))/trials))

```
[Wilson Score Interval]: https://en.wikipedia.org/wiki/Binomial_proportion_confidence_interval#Wilson_score_interval
[dtu@'s document]: http://go/flakiness-analysis
[Bernoulli Trial]: https://en.wikipedia.org/wiki/Bernoulli_trial
