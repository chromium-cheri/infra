To bisect findit's unit tests for flakiness, copy the contents of this dir
to a location in the $PATH, make sure the shell scripts have permissions
to be executed, and run bisect-findit.sh usage details.

The way the script works is:
 - It assumes that origin/master is flaky(bad)
 - It needs to be given a revision that is known to be non-flaky.
 - For each analyzed revision it will run the unittest specified (or all if none
   is specified) 10 times (or other number of repetitions if given) it will stop
   at the first failure and mark the revision as bad.
 - It will skip any revision for which gclient sync fails
 - At the end of the bisection, it should point to the first revision where the
   test was flaky.
