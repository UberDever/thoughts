My take is that **strings are one of the most flexible data types there are.**
That doesn't mean you should abandon other data types like the shell or Tcl did.
Instead, you need to handle strings very carefully.

For starters, there's no such thing as a "string". Strings are very different.
You could basically call two runtime objects that have nothing in common
"strings" and people would understand you. I think the main distinguishing
characteristic of a string is that it's human-oriented. This gives us
an approximate definition of a string:

> A string is a blob of bytes stored in some readable encoding.

Like UTF-8, for example. All other properties of strings are auxiliary,
like storage, identity, the algorithmic complexity of different operations, and so on.
Given that I want flexibility in my languages, I would stick to that definition.
