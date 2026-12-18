# 0002: Refuse anything that wasn't fully loaded

**Decision:** exit 2 with nothing on standard output when any package fails to load or build, when the patterns match nothing, when there are no supported log calls, or when no key has a constant name and a value of known kind. Values that can't be typed are counted and listed with `-v`.

**Why:** two earlier tools in this family passed their own tests and still reported a failed build as all clear. A partial load would hide the clashes in the packages that failed, and "No clashes" would be read as a clean bill.

**Cost:** one broken package refuses the whole run. The message says which, and narrower patterns check the rest.
