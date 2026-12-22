My take is that **strings are one of the most flexible data types there are.**
That doesn't mean you should abandon other data types like Shell or Tcl did.
Instead, you need to handle strings very carefully.

For starters, there's no such thing as a "string". Strings are very different.
You could basically call two runtime objects that have nothing in common
"strings" and people would understand you. I think the main distinguishing
characteristic of a string is that it's human-oriented. This gives us
an approximate definition of a string:

> A string is a blob of bytes stored in some readable encoding.

Like UTF-8, for example. All other properties of strings are auxiliary,
like storage, identity, the algorithmic complexity of different operations, and so on.
I would stick to that definition going forward.

The first problem to solve when introducing such strings is syntax. You could go
with `"string"` like everybody else, but you'll get the same problems and design trade-offs
as everybody else too. I claim that this form of string syntax is a dead end.
The main problem is with escapes: if you've ever put JSON inside JSON, you
know what I'm talking about. This is why different languages have
different "raw string literals" like `` `string` `` in JavaScript, `r""` in Python
and yadda yadda. But you really don't need that much variety in syntax.
You can make do with just curly strings: `{string}`.

This syntax is very powerful. You can nest strings, provided you balance the curlies.
You can easily put JSON inside JSON this way. You can employ multiple brackets for
really nasty strings, like `{{{}}}}`. You can easily collapse them, and
they're very readable compared to the usual quoted options.
I've already used this format in [`projects/muh-sexpr`](/projects/muh-sexpr/) and [`projects/vetochka`](/projects/vetochka/), and I
would say that it looks more natural and convenient in both programming and data storage.

Suppose we use this kind of syntax. Now comes the semantic part. I would
say that this string could really be anything, from a byte array to a typed schema, provided
the language supports *sigils*. I use this word somewhat loosely. You can think of a
similar concept in Elixir or a read-time, parse-time, or compile-time function that
transforms encoded bytes into some runtime object. I like that this approach is
uniform yet very powerful:

```
{string}
utf8{string}                        # utf-8 string explicitly
u32{-1234}                          # u32 literal
trim{ abcd }                        # parse-time trimming
c64{50 + 42i}                       # a complex number
date{2006.01.02}                    # a date literal
bytes{0f ff 1a}                     # a chunk of bytes
template{Good morning, {name}!}     # a template string
# ...regex, data schemas, parse-time transformations...
```

Note that these "sigils" can also be symbolic. In `vetochka`, I have
byte chunks written as `~{ab cd}`. Moreover, this is
the exact `vetochka` syntax I use for string literals so that
later compilers can perform build-time transformations on them.

This string form is suitable for unconventional languages like Lisp, too.
Instead of reserving `{}` for code structuring, you can use other
token pairs, like `<>`, so reserving curlies is not a big deal.
All in all, I should mention Tsoding for this idea, because he
used French quotes (`«»`) in one of his languages, and I really liked the idea.
