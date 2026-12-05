# Lessons from earlier reviews

- When you review Go code for R3 Q4 (boolean flags that track state across a
  loop), also match flags declared together as a tuple, such as
  `a, b := false, false`. A pattern that only matches `:= false` misses them.
  If such flags are set inside a loop and read after it, read the loop: it is a
  flag-driven loop.
- In a read-only review, answer R7 Q7 (does a mutant survive a leaf type's
  tests?) by hand for every leaf type whose production code has a boundary
  comparison: `<=` or `>=` against a literal, or a length check. List each
  boundary and name the table row its tests lack. Do this even when no
  mechanical hit spawned a tests hunter.
